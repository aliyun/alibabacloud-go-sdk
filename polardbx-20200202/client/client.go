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
	client.ProductId = dara.String("polardbx")
	gatewayClient, _err := gatewayclient.NewClient()
	if _err != nil {
		return _err
	}

	client.Spi = gatewayClient
	client.EndpointRule = dara.String("regional")
	client.EndpointMap = map[string]*string{
		"ap-northeast-1":              dara.String("polardbx.aliyuncs.com"),
		"ap-northeast-2-pop":          dara.String("polardbx.aliyuncs.com"),
		"ap-south-1":                  dara.String("polardbx.aliyuncs.com"),
		"ap-southeast-2":              dara.String("polardbx.aliyuncs.com"),
		"ap-southeast-3":              dara.String("polardbx.aliyuncs.com"),
		"ap-southeast-5":              dara.String("polardbx.aliyuncs.com"),
		"cn-beijing-finance-1":        dara.String("polardbx.aliyuncs.com"),
		"cn-beijing-finance-pop":      dara.String("polardbx.aliyuncs.com"),
		"cn-beijing-gov-1":            dara.String("polardbx.aliyuncs.com"),
		"cn-beijing-nu16-b01":         dara.String("polardbx.aliyuncs.com"),
		"cn-edge-1":                   dara.String("polardbx.aliyuncs.com"),
		"cn-fujian":                   dara.String("polardbx.aliyuncs.com"),
		"cn-haidian-cm12-c01":         dara.String("polardbx.aliyuncs.com"),
		"cn-hangzhou-bj-b01":          dara.String("polardbx.aliyuncs.com"),
		"cn-hangzhou-finance":         dara.String("polardbx.aliyuncs.com"),
		"cn-hangzhou-internal-prod-1": dara.String("polardbx.aliyuncs.com"),
		"cn-hangzhou-internal-test-1": dara.String("polardbx.aliyuncs.com"),
		"cn-hangzhou-internal-test-2": dara.String("polardbx.aliyuncs.com"),
		"cn-hangzhou-internal-test-3": dara.String("polardbx.aliyuncs.com"),
		"cn-hangzhou-test-306":        dara.String("polardbx.aliyuncs.com"),
		"cn-hongkong-finance-pop":     dara.String("polardbx.aliyuncs.com"),
		"cn-huhehaote-nebula-1":       dara.String("polardbx.aliyuncs.com"),
		"cn-north-2-gov-1":            dara.String("polardbx.aliyuncs.com"),
		"cn-qingdao-nebula":           dara.String("polardbx.aliyuncs.com"),
		"cn-shanghai-et15-b01":        dara.String("polardbx.aliyuncs.com"),
		"cn-shanghai-et2-b01":         dara.String("polardbx.aliyuncs.com"),
		"cn-shanghai-finance-1":       dara.String("polardbx.aliyuncs.com"),
		"cn-shanghai-inner":           dara.String("polardbx.aliyuncs.com"),
		"cn-shanghai-internal-test-1": dara.String("polardbx.aliyuncs.com"),
		"cn-shenzhen-finance-1":       dara.String("polardbx.aliyuncs.com"),
		"cn-shenzhen-inner":           dara.String("polardbx.aliyuncs.com"),
		"cn-shenzhen-st4-d01":         dara.String("polardbx.aliyuncs.com"),
		"cn-shenzhen-su18-b01":        dara.String("polardbx.aliyuncs.com"),
		"cn-wuhan":                    dara.String("polardbx.aliyuncs.com"),
		"cn-wulanchabu":               dara.String("polardbx.aliyuncs.com"),
		"cn-yushanfang":               dara.String("polardbx.aliyuncs.com"),
		"cn-zhangbei":                 dara.String("polardbx.aliyuncs.com"),
		"cn-zhangbei-na61-b01":        dara.String("polardbx.aliyuncs.com"),
		"cn-zhangjiakou-na62-a01":     dara.String("polardbx.aliyuncs.com"),
		"cn-zhengzhou-nebula-1":       dara.String("polardbx.aliyuncs.com"),
		"eu-central-1":                dara.String("polardbx.aliyuncs.com"),
		"eu-west-1":                   dara.String("polardbx.aliyuncs.com"),
		"eu-west-1-oxs":               dara.String("polardbx.aliyuncs.com"),
		"me-east-1":                   dara.String("polardbx.aliyuncs.com"),
		"rus-west-1-pop":              dara.String("polardbx.aliyuncs.com"),
	}
	_err = client.CheckConfig(config)
	if _err != nil {
		return _err
	}
	client.Endpoint, _err = client.GetEndpoint(dara.String("polardbx"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// Aligns the primary zone of the storage nodes of a PolarDB-X instance.
//
// @param request - AlignStoragePrimaryAzoneRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AlignStoragePrimaryAzoneResponse
func (client *Client) AlignStoragePrimaryAzoneWithOptions(request *AlignStoragePrimaryAzoneRequest, runtime *dara.RuntimeOptions) (_result *AlignStoragePrimaryAzoneResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.StorageInstanceName) {
		query["StorageInstanceName"] = request.StorageInstanceName
	}

	if !dara.IsNil(request.SwitchTime) {
		query["SwitchTime"] = request.SwitchTime
	}

	if !dara.IsNil(request.SwitchTimeMode) {
		query["SwitchTimeMode"] = request.SwitchTimeMode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AlignStoragePrimaryAzone"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AlignStoragePrimaryAzoneResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Aligns the primary zone of the storage nodes of a PolarDB-X instance.
//
// @param request - AlignStoragePrimaryAzoneRequest
//
// @return AlignStoragePrimaryAzoneResponse
func (client *Client) AlignStoragePrimaryAzone(request *AlignStoragePrimaryAzoneRequest) (_result *AlignStoragePrimaryAzoneResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AlignStoragePrimaryAzoneResponse{}
	_body, _err := client.AlignStoragePrimaryAzoneWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Calls the AllocateColdDataVolume operation.
//
// @param request - AllocateColdDataVolumeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AllocateColdDataVolumeResponse
func (client *Client) AllocateColdDataVolumeWithOptions(request *AllocateColdDataVolumeRequest, runtime *dara.RuntimeOptions) (_result *AllocateColdDataVolumeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AllocateColdDataVolume"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AllocateColdDataVolumeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Calls the AllocateColdDataVolume operation.
//
// @param request - AllocateColdDataVolumeRequest
//
// @return AllocateColdDataVolumeResponse
func (client *Client) AllocateColdDataVolume(request *AllocateColdDataVolumeRequest) (_result *AllocateColdDataVolumeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AllocateColdDataVolumeResponse{}
	_body, _err := client.AllocateColdDataVolumeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables public network access for a specified physical ReplicaSet of the context service.
//
// Description:
//
// This operation confirms that no active connections exist before rolling back a task to ensure operational security.
//
// @param request - AllocateContext0PublicConnectionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AllocateContext0PublicConnectionResponse
func (client *Client) AllocateContext0PublicConnectionWithOptions(request *AllocateContext0PublicConnectionRequest, runtime *dara.RuntimeOptions) (_result *AllocateContext0PublicConnectionResponse, _err error) {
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

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.NodeType) {
		query["NodeType"] = request.NodeType
	}

	if !dara.IsNil(request.Port) {
		query["Port"] = request.Port
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AllocateContext0PublicConnection"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AllocateContext0PublicConnectionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables public network access for a specified physical ReplicaSet of the context service.
//
// Description:
//
// This operation confirms that no active connections exist before rolling back a task to ensure operational security.
//
// @param request - AllocateContext0PublicConnectionRequest
//
// @return AllocateContext0PublicConnectionResponse
func (client *Client) AllocateContext0PublicConnection(request *AllocateContext0PublicConnectionRequest) (_result *AllocateContext0PublicConnectionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AllocateContext0PublicConnectionResponse{}
	_body, _err := client.AllocateContext0PublicConnectionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables a public network connection for a ContextDB-X service ReplicaSet.
//
// Description:
//
// This operation verifies that no active connections exist before a rollback task to ensure operational security.
//
// @param request - AllocateContextDBPublicConnectionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AllocateContextDBPublicConnectionResponse
func (client *Client) AllocateContextDBPublicConnectionWithOptions(request *AllocateContextDBPublicConnectionRequest, runtime *dara.RuntimeOptions) (_result *AllocateContextDBPublicConnectionResponse, _err error) {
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

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.NodeType) {
		query["NodeType"] = request.NodeType
	}

	if !dara.IsNil(request.Port) {
		query["Port"] = request.Port
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AllocateContextDBPublicConnection"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AllocateContextDBPublicConnectionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables a public network connection for a ContextDB-X service ReplicaSet.
//
// Description:
//
// This operation verifies that no active connections exist before a rollback task to ensure operational security.
//
// @param request - AllocateContextDBPublicConnectionRequest
//
// @return AllocateContextDBPublicConnectionResponse
func (client *Client) AllocateContextDBPublicConnection(request *AllocateContextDBPublicConnectionRequest) (_result *AllocateContextDBPublicConnectionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AllocateContextDBPublicConnectionResponse{}
	_body, _err := client.AllocateContextDBPublicConnectionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Calls the AllocateInstancePublicConnection operation to create a public IP address.
//
// @param request - AllocateInstancePublicConnectionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AllocateInstancePublicConnectionResponse
func (client *Client) AllocateInstancePublicConnectionWithOptions(request *AllocateInstancePublicConnectionRequest, runtime *dara.RuntimeOptions) (_result *AllocateInstancePublicConnectionResponse, _err error) {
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

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.InstanceClusterName) {
		query["InstanceClusterName"] = request.InstanceClusterName
	}

	if !dara.IsNil(request.OwnerAccount) {
		query["OwnerAccount"] = request.OwnerAccount
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.Port) {
		query["Port"] = request.Port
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
		Action:      dara.String("AllocateInstancePublicConnection"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AllocateInstancePublicConnectionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Calls the AllocateInstancePublicConnection operation to create a public IP address.
//
// @param request - AllocateInstancePublicConnectionRequest
//
// @return AllocateInstancePublicConnectionResponse
func (client *Client) AllocateInstancePublicConnection(request *AllocateInstancePublicConnectionRequest) (_result *AllocateInstancePublicConnectionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AllocateInstancePublicConnectionResponse{}
	_body, _err := client.AllocateInstancePublicConnectionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables the public domain name for a Mem0 instance.
//
// Description:
//
// This operation verifies that no active connections exist before rolling back a task to ensure operational security.
//
// @param request - AllocateMem0PublicConnectionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AllocateMem0PublicConnectionResponse
func (client *Client) AllocateMem0PublicConnectionWithOptions(request *AllocateMem0PublicConnectionRequest, runtime *dara.RuntimeOptions) (_result *AllocateMem0PublicConnectionResponse, _err error) {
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

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.Port) {
		query["Port"] = request.Port
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AllocateMem0PublicConnection"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AllocateMem0PublicConnectionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables the public domain name for a Mem0 instance.
//
// Description:
//
// This operation verifies that no active connections exist before rolling back a task to ensure operational security.
//
// @param request - AllocateMem0PublicConnectionRequest
//
// @return AllocateMem0PublicConnectionResponse
func (client *Client) AllocateMem0PublicConnection(request *AllocateMem0PublicConnectionRequest) (_result *AllocateMem0PublicConnectionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AllocateMem0PublicConnectionResponse{}
	_body, _err := client.AllocateMem0PublicConnectionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables a public network connection for PXFS.
//
// Description:
//
// Enables a public network connection for the Agent file service.
//
// @param request - AllocatePxfsPublicConnectionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AllocatePxfsPublicConnectionResponse
func (client *Client) AllocatePxfsPublicConnectionWithOptions(request *AllocatePxfsPublicConnectionRequest, runtime *dara.RuntimeOptions) (_result *AllocatePxfsPublicConnectionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AllocatePxfsPublicConnection"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AllocatePxfsPublicConnectionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables a public network connection for PXFS.
//
// Description:
//
// Enables a public network connection for the Agent file service.
//
// @param request - AllocatePxfsPublicConnectionRequest
//
// @return AllocatePxfsPublicConnectionResponse
func (client *Client) AllocatePxfsPublicConnection(request *AllocatePxfsPublicConnectionRequest) (_result *AllocatePxfsPublicConnectionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AllocatePxfsPublicConnectionResponse{}
	_body, _err := client.AllocatePxfsPublicConnectionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Mounts a columnar instance to a specified primary database instance.
//
// @param request - AttachColumnarInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AttachColumnarInstanceResponse
func (client *Client) AttachColumnarInstanceWithOptions(request *AttachColumnarInstanceRequest, runtime *dara.RuntimeOptions) (_result *AttachColumnarInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AttachColumnarInstance"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AttachColumnarInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Mounts a columnar instance to a specified primary database instance.
//
// @param request - AttachColumnarInstanceRequest
//
// @return AttachColumnarInstanceResponse
func (client *Client) AttachColumnarInstance(request *AttachColumnarInstanceRequest) (_result *AttachColumnarInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AttachColumnarInstanceResponse{}
	_body, _err := client.AttachColumnarInstanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Cancels active O&M event tasks.
//
// @param request - CancelActiveOperationTasksRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CancelActiveOperationTasksResponse
func (client *Client) CancelActiveOperationTasksWithOptions(request *CancelActiveOperationTasksRequest, runtime *dara.RuntimeOptions) (_result *CancelActiveOperationTasksResponse, _err error) {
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
		Action:      dara.String("CancelActiveOperationTasks"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CancelActiveOperationTasksResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Cancels active O&M event tasks.
//
// @param request - CancelActiveOperationTasksRequest
//
// @return CancelActiveOperationTasksResponse
func (client *Client) CancelActiveOperationTasks(request *CancelActiveOperationTasksRequest) (_result *CancelActiveOperationTasksResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CancelActiveOperationTasksResponse{}
	_body, _err := client.CancelActiveOperationTasksWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the resource group of an instance.
//
// Description:
//
// Note:
//
// - The **endpoint*	- differs from other operations. Use **polardbx.aliyuncs.com*	- for Chinese regions and Singapore. For other regions, use **polardbx.{region id}.aliyunc.com**.
//
// - When testing this API operation, if a service unavailable error is returned, verify that the **endpoint*	- is correct. You can switch the **service address*	- to **Dubai*	- or **India*	- to change the **endpoint*	- to **polardbx.aliyuncs.com**.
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

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ChangeResourceGroup"),
		Version:     dara.String("2020-02-02"),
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
// Modifies the resource group of an instance.
//
// Description:
//
// Note:
//
// - The **endpoint*	- differs from other operations. Use **polardbx.aliyuncs.com*	- for Chinese regions and Singapore. For other regions, use **polardbx.{region id}.aliyunc.com**.
//
// - When testing this API operation, if a service unavailable error is returned, verify that the **endpoint*	- is correct. You can switch the **service address*	- to **Dubai*	- or **India*	- to change the **endpoint*	- to **polardbx.aliyuncs.com**.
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
// Queries whether a PolarDB-X instance is authorized to use Key Management Service (KMS).
//
// @param request - CheckCloudResourceAuthorizedRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckCloudResourceAuthorizedResponse
func (client *Client) CheckCloudResourceAuthorizedWithOptions(request *CheckCloudResourceAuthorizedRequest, runtime *dara.RuntimeOptions) (_result *CheckCloudResourceAuthorizedResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleArn) {
		query["RoleArn"] = request.RoleArn
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CheckCloudResourceAuthorized"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckCloudResourceAuthorizedResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries whether a PolarDB-X instance is authorized to use Key Management Service (KMS).
//
// @param request - CheckCloudResourceAuthorizedRequest
//
// @return CheckCloudResourceAuthorizedResponse
func (client *Client) CheckCloudResourceAuthorized(request *CheckCloudResourceAuthorizedRequest) (_result *CheckCloudResourceAuthorizedResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CheckCloudResourceAuthorizedResponse{}
	_body, _err := client.CheckCloudResourceAuthorizedWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Checks the health of the service.
//
// @param request - CheckHealthRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckHealthResponse
func (client *Client) CheckHealthWithOptions(request *CheckHealthRequest, runtime *dara.RuntimeOptions) (_result *CheckHealthResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{}
	params := &openapiutil.Params{
		Action:      dara.String("CheckHealth"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckHealthResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Checks the health of the service.
//
// @param request - CheckHealthRequest
//
// @return CheckHealthResponse
func (client *Client) CheckHealth(request *CheckHealthRequest) (_result *CheckHealthResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CheckHealthResponse{}
	_body, _err := client.CheckHealthWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Checks whether SQL audit logs of a specified database instance have been successfully connected to Simple Log Service (SLS).
//
// After the call, the system returns the connection status between the SQL audit feature and SLS for the current instance, the project and Logstore configuration information, and whether synchronization is normal.
//
// Description:
//
// > 	- The SQL audit and analysis feature of PolarDB-X 2.0 is free of charge. However, Simple Log Service charges fees for storage space, read traffic, number of requests, data transformation, and data delivery. For more information about the SQL audit feature, see [Enable SQL audit and analysis](https://help.aliyun.com/document_detail/184619.html).
//
// @param request - CheckSqlAuditSlsStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckSqlAuditSlsStatusResponse
func (client *Client) CheckSqlAuditSlsStatusWithOptions(request *CheckSqlAuditSlsStatusRequest, runtime *dara.RuntimeOptions) (_result *CheckSqlAuditSlsStatusResponse, _err error) {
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
		Action:      dara.String("CheckSqlAuditSlsStatus"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckSqlAuditSlsStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Checks whether SQL audit logs of a specified database instance have been successfully connected to Simple Log Service (SLS).
//
// After the call, the system returns the connection status between the SQL audit feature and SLS for the current instance, the project and Logstore configuration information, and whether synchronization is normal.
//
// Description:
//
// > 	- The SQL audit and analysis feature of PolarDB-X 2.0 is free of charge. However, Simple Log Service charges fees for storage space, read traffic, number of requests, data transformation, and data delivery. For more information about the SQL audit feature, see [Enable SQL audit and analysis](https://help.aliyun.com/document_detail/184619.html).
//
// @param request - CheckSqlAuditSlsStatusRequest
//
// @return CheckSqlAuditSlsStatusResponse
func (client *Client) CheckSqlAuditSlsStatus(request *CheckSqlAuditSlsStatusRequest) (_result *CheckSqlAuditSlsStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CheckSqlAuditSlsStatusResponse{}
	_body, _err := client.CheckSqlAuditSlsStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Closes the database engine migration process for a specified instance. After a user starts a data migration task from another database (such as a self-managed MySQL or ApsaraDB RDS instance) to PolarDB-X, this operation can be called to safely stop the migration process if the migration needs to be terminated or the migration state needs to be cleaned up.
//
// @param request - CloseEngineMigrationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CloseEngineMigrationResponse
func (client *Client) CloseEngineMigrationWithOptions(request *CloseEngineMigrationRequest, runtime *dara.RuntimeOptions) (_result *CloseEngineMigrationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ContinueEnableBinlog) {
		query["ContinueEnableBinlog"] = request.ContinueEnableBinlog
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CloseEngineMigration"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CloseEngineMigrationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Closes the database engine migration process for a specified instance. After a user starts a data migration task from another database (such as a self-managed MySQL or ApsaraDB RDS instance) to PolarDB-X, this operation can be called to safely stop the migration process if the migration needs to be terminated or the migration state needs to be cleaned up.
//
// @param request - CloseEngineMigrationRequest
//
// @return CloseEngineMigrationResponse
func (client *Client) CloseEngineMigration(request *CloseEngineMigrationRequest) (_result *CloseEngineMigrationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CloseEngineMigrationResponse{}
	_body, _err := client.CloseEngineMigrationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Confirms that no active connections exist before performing a rollback switchover.
//
// Description:
//
// Confirms that no active connections exist before a rollback task to ensure operation safety.
//
// @param request - ConfirmNoConnectionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ConfirmNoConnectionResponse
func (client *Client) ConfirmNoConnectionWithOptions(request *ConfirmNoConnectionRequest, runtime *dara.RuntimeOptions) (_result *ConfirmNoConnectionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SlinkTaskId) {
		query["SlinkTaskId"] = request.SlinkTaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ConfirmNoConnection"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ConfirmNoConnectionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Confirms that no active connections exist before performing a rollback switchover.
//
// Description:
//
// Confirms that no active connections exist before a rollback task to ensure operation safety.
//
// @param request - ConfirmNoConnectionRequest
//
// @return ConfirmNoConnectionResponse
func (client *Client) ConfirmNoConnection(request *ConfirmNoConnectionRequest) (_result *ConfirmNoConnectionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ConfirmNoConnectionResponse{}
	_body, _err := client.ConfirmNoConnectionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an account by calling the CreateAccount operation.
//
// @param request - CreateAccountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAccountResponse
func (client *Client) CreateAccountWithOptions(request *CreateAccountRequest, runtime *dara.RuntimeOptions) (_result *CreateAccountResponse, _err error) {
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

	if !dara.IsNil(request.AccountPrivilege) {
		query["AccountPrivilege"] = request.AccountPrivilege
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.DBName) {
		query["DBName"] = request.DBName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SecurityAccountName) {
		query["SecurityAccountName"] = request.SecurityAccountName
	}

	if !dara.IsNil(request.SecurityAccountPassword) {
		query["SecurityAccountPassword"] = request.SecurityAccountPassword
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAccount"),
		Version:     dara.String("2020-02-02"),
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
// Creates an account by calling the CreateAccount operation.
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
// Creates a backup.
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
	if !dara.IsNil(request.BackupType) {
		query["BackupType"] = request.BackupType
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateBackup"),
		Version:     dara.String("2020-02-02"),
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
// Creates a backup.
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
// Creates a context service.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - CreateContext0Request
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateContext0Response
func (client *Client) CreateContext0WithOptions(request *CreateContext0Request, runtime *dara.RuntimeOptions) (_result *CreateContext0Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.OpenSearchInstanceName) {
		query["OpenSearchInstanceName"] = request.OpenSearchInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateContext0"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateContext0Response{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a context service.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - CreateContext0Request
//
// @return CreateContext0Response
func (client *Client) CreateContext0(request *CreateContext0Request) (_result *CreateContext0Response, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateContext0Response{}
	_body, _err := client.CreateContext0WithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a ContextDB-X instance.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - CreateContextDBRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateContextDBResponse
func (client *Client) CreateContextDBWithOptions(request *CreateContextDBRequest, runtime *dara.RuntimeOptions) (_result *CreateContextDBResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.OpenSearchInstanceName) {
		query["OpenSearchInstanceName"] = request.OpenSearchInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateContextDB"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateContextDBResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a ContextDB-X instance.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - CreateContextDBRequest
//
// @return CreateContextDBResponse
func (client *Client) CreateContextDB(request *CreateContextDBRequest) (_result *CreateContextDBResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateContextDBResponse{}
	_body, _err := client.CreateContextDBWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a custom endpoint for a database instance.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - CreateCustomEndpointRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCustomEndpointResponse
func (client *Client) CreateCustomEndpointWithOptions(request *CreateCustomEndpointRequest, runtime *dara.RuntimeOptions) (_result *CreateCustomEndpointResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.NodeAutoEnter) {
		query["NodeAutoEnter"] = request.NodeAutoEnter
	}

	if !dara.IsNil(request.NodeIds) {
		query["NodeIds"] = request.NodeIds
	}

	if !dara.IsNil(request.NodeRole) {
		query["NodeRole"] = request.NodeRole
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.VSwitchId) {
		query["VSwitchId"] = request.VSwitchId
	}

	if !dara.IsNil(request.VpcId) {
		query["VpcId"] = request.VpcId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCustomEndpoint"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCustomEndpointResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a custom endpoint for a database instance.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - CreateCustomEndpointRequest
//
// @return CreateCustomEndpointResponse
func (client *Client) CreateCustomEndpoint(request *CreateCustomEndpointRequest) (_result *CreateCustomEndpointResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateCustomEndpointResponse{}
	_body, _err := client.CreateCustomEndpointWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a database.
//
// @param request - CreateDBRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDBResponse
func (client *Client) CreateDBWithOptions(request *CreateDBRequest, runtime *dara.RuntimeOptions) (_result *CreateDBResponse, _err error) {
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

	if !dara.IsNil(request.AccountPrivilege) {
		query["AccountPrivilege"] = request.AccountPrivilege
	}

	if !dara.IsNil(request.Charset) {
		query["Charset"] = request.Charset
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.DbDescription) {
		query["DbDescription"] = request.DbDescription
	}

	if !dara.IsNil(request.DbName) {
		query["DbName"] = request.DbName
	}

	if !dara.IsNil(request.Mode) {
		query["Mode"] = request.Mode
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SecurityAccountName) {
		query["SecurityAccountName"] = request.SecurityAccountName
	}

	if !dara.IsNil(request.SecurityAccountPassword) {
		query["SecurityAccountPassword"] = request.SecurityAccountPassword
	}

	if !dara.IsNil(request.StoragePoolName) {
		query["StoragePoolName"] = request.StoragePoolName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDB"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDBResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a database.
//
// @param request - CreateDBRequest
//
// @return CreateDBResponse
func (client *Client) CreateDB(request *CreateDBRequest) (_result *CreateDBResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateDBResponse{}
	_body, _err := client.CreateDBWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a PolarDB-X instance.
//
// Description:
//
// ***
//
// @param tmpReq - CreateDBInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDBInstanceResponse
func (client *Client) CreateDBInstanceWithOptions(tmpReq *CreateDBInstanceRequest, runtime *dara.RuntimeOptions) (_result *CreateDBInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateDBInstanceShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ExtraParams) {
		request.ExtraParamsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ExtraParams, dara.String("ExtraParams"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.ServerlessConfiguration) {
		request.ServerlessConfigurationShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ServerlessConfiguration, dara.String("ServerlessConfiguration"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AutoRenew) {
		query["AutoRenew"] = request.AutoRenew
	}

	if !dara.IsNil(request.CNNodeCount) {
		query["CNNodeCount"] = request.CNNodeCount
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CnClass) {
		query["CnClass"] = request.CnClass
	}

	if !dara.IsNil(request.CpuType) {
		query["CpuType"] = request.CpuType
	}

	if !dara.IsNil(request.DBNodeClass) {
		query["DBNodeClass"] = request.DBNodeClass
	}

	if !dara.IsNil(request.DBNodeCount) {
		query["DBNodeCount"] = request.DBNodeCount
	}

	if !dara.IsNil(request.DNNodeCount) {
		query["DNNodeCount"] = request.DNNodeCount
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.DnClass) {
		query["DnClass"] = request.DnClass
	}

	if !dara.IsNil(request.DnStorageSpace) {
		query["DnStorageSpace"] = request.DnStorageSpace
	}

	if !dara.IsNil(request.EngineVersion) {
		query["EngineVersion"] = request.EngineVersion
	}

	if !dara.IsNil(request.ExtraParamsShrink) {
		query["ExtraParams"] = request.ExtraParamsShrink
	}

	if !dara.IsNil(request.IsColumnarReadDBInstance) {
		query["IsColumnarReadDBInstance"] = request.IsColumnarReadDBInstance
	}

	if !dara.IsNil(request.IsReadDBInstance) {
		query["IsReadDBInstance"] = request.IsReadDBInstance
	}

	if !dara.IsNil(request.NetworkType) {
		query["NetworkType"] = request.NetworkType
	}

	if !dara.IsNil(request.OriginMinorVersion) {
		query["OriginMinorVersion"] = request.OriginMinorVersion
	}

	if !dara.IsNil(request.PayType) {
		query["PayType"] = request.PayType
	}

	if !dara.IsNil(request.Period) {
		query["Period"] = request.Period
	}

	if !dara.IsNil(request.PrimaryDBInstanceName) {
		query["PrimaryDBInstanceName"] = request.PrimaryDBInstanceName
	}

	if !dara.IsNil(request.PrimaryZone) {
		query["PrimaryZone"] = request.PrimaryZone
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.SecondaryZone) {
		query["SecondaryZone"] = request.SecondaryZone
	}

	if !dara.IsNil(request.Series) {
		query["Series"] = request.Series
	}

	if !dara.IsNil(request.ServerlessConfigurationShrink) {
		query["ServerlessConfiguration"] = request.ServerlessConfigurationShrink
	}

	if !dara.IsNil(request.SpecCategory) {
		query["SpecCategory"] = request.SpecCategory
	}

	if !dara.IsNil(request.SpecificationComplete) {
		query["SpecificationComplete"] = request.SpecificationComplete
	}

	if !dara.IsNil(request.StorageType) {
		query["StorageType"] = request.StorageType
	}

	if !dara.IsNil(request.TertiaryZone) {
		query["TertiaryZone"] = request.TertiaryZone
	}

	if !dara.IsNil(request.TopologyType) {
		query["TopologyType"] = request.TopologyType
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
		Action:      dara.String("CreateDBInstance"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDBInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a PolarDB-X instance.
//
// Description:
//
// ***
//
// @param request - CreateDBInstanceRequest
//
// @return CreateDBInstanceResponse
func (client *Client) CreateDBInstance(request *CreateDBInstanceRequest) (_result *CreateDBInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateDBInstanceResponse{}
	_body, _err := client.CreateDBInstanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a data import task to import external data files, such as SQL scripts and CSV files, into a destination database instance.
//
// Description:
//
// The CreateDataImportTask operation creates a data import task. It supports importing SQL or CSV files stored in OSS or ECS, or directly passed files, into a destination database instance. By specifying the instance ID, database name, engine type, data source such as the OSS path, and import type, the system asynchronously or synchronously performs data write operations. This operation is applicable to scenarios such as data migration, initialization, and data backfilling. It returns a task ID for subsequent status query and management.
//
// @param request - CreateDataImportTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDataImportTaskResponse
func (client *Client) CreateDataImportTaskWithOptions(request *CreateDataImportTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateDataImportTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.DstDb) {
		query["DstDb"] = request.DstDb
	}

	if !dara.IsNil(request.DstPassword) {
		query["DstPassword"] = request.DstPassword
	}

	if !dara.IsNil(request.DstResId) {
		query["DstResId"] = request.DstResId
	}

	if !dara.IsNil(request.DstUserName) {
		query["DstUserName"] = request.DstUserName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SlinkTaskId) {
		query["SlinkTaskId"] = request.SlinkTaskId
	}

	if !dara.IsNil(request.SrcDb) {
		query["SrcDb"] = request.SrcDb
	}

	if !dara.IsNil(request.SrcPassword) {
		query["SrcPassword"] = request.SrcPassword
	}

	if !dara.IsNil(request.SrcResId) {
		query["SrcResId"] = request.SrcResId
	}

	if !dara.IsNil(request.SrcUserName) {
		query["SrcUserName"] = request.SrcUserName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDataImportTask"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDataImportTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a data import task to import external data files, such as SQL scripts and CSV files, into a destination database instance.
//
// Description:
//
// The CreateDataImportTask operation creates a data import task. It supports importing SQL or CSV files stored in OSS or ECS, or directly passed files, into a destination database instance. By specifying the instance ID, database name, engine type, data source such as the OSS path, and import type, the system asynchronously or synchronously performs data write operations. This operation is applicable to scenarios such as data migration, initialization, and data backfilling. It returns a task ID for subsequent status query and management.
//
// @param request - CreateDataImportTaskRequest
//
// @return CreateDataImportTaskResponse
func (client *Client) CreateDataImportTask(request *CreateDataImportTaskRequest) (_result *CreateDataImportTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateDataImportTaskResponse{}
	_body, _err := client.CreateDataImportTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an AI gateway consumer for a PolarDB-X instance.
//
// Description:
//
// ***
//
// @param request - CreateGatewayConsumerForPolarDBXRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateGatewayConsumerForPolarDBXResponse
func (client *Client) CreateGatewayConsumerForPolarDBXWithOptions(request *CreateGatewayConsumerForPolarDBXRequest, runtime *dara.RuntimeOptions) (_result *CreateGatewayConsumerForPolarDBXResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateGatewayConsumerForPolarDBX"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateGatewayConsumerForPolarDBXResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an AI gateway consumer for a PolarDB-X instance.
//
// Description:
//
// ***
//
// @param request - CreateGatewayConsumerForPolarDBXRequest
//
// @return CreateGatewayConsumerForPolarDBXResponse
func (client *Client) CreateGatewayConsumerForPolarDBX(request *CreateGatewayConsumerForPolarDBXRequest) (_result *CreateGatewayConsumerForPolarDBXResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateGatewayConsumerForPolarDBXResponse{}
	_body, _err := client.CreateGatewayConsumerForPolarDBXWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a GDN instance.
//
// @param request - CreateGdnInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateGdnInstanceResponse
func (client *Client) CreateGdnInstanceWithOptions(request *CreateGdnInstanceRequest, runtime *dara.RuntimeOptions) (_result *CreateGdnInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.GdnMode) {
		query["GdnMode"] = request.GdnMode
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RplConflictStrategy) {
		query["RplConflictStrategy"] = request.RplConflictStrategy
	}

	if !dara.IsNil(request.RplDmlStrategy) {
		query["RplDmlStrategy"] = request.RplDmlStrategy
	}

	if !dara.IsNil(request.RplSyncDdl) {
		query["RplSyncDdl"] = request.RplSyncDdl
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateGdnInstance"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateGdnInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a GDN instance.
//
// @param request - CreateGdnInstanceRequest
//
// @return CreateGdnInstanceResponse
func (client *Client) CreateGdnInstance(request *CreateGdnInstanceRequest) (_result *CreateGdnInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateGdnInstanceResponse{}
	_body, _err := client.CreateGdnInstanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds a secondary instance to a global database network (GDN).
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - CreateGdnStandbyMemberRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateGdnStandbyMemberResponse
func (client *Client) CreateGdnStandbyMemberWithOptions(request *CreateGdnStandbyMemberRequest, runtime *dara.RuntimeOptions) (_result *CreateGdnStandbyMemberResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AutoRenew) {
		query["AutoRenew"] = request.AutoRenew
	}

	if !dara.IsNil(request.CNNodeCount) {
		query["CNNodeCount"] = request.CNNodeCount
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CloneInstanceName) {
		query["CloneInstanceName"] = request.CloneInstanceName
	}

	if !dara.IsNil(request.CnClass) {
		query["CnClass"] = request.CnClass
	}

	if !dara.IsNil(request.DNNodeCount) {
		query["DNNodeCount"] = request.DNNodeCount
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.DnClass) {
		query["DnClass"] = request.DnClass
	}

	if !dara.IsNil(request.EngineVersion) {
		query["EngineVersion"] = request.EngineVersion
	}

	if !dara.IsNil(request.NetworkType) {
		query["NetworkType"] = request.NetworkType
	}

	if !dara.IsNil(request.PayType) {
		query["PayType"] = request.PayType
	}

	if !dara.IsNil(request.Period) {
		query["Period"] = request.Period
	}

	if !dara.IsNil(request.PrimaryZone) {
		query["PrimaryZone"] = request.PrimaryZone
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.SecondaryZone) {
		query["SecondaryZone"] = request.SecondaryZone
	}

	if !dara.IsNil(request.Series) {
		query["Series"] = request.Series
	}

	if !dara.IsNil(request.SourceInstanceRegion) {
		query["SourceInstanceRegion"] = request.SourceInstanceRegion
	}

	if !dara.IsNil(request.StorageType) {
		query["StorageType"] = request.StorageType
	}

	if !dara.IsNil(request.TertiaryZone) {
		query["TertiaryZone"] = request.TertiaryZone
	}

	if !dara.IsNil(request.TopologyType) {
		query["TopologyType"] = request.TopologyType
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateGdnStandbyMember"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateGdnStandbyMemberResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds a secondary instance to a global database network (GDN).
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - CreateGdnStandbyMemberRequest
//
// @return CreateGdnStandbyMemberResponse
func (client *Client) CreateGdnStandbyMember(request *CreateGdnStandbyMemberRequest) (_result *CreateGdnStandbyMemberResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateGdnStandbyMemberResponse{}
	_body, _err := client.CreateGdnStandbyMemberWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables the memory engine.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - CreateMem0Request
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateMem0Response
func (client *Client) CreateMem0WithOptions(request *CreateMem0Request, runtime *dara.RuntimeOptions) (_result *CreateMem0Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateMem0"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateMem0Response{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables the memory engine.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - CreateMem0Request
//
// @return CreateMem0Response
func (client *Client) CreateMem0(request *CreateMem0Request) (_result *CreateMem0Response, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateMem0Response{}
	_body, _err := client.CreateMem0WithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a PolarDBX Search instance.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - CreateOpenSearchRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateOpenSearchResponse
func (client *Client) CreateOpenSearchWithOptions(request *CreateOpenSearchRequest, runtime *dara.RuntimeOptions) (_result *CreateOpenSearchResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AutoRenew) {
		query["AutoRenew"] = request.AutoRenew
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DBInstanceDescription) {
		query["DBInstanceDescription"] = request.DBInstanceDescription
	}

	if !dara.IsNil(request.DBNodeClass) {
		query["DBNodeClass"] = request.DBNodeClass
	}

	if !dara.IsNil(request.EngineVersion) {
		query["EngineVersion"] = request.EngineVersion
	}

	if !dara.IsNil(request.InstanceSpec) {
		query["InstanceSpec"] = request.InstanceSpec
	}

	if !dara.IsNil(request.NodeCount) {
		query["NodeCount"] = request.NodeCount
	}

	if !dara.IsNil(request.PayType) {
		query["PayType"] = request.PayType
	}

	if !dara.IsNil(request.Period) {
		query["Period"] = request.Period
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.StorageSpace) {
		query["StorageSpace"] = request.StorageSpace
	}

	if !dara.IsNil(request.StorageType) {
		query["StorageType"] = request.StorageType
	}

	if !dara.IsNil(request.TopologyType) {
		query["TopologyType"] = request.TopologyType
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

	if !dara.IsNil(request.Zone2) {
		query["Zone2"] = request.Zone2
	}

	if !dara.IsNil(request.Zone3) {
		query["Zone3"] = request.Zone3
	}

	if !dara.IsNil(request.ZoneId) {
		query["ZoneId"] = request.ZoneId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateOpenSearch"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateOpenSearchResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a PolarDBX Search instance.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - CreateOpenSearchRequest
//
// @return CreateOpenSearchResponse
func (client *Client) CreateOpenSearch(request *CreateOpenSearchRequest) (_result *CreateOpenSearchResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateOpenSearchResponse{}
	_body, _err := client.CreateOpenSearchWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a PolarDB-X Search instance account.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - CreateOpenSearchAccountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateOpenSearchAccountResponse
func (client *Client) CreateOpenSearchAccountWithOptions(request *CreateOpenSearchAccountRequest, runtime *dara.RuntimeOptions) (_result *CreateOpenSearchAccountResponse, _err error) {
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

	if !dara.IsNil(request.AccountPassword) {
		query["AccountPassword"] = request.AccountPassword
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateOpenSearchAccount"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateOpenSearchAccountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a PolarDB-X Search instance account.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - CreateOpenSearchAccountRequest
//
// @return CreateOpenSearchAccountResponse
func (client *Client) CreateOpenSearchAccount(request *CreateOpenSearchAccountRequest) (_result *CreateOpenSearchAccountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateOpenSearchAccountResponse{}
	_body, _err := client.CreateOpenSearchAccountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a whitelist group for PolarDB-X Search.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - CreateOpenSearchWhitelistGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateOpenSearchWhitelistGroupResponse
func (client *Client) CreateOpenSearchWhitelistGroupWithOptions(request *CreateOpenSearchWhitelistGroupRequest, runtime *dara.RuntimeOptions) (_result *CreateOpenSearchWhitelistGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.GroupName) {
		query["GroupName"] = request.GroupName
	}

	if !dara.IsNil(request.IPs) {
		query["IPs"] = request.IPs
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Remark) {
		query["Remark"] = request.Remark
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateOpenSearchWhitelistGroup"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateOpenSearchWhitelistGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a whitelist group for PolarDB-X Search.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - CreateOpenSearchWhitelistGroupRequest
//
// @return CreateOpenSearchWhitelistGroupResponse
func (client *Client) CreateOpenSearchWhitelistGroup(request *CreateOpenSearchWhitelistGroupRequest) (_result *CreateOpenSearchWhitelistGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateOpenSearchWhitelistGroupResponse{}
	_body, _err := client.CreateOpenSearchWhitelistGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a Supabase instance.
//
// Description:
//
// ***
//
// @param request - CreatePolardbxSupabaseInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreatePolardbxSupabaseInstanceResponse
func (client *Client) CreatePolardbxSupabaseInstanceWithOptions(request *CreatePolardbxSupabaseInstanceRequest, runtime *dara.RuntimeOptions) (_result *CreatePolardbxSupabaseInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AutoRenew) {
		query["AutoRenew"] = request.AutoRenew
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DashboardPassword) {
		query["DashboardPassword"] = request.DashboardPassword
	}

	if !dara.IsNil(request.DbInstanceDescription) {
		query["DbInstanceDescription"] = request.DbInstanceDescription
	}

	if !dara.IsNil(request.DbPassword) {
		query["DbPassword"] = request.DbPassword
	}

	if !dara.IsNil(request.NodeSpec) {
		query["NodeSpec"] = request.NodeSpec
	}

	if !dara.IsNil(request.PayType) {
		query["PayType"] = request.PayType
	}

	if !dara.IsNil(request.Period) {
		query["Period"] = request.Period
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.TenantMode) {
		query["TenantMode"] = request.TenantMode
	}

	if !dara.IsNil(request.UsedTime) {
		query["UsedTime"] = request.UsedTime
	}

	if !dara.IsNil(request.VSwitchId) {
		query["VSwitchId"] = request.VSwitchId
	}

	if !dara.IsNil(request.VpcId) {
		query["VpcId"] = request.VpcId
	}

	if !dara.IsNil(request.ZoneId) {
		query["ZoneId"] = request.ZoneId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreatePolardbxSupabaseInstance"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreatePolardbxSupabaseInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a Supabase instance.
//
// Description:
//
// ***
//
// @param request - CreatePolardbxSupabaseInstanceRequest
//
// @return CreatePolardbxSupabaseInstanceResponse
func (client *Client) CreatePolardbxSupabaseInstance(request *CreatePolardbxSupabaseInstanceRequest) (_result *CreatePolardbxSupabaseInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreatePolardbxSupabaseInstanceResponse{}
	_body, _err := client.CreatePolardbxSupabaseInstanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an Agent file service instance.
//
// Description:
//
// Creates an Agent file service instance.
//
// @param request - CreatePxfsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreatePxfsResponse
func (client *Client) CreatePxfsWithOptions(request *CreatePxfsRequest, runtime *dara.RuntimeOptions) (_result *CreatePxfsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClassCode) {
		query["ClassCode"] = request.ClassCode
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.NodeCount) {
		query["NodeCount"] = request.NodeCount
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SecurityIPList) {
		query["SecurityIPList"] = request.SecurityIPList
	}

	if !dara.IsNil(request.StorageSize) {
		query["StorageSize"] = request.StorageSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreatePxfs"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreatePxfsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an Agent file service instance.
//
// Description:
//
// Creates an Agent file service instance.
//
// @param request - CreatePxfsRequest
//
// @return CreatePxfsResponse
func (client *Client) CreatePxfs(request *CreatePxfsRequest) (_result *CreatePxfsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreatePxfsResponse{}
	_body, _err := client.CreatePxfsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Issues an access token for the Agent file service.
//
// Description:
//
// Issues an access token for the Agent file service.
//
// @param request - CreatePxfsAccessTokenRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreatePxfsAccessTokenResponse
func (client *Client) CreatePxfsAccessTokenWithOptions(request *CreatePxfsAccessTokenRequest, runtime *dara.RuntimeOptions) (_result *CreatePxfsAccessTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.IdentityName) {
		query["IdentityName"] = request.IdentityName
	}

	if !dara.IsNil(request.Label) {
		query["Label"] = request.Label
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TenantId) {
		query["TenantId"] = request.TenantId
	}

	if !dara.IsNil(request.TtlSeconds) {
		query["TtlSeconds"] = request.TtlSeconds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreatePxfsAccessToken"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreatePxfsAccessTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Issues an access token for the Agent file service.
//
// Description:
//
// Issues an access token for the Agent file service.
//
// @param request - CreatePxfsAccessTokenRequest
//
// @return CreatePxfsAccessTokenResponse
func (client *Client) CreatePxfsAccessToken(request *CreatePxfsAccessTokenRequest) (_result *CreatePxfsAccessTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreatePxfsAccessTokenResponse{}
	_body, _err := client.CreatePxfsAccessTokenWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an Agent file service tenant.
//
// Description:
//
// Creates an Agent file service tenant.
//
// @param request - CreatePxfsTenantRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreatePxfsTenantResponse
func (client *Client) CreatePxfsTenantWithOptions(request *CreatePxfsTenantRequest, runtime *dara.RuntimeOptions) (_result *CreatePxfsTenantResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.QuotaBytes) {
		query["QuotaBytes"] = request.QuotaBytes
	}

	if !dara.IsNil(request.QuotaFiles) {
		query["QuotaFiles"] = request.QuotaFiles
	}

	if !dara.IsNil(request.RateLimitRps) {
		query["RateLimitRps"] = request.RateLimitRps
	}

	if !dara.IsNil(request.RateLimitWbps) {
		query["RateLimitWbps"] = request.RateLimitWbps
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TenantId) {
		query["TenantId"] = request.TenantId
	}

	if !dara.IsNil(request.TenantName) {
		query["TenantName"] = request.TenantName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreatePxfsTenant"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreatePxfsTenantResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an Agent file service tenant.
//
// Description:
//
// Creates an Agent file service tenant.
//
// @param request - CreatePxfsTenantRequest
//
// @return CreatePxfsTenantResponse
func (client *Client) CreatePxfsTenant(request *CreatePxfsTenantRequest) (_result *CreatePxfsTenantResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreatePxfsTenantResponse{}
	_body, _err := client.CreatePxfsTenantWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a tenant identity for the Agent file service.
//
// Description:
//
// Creates a tenant identity for the Agent file service.
//
// @param request - CreatePxfsUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreatePxfsUserResponse
func (client *Client) CreatePxfsUserWithOptions(request *CreatePxfsUserRequest, runtime *dara.RuntimeOptions) (_result *CreatePxfsUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.IdentityName) {
		query["IdentityName"] = request.IdentityName
	}

	if !dara.IsNil(request.PosixGid) {
		query["PosixGid"] = request.PosixGid
	}

	if !dara.IsNil(request.PosixUid) {
		query["PosixUid"] = request.PosixUid
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Role) {
		query["Role"] = request.Role
	}

	if !dara.IsNil(request.TenantId) {
		query["TenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreatePxfsUser"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreatePxfsUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a tenant identity for the Agent file service.
//
// Description:
//
// Creates a tenant identity for the Agent file service.
//
// @param request - CreatePxfsUserRequest
//
// @return CreatePxfsUserResponse
func (client *Client) CreatePxfsUser(request *CreatePxfsUserRequest) (_result *CreatePxfsUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreatePxfsUserResponse{}
	_body, _err := client.CreatePxfsUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a PXFuse node.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - CreatePxfuseRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreatePxfuseResponse
func (client *Client) CreatePxfuseWithOptions(request *CreatePxfuseRequest, runtime *dara.RuntimeOptions) (_result *CreatePxfuseResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreatePxfuse"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreatePxfuseResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a PXFuse node.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - CreatePxfuseRequest
//
// @return CreatePxfuseResponse
func (client *Client) CreatePxfuse(request *CreatePxfuseRequest) (_result *CreatePxfuseResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreatePxfuseResponse{}
	_body, _err := client.CreatePxfuseWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a health check on the replication link during data migration.
//
// Description:
//
// Initiates a diagnostic task for the replication link during the data synchronization phase to check for anomalies such as latency, interruption, and data inconsistency.
//
// @param request - CreateRplInspectionTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateRplInspectionTaskResponse
func (client *Client) CreateRplInspectionTaskWithOptions(request *CreateRplInspectionTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateRplInspectionTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DstDb) {
		query["DstDb"] = request.DstDb
	}

	if !dara.IsNil(request.DstPassword) {
		query["DstPassword"] = request.DstPassword
	}

	if !dara.IsNil(request.DstResId) {
		query["DstResId"] = request.DstResId
	}

	if !dara.IsNil(request.DstUserName) {
		query["DstUserName"] = request.DstUserName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SlinkTaskId) {
		query["SlinkTaskId"] = request.SlinkTaskId
	}

	if !dara.IsNil(request.SrcPassword) {
		query["SrcPassword"] = request.SrcPassword
	}

	if !dara.IsNil(request.SrcUserName) {
		query["SrcUserName"] = request.SrcUserName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateRplInspectionTask"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateRplInspectionTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a health check on the replication link during data migration.
//
// Description:
//
// Initiates a diagnostic task for the replication link during the data synchronization phase to check for anomalies such as latency, interruption, and data inconsistency.
//
// @param request - CreateRplInspectionTaskRequest
//
// @return CreateRplInspectionTaskResponse
func (client *Client) CreateRplInspectionTask(request *CreateRplInspectionTaskRequest) (_result *CreateRplInspectionTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateRplInspectionTaskResponse{}
	_body, _err := client.CreateRplInspectionTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an SQL statement evaluation task. This operation submits SQL statements for static analysis and risk assessment, and outputs execution risks and compatibility issues on the target database instance.
//
// @param request - CreateSQLEvaluateTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSQLEvaluateTaskResponse
func (client *Client) CreateSQLEvaluateTaskWithOptions(request *CreateSQLEvaluateTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateSQLEvaluateTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.DstDb) {
		query["DstDb"] = request.DstDb
	}

	if !dara.IsNil(request.DstPassword) {
		query["DstPassword"] = request.DstPassword
	}

	if !dara.IsNil(request.DstResId) {
		query["DstResId"] = request.DstResId
	}

	if !dara.IsNil(request.DstUserName) {
		query["DstUserName"] = request.DstUserName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SlinkTaskDesc) {
		query["SlinkTaskDesc"] = request.SlinkTaskDesc
	}

	if !dara.IsNil(request.SlinkTaskId) {
		query["SlinkTaskId"] = request.SlinkTaskId
	}

	if !dara.IsNil(request.SrcDb) {
		query["SrcDb"] = request.SrcDb
	}

	if !dara.IsNil(request.SrcPassword) {
		query["SrcPassword"] = request.SrcPassword
	}

	if !dara.IsNil(request.SrcResId) {
		query["SrcResId"] = request.SrcResId
	}

	if !dara.IsNil(request.SrcResType) {
		query["SrcResType"] = request.SrcResType
	}

	if !dara.IsNil(request.SrcUserName) {
		query["SrcUserName"] = request.SrcUserName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSQLEvaluateTask"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSQLEvaluateTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an SQL statement evaluation task. This operation submits SQL statements for static analysis and risk assessment, and outputs execution risks and compatibility issues on the target database instance.
//
// @param request - CreateSQLEvaluateTaskRequest
//
// @return CreateSQLEvaluateTaskResponse
func (client *Client) CreateSQLEvaluateTask(request *CreateSQLEvaluateTaskRequest) (_result *CreateSQLEvaluateTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateSQLEvaluateTaskResponse{}
	_body, _err := client.CreateSQLEvaluateTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a service account.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - CreateServiceAccountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateServiceAccountResponse
func (client *Client) CreateServiceAccountWithOptions(request *CreateServiceAccountRequest, runtime *dara.RuntimeOptions) (_result *CreateServiceAccountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ServiceAccountType) {
		query["ServiceAccountType"] = request.ServiceAccountType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateServiceAccount"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateServiceAccountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a service account.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - CreateServiceAccountRequest
//
// @return CreateServiceAccountResponse
func (client *Client) CreateServiceAccount(request *CreateServiceAccountRequest) (_result *CreateServiceAccountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateServiceAccountResponse{}
	_body, _err := client.CreateServiceAccountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a resource storage pool.
//
// @param request - CreateStoragePoolRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateStoragePoolResponse
func (client *Client) CreateStoragePoolWithOptions(request *CreateStoragePoolRequest, runtime *dara.RuntimeOptions) (_result *CreateStoragePoolResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.StoragePoolDNList) {
		query["StoragePoolDNList"] = request.StoragePoolDNList
	}

	if !dara.IsNil(request.StoragePoolName) {
		query["StoragePoolName"] = request.StoragePoolName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateStoragePool"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateStoragePoolResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a resource storage pool.
//
// @param request - CreateStoragePoolRequest
//
// @return CreateStoragePoolResponse
func (client *Client) CreateStoragePool(request *CreateStoragePoolRequest) (_result *CreateStoragePoolResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateStoragePoolResponse{}
	_body, _err := client.CreateStoragePoolWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a database schema import task. This operation imports SQL script files or text content that contains DDL statements into a target database instance and automatically executes structured operations such as creating tables, indexes, views, and stored procedures.
//
// @param request - CreateStructureImportTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateStructureImportTaskResponse
func (client *Client) CreateStructureImportTaskWithOptions(request *CreateStructureImportTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateStructureImportTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SlinkTaskId) {
		query["SlinkTaskId"] = request.SlinkTaskId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Config) {
		body["Config"] = request.Config
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateStructureImportTask"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateStructureImportTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a database schema import task. This operation imports SQL script files or text content that contains DDL statements into a target database instance and automatically executes structured operations such as creating tables, indexes, views, and stored procedures.
//
// @param request - CreateStructureImportTaskRequest
//
// @return CreateStructureImportTaskResponse
func (client *Client) CreateStructureImportTask(request *CreateStructureImportTaskRequest) (_result *CreateStructureImportTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateStructureImportTaskResponse{}
	_body, _err := client.CreateStructureImportTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a custom endpoint.
//
// Description:
//
// ***
//
// @param request - CreateSubCNInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSubCNInstanceResponse
func (client *Client) CreateSubCNInstanceWithOptions(request *CreateSubCNInstanceRequest, runtime *dara.RuntimeOptions) (_result *CreateSubCNInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.IsAutoCreate) {
		query["IsAutoCreate"] = request.IsAutoCreate
	}

	if !dara.IsNil(request.ReadType) {
		query["ReadType"] = request.ReadType
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSubCNInstance"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSubCNInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a custom endpoint.
//
// Description:
//
// ***
//
// @param request - CreateSubCNInstanceRequest
//
// @return CreateSubCNInstanceResponse
func (client *Client) CreateSubCNInstance(request *CreateSubCNInstanceRequest) (_result *CreateSubCNInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateSubCNInstanceResponse{}
	_body, _err := client.CreateSubCNInstanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables the public endpoint for Supabase.
//
// Description:
//
// ***
//
// @param request - CreateSupabaseNetTypeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSupabaseNetTypeResponse
func (client *Client) CreateSupabaseNetTypeWithOptions(request *CreateSupabaseNetTypeRequest, runtime *dara.RuntimeOptions) (_result *CreateSupabaseNetTypeResponse, _err error) {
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

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSupabaseNetType"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSupabaseNetTypeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables the public endpoint for Supabase.
//
// Description:
//
// ***
//
// @param request - CreateSupabaseNetTypeRequest
//
// @return CreateSupabaseNetTypeResponse
func (client *Client) CreateSupabaseNetType(request *CreateSupabaseNetTypeRequest) (_result *CreateSupabaseNetTypeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateSupabaseNetTypeResponse{}
	_body, _err := client.CreateSupabaseNetTypeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a privileged user. Each instance can have only one privileged user.
//
// @param request - CreateSuperAccountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSuperAccountResponse
func (client *Client) CreateSuperAccountWithOptions(request *CreateSuperAccountRequest, runtime *dara.RuntimeOptions) (_result *CreateSuperAccountResponse, _err error) {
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

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSuperAccount"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSuperAccountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a privileged user. Each instance can have only one privileged user.
//
// @param request - CreateSuperAccountRequest
//
// @return CreateSuperAccountResponse
func (client *Client) CreateSuperAccount(request *CreateSuperAccountRequest) (_result *CreateSuperAccountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateSuperAccountResponse{}
	_body, _err := client.CreateSuperAccountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a conversion task to change a specific status or configuration of an instance.
//
// @param request - CreateTransformOperationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateTransformOperationResponse
func (client *Client) CreateTransformOperationWithOptions(request *CreateTransformOperationRequest, runtime *dara.RuntimeOptions) (_result *CreateTransformOperationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.Operation) {
		query["Operation"] = request.Operation
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateTransformOperation"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateTransformOperationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a conversion task to change a specific status or configuration of an instance.
//
// @param request - CreateTransformOperationRequest
//
// @return CreateTransformOperationResponse
func (client *Client) CreateTransformOperation(request *CreateTransformOperationRequest) (_result *CreateTransformOperationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateTransformOperationResponse{}
	_body, _err := client.CreateTransformOperationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Calls the DeleteAccount operation to delete an account.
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

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SecurityAccountName) {
		query["SecurityAccountName"] = request.SecurityAccountName
	}

	if !dara.IsNil(request.SecurityAccountPassword) {
		query["SecurityAccountPassword"] = request.SecurityAccountPassword
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteAccount"),
		Version:     dara.String("2020-02-02"),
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
// Calls the DeleteAccount operation to delete an account.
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
// Deletes the context service.
//
// Description:
//
// Deletes the custom endpoint of a specified database instance and disables access to the domain name.
//
// @param request - DeleteContext0Request
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteContext0Response
func (client *Client) DeleteContext0WithOptions(request *DeleteContext0Request, runtime *dara.RuntimeOptions) (_result *DeleteContext0Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteContext0"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteContext0Response{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes the context service.
//
// Description:
//
// Deletes the custom endpoint of a specified database instance and disables access to the domain name.
//
// @param request - DeleteContext0Request
//
// @return DeleteContext0Response
func (client *Client) DeleteContext0(request *DeleteContext0Request) (_result *DeleteContext0Response, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteContext0Response{}
	_body, _err := client.DeleteContext0WithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes ContextDB-X.
//
// Description:
//
// Deletes the custom endpoint of a specified database instance and disables access to the domain name.
//
// @param request - DeleteContextDBRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteContextDBResponse
func (client *Client) DeleteContextDBWithOptions(request *DeleteContextDBRequest, runtime *dara.RuntimeOptions) (_result *DeleteContextDBResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteContextDB"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteContextDBResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes ContextDB-X.
//
// Description:
//
// Deletes the custom endpoint of a specified database instance and disables access to the domain name.
//
// @param request - DeleteContextDBRequest
//
// @return DeleteContextDBResponse
func (client *Client) DeleteContextDB(request *DeleteContextDBRequest) (_result *DeleteContextDBResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteContextDBResponse{}
	_body, _err := client.DeleteContextDBWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a custom endpoint domain name.
//
// Description:
//
// Deletes the custom endpoint of a specified database instance and disables access through the domain name.
//
// @param request - DeleteCustomEndpointRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteCustomEndpointResponse
func (client *Client) DeleteCustomEndpointWithOptions(request *DeleteCustomEndpointRequest, runtime *dara.RuntimeOptions) (_result *DeleteCustomEndpointResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CustomEndpointId) {
		query["CustomEndpointId"] = request.CustomEndpointId
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteCustomEndpoint"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteCustomEndpointResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a custom endpoint domain name.
//
// Description:
//
// Deletes the custom endpoint of a specified database instance and disables access through the domain name.
//
// @param request - DeleteCustomEndpointRequest
//
// @return DeleteCustomEndpointResponse
func (client *Client) DeleteCustomEndpoint(request *DeleteCustomEndpointRequest) (_result *DeleteCustomEndpointResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteCustomEndpointResponse{}
	_body, _err := client.DeleteCustomEndpointWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Calls the DeleteDB operation to delete a database.
//
// @param request - DeleteDBRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDBResponse
func (client *Client) DeleteDBWithOptions(request *DeleteDBRequest, runtime *dara.RuntimeOptions) (_result *DeleteDBResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.DbName) {
		query["DbName"] = request.DbName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDB"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDBResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Calls the DeleteDB operation to delete a database.
//
// @param request - DeleteDBRequest
//
// @return DeleteDBResponse
func (client *Client) DeleteDB(request *DeleteDBRequest) (_result *DeleteDBResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteDBResponse{}
	_body, _err := client.DeleteDBWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an instance.
//
// @param request - DeleteDBInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDBInstanceResponse
func (client *Client) DeleteDBInstanceWithOptions(request *DeleteDBInstanceRequest, runtime *dara.RuntimeOptions) (_result *DeleteDBInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDBInstance"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDBInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an instance.
//
// @param request - DeleteDBInstanceRequest
//
// @return DeleteDBInstanceResponse
func (client *Client) DeleteDBInstance(request *DeleteDBInstanceRequest) (_result *DeleteDBInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteDBInstanceResponse{}
	_body, _err := client.DeleteDBInstanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an assessment import task.
//
// Description:
//
// Deletes a created assessment task and performs subsequent data import operations.
//
// @param request - DeleteEvaluateAndImportTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteEvaluateAndImportTaskResponse
func (client *Client) DeleteEvaluateAndImportTaskWithOptions(request *DeleteEvaluateAndImportTaskRequest, runtime *dara.RuntimeOptions) (_result *DeleteEvaluateAndImportTaskResponse, _err error) {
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

	if !dara.IsNil(request.SlinkTaskId) {
		query["SlinkTaskId"] = request.SlinkTaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteEvaluateAndImportTask"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteEvaluateAndImportTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an assessment import task.
//
// Description:
//
// Deletes a created assessment task and performs subsequent data import operations.
//
// @param request - DeleteEvaluateAndImportTaskRequest
//
// @return DeleteEvaluateAndImportTaskResponse
func (client *Client) DeleteEvaluateAndImportTask(request *DeleteEvaluateAndImportTaskRequest) (_result *DeleteEvaluateAndImportTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteEvaluateAndImportTaskResponse{}
	_body, _err := client.DeleteEvaluateAndImportTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a global database network (GDN) instance.
//
// @param request - DeleteGdnInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteGdnInstanceResponse
func (client *Client) DeleteGdnInstanceWithOptions(request *DeleteGdnInstanceRequest, runtime *dara.RuntimeOptions) (_result *DeleteGdnInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GdnInstanceName) {
		query["GdnInstanceName"] = request.GdnInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteGdnInstance"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteGdnInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a global database network (GDN) instance.
//
// @param request - DeleteGdnInstanceRequest
//
// @return DeleteGdnInstanceResponse
func (client *Client) DeleteGdnInstance(request *DeleteGdnInstanceRequest) (_result *DeleteGdnInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteGdnInstanceResponse{}
	_body, _err := client.DeleteGdnInstanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables the memory engine.
//
// Description:
//
// Deletes the custom endpoint of a specified database instance and disables access to the domain name.
//
// @param request - DeleteMem0Request
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteMem0Response
func (client *Client) DeleteMem0WithOptions(request *DeleteMem0Request, runtime *dara.RuntimeOptions) (_result *DeleteMem0Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteMem0"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteMem0Response{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables the memory engine.
//
// Description:
//
// Deletes the custom endpoint of a specified database instance and disables access to the domain name.
//
// @param request - DeleteMem0Request
//
// @return DeleteMem0Response
func (client *Client) DeleteMem0(request *DeleteMem0Request) (_result *DeleteMem0Response, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteMem0Response{}
	_body, _err := client.DeleteMem0WithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Releases a PolarDB-X Search instance.
//
// Description:
//
// Deletes the custom endpoint of a specified database instance and disables access to the domain name.
//
// @param request - DeleteOpenSearchRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteOpenSearchResponse
func (client *Client) DeleteOpenSearchWithOptions(request *DeleteOpenSearchRequest, runtime *dara.RuntimeOptions) (_result *DeleteOpenSearchResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteOpenSearch"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteOpenSearchResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Releases a PolarDB-X Search instance.
//
// Description:
//
// Deletes the custom endpoint of a specified database instance and disables access to the domain name.
//
// @param request - DeleteOpenSearchRequest
//
// @return DeleteOpenSearchResponse
func (client *Client) DeleteOpenSearch(request *DeleteOpenSearchRequest) (_result *DeleteOpenSearchResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteOpenSearchResponse{}
	_body, _err := client.DeleteOpenSearchWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a PolarDB-X Search instance account.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - DeleteOpenSearchAccountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteOpenSearchAccountResponse
func (client *Client) DeleteOpenSearchAccountWithOptions(request *DeleteOpenSearchAccountRequest, runtime *dara.RuntimeOptions) (_result *DeleteOpenSearchAccountResponse, _err error) {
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

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteOpenSearchAccount"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteOpenSearchAccountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a PolarDB-X Search instance account.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - DeleteOpenSearchAccountRequest
//
// @return DeleteOpenSearchAccountResponse
func (client *Client) DeleteOpenSearchAccount(request *DeleteOpenSearchAccountRequest) (_result *DeleteOpenSearchAccountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteOpenSearchAccountResponse{}
	_body, _err := client.DeleteOpenSearchAccountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a PolarDB-X Search whitelist group.
//
// Description:
//
// - Binary log files are retained for 15 days by default.
//
// - The returned log list includes all log records whose end time is later than the query start time and whose start time is earlier than the query end time.
//
// - If DownloadLink is not NULL, you can use this URL to download the backup file. The URL is valid for two days after it is generated. Download the file before it expires.
//
// @param request - DeleteOpenSearchWhitelistGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteOpenSearchWhitelistGroupResponse
func (client *Client) DeleteOpenSearchWhitelistGroupWithOptions(request *DeleteOpenSearchWhitelistGroupRequest, runtime *dara.RuntimeOptions) (_result *DeleteOpenSearchWhitelistGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.GroupId) {
		query["GroupId"] = request.GroupId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteOpenSearchWhitelistGroup"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteOpenSearchWhitelistGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a PolarDB-X Search whitelist group.
//
// Description:
//
// - Binary log files are retained for 15 days by default.
//
// - The returned log list includes all log records whose end time is later than the query start time and whose start time is earlier than the query end time.
//
// - If DownloadLink is not NULL, you can use this URL to download the backup file. The URL is valid for two days after it is generated. Download the file before it expires.
//
// @param request - DeleteOpenSearchWhitelistGroupRequest
//
// @return DeleteOpenSearchWhitelistGroupResponse
func (client *Client) DeleteOpenSearchWhitelistGroup(request *DeleteOpenSearchWhitelistGroupRequest) (_result *DeleteOpenSearchWhitelistGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteOpenSearchWhitelistGroupResponse{}
	_body, _err := client.DeleteOpenSearchWhitelistGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a Supabase instance.
//
// Description:
//
// ***
//
// @param request - DeletePolardbxSupabaseInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeletePolardbxSupabaseInstanceResponse
func (client *Client) DeletePolardbxSupabaseInstanceWithOptions(request *DeletePolardbxSupabaseInstanceRequest, runtime *dara.RuntimeOptions) (_result *DeletePolardbxSupabaseInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeletePolardbxSupabaseInstance"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeletePolardbxSupabaseInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a Supabase instance.
//
// Description:
//
// ***
//
// @param request - DeletePolardbxSupabaseInstanceRequest
//
// @return DeletePolardbxSupabaseInstanceResponse
func (client *Client) DeletePolardbxSupabaseInstance(request *DeletePolardbxSupabaseInstanceRequest) (_result *DeletePolardbxSupabaseInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeletePolardbxSupabaseInstanceResponse{}
	_body, _err := client.DeletePolardbxSupabaseInstanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an Agent file service instance.
//
// Description:
//
// Deletes an Agent file service instance.
//
// @param request - DeletePxfsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeletePxfsResponse
func (client *Client) DeletePxfsWithOptions(request *DeletePxfsRequest, runtime *dara.RuntimeOptions) (_result *DeletePxfsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeletePxfs"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeletePxfsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an Agent file service instance.
//
// Description:
//
// Deletes an Agent file service instance.
//
// @param request - DeletePxfsRequest
//
// @return DeletePxfsResponse
func (client *Client) DeletePxfs(request *DeletePxfsRequest) (_result *DeletePxfsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeletePxfsResponse{}
	_body, _err := client.DeletePxfsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes the tenant identity for the Agent file service.
//
// Description:
//
// Deletes the tenant identity for the Agent file service.
//
// @param request - DeletePxfsUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeletePxfsUserResponse
func (client *Client) DeletePxfsUserWithOptions(request *DeletePxfsUserRequest, runtime *dara.RuntimeOptions) (_result *DeletePxfsUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.IdentityName) {
		query["IdentityName"] = request.IdentityName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TenantId) {
		query["TenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeletePxfsUser"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeletePxfsUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes the tenant identity for the Agent file service.
//
// Description:
//
// Deletes the tenant identity for the Agent file service.
//
// @param request - DeletePxfsUserRequest
//
// @return DeletePxfsUserResponse
func (client *Client) DeletePxfsUser(request *DeletePxfsUserRequest) (_result *DeletePxfsUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeletePxfsUserResponse{}
	_body, _err := client.DeletePxfsUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a PXFuse node.
//
// Description:
//
// Deletes the custom endpoint of a specified database instance and disables access to the domain name.
//
// @param request - DeletePxfuseRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeletePxfuseResponse
func (client *Client) DeletePxfuseWithOptions(request *DeletePxfuseRequest, runtime *dara.RuntimeOptions) (_result *DeletePxfuseResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeletePxfuse"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeletePxfuseResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a PXFuse node.
//
// Description:
//
// Deletes the custom endpoint of a specified database instance and disables access to the domain name.
//
// @param request - DeletePxfuseRequest
//
// @return DeletePxfuseResponse
func (client *Client) DeletePxfuse(request *DeletePxfuseRequest) (_result *DeletePxfuseResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeletePxfuseResponse{}
	_body, _err := client.DeletePxfuseWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a service account.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - DeleteServiceAccountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteServiceAccountResponse
func (client *Client) DeleteServiceAccountWithOptions(request *DeleteServiceAccountRequest, runtime *dara.RuntimeOptions) (_result *DeleteServiceAccountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ServiceAccountType) {
		query["ServiceAccountType"] = request.ServiceAccountType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteServiceAccount"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteServiceAccountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a service account.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - DeleteServiceAccountRequest
//
// @return DeleteServiceAccountResponse
func (client *Client) DeleteServiceAccount(request *DeleteServiceAccountRequest) (_result *DeleteServiceAccountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteServiceAccountResponse{}
	_body, _err := client.DeleteServiceAccountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a custom address.
//
// Description:
//
// ***
//
// @param request - DeleteSubCNInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteSubCNInstanceResponse
func (client *Client) DeleteSubCNInstanceWithOptions(request *DeleteSubCNInstanceRequest, runtime *dara.RuntimeOptions) (_result *DeleteSubCNInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.InstanceClusterName) {
		query["InstanceClusterName"] = request.InstanceClusterName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteSubCNInstance"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteSubCNInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a custom address.
//
// Description:
//
// ***
//
// @param request - DeleteSubCNInstanceRequest
//
// @return DeleteSubCNInstanceResponse
func (client *Client) DeleteSubCNInstance(request *DeleteSubCNInstanceRequest) (_result *DeleteSubCNInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteSubCNInstanceResponse{}
	_body, _err := client.DeleteSubCNInstanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Releases the public endpoint of a Supabase instance.
//
// Description:
//
// ***
//
// @param request - DeleteSupabaseNetTypeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteSupabaseNetTypeResponse
func (client *Client) DeleteSupabaseNetTypeWithOptions(request *DeleteSupabaseNetTypeRequest, runtime *dara.RuntimeOptions) (_result *DeleteSupabaseNetTypeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteSupabaseNetType"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteSupabaseNetTypeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Releases the public endpoint of a Supabase instance.
//
// Description:
//
// ***
//
// @param request - DeleteSupabaseNetTypeRequest
//
// @return DeleteSupabaseNetTypeResponse
func (client *Client) DeleteSupabaseNetType(request *DeleteSupabaseNetTypeRequest) (_result *DeleteSupabaseNetTypeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteSupabaseNetTypeResponse{}
	_body, _err := client.DeleteSupabaseNetTypeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of accounts.
//
// @param request - DescribeAccountListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAccountListResponse
func (client *Client) DescribeAccountListWithOptions(request *DescribeAccountListRequest, runtime *dara.RuntimeOptions) (_result *DescribeAccountListResponse, _err error) {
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

	if !dara.IsNil(request.AccountType) {
		query["AccountType"] = request.AccountType
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAccountList"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAccountListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of accounts.
//
// @param request - DescribeAccountListRequest
//
// @return DescribeAccountListResponse
func (client *Client) DescribeAccountList(request *DescribeAccountListRequest) (_result *DescribeAccountListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAccountListResponse{}
	_body, _err := client.DescribeAccountListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the O&M window configuration.
//
// @param request - DescribeActiveOperationMaintainConfRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeActiveOperationMaintainConfResponse
func (client *Client) DescribeActiveOperationMaintainConfWithOptions(request *DescribeActiveOperationMaintainConfRequest, runtime *dara.RuntimeOptions) (_result *DescribeActiveOperationMaintainConfResponse, _err error) {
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
		Action:      dara.String("DescribeActiveOperationMaintainConf"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeActiveOperationMaintainConfResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the O&M window configuration.
//
// @param request - DescribeActiveOperationMaintainConfRequest
//
// @return DescribeActiveOperationMaintainConfResponse
func (client *Client) DescribeActiveOperationMaintainConf(request *DescribeActiveOperationMaintainConfRequest) (_result *DescribeActiveOperationMaintainConfResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeActiveOperationMaintainConfResponse{}
	_body, _err := client.DescribeActiveOperationMaintainConfWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the total number of O&M events.
//
// @param request - DescribeActiveOperationTaskCountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeActiveOperationTaskCountResponse
func (client *Client) DescribeActiveOperationTaskCountWithOptions(request *DescribeActiveOperationTaskCountRequest, runtime *dara.RuntimeOptions) (_result *DescribeActiveOperationTaskCountResponse, _err error) {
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
		Action:      dara.String("DescribeActiveOperationTaskCount"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeActiveOperationTaskCountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the total number of O&M events.
//
// @param request - DescribeActiveOperationTaskCountRequest
//
// @return DescribeActiveOperationTaskCountResponse
func (client *Client) DescribeActiveOperationTaskCount(request *DescribeActiveOperationTaskCountRequest) (_result *DescribeActiveOperationTaskCountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeActiveOperationTaskCountResponse{}
	_body, _err := client.DescribeActiveOperationTaskCountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries O&M events.
//
// @param request - DescribeActiveOperationTasksRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeActiveOperationTasksResponse
func (client *Client) DescribeActiveOperationTasksWithOptions(request *DescribeActiveOperationTasksRequest, runtime *dara.RuntimeOptions) (_result *DescribeActiveOperationTasksResponse, _err error) {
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
		Action:      dara.String("DescribeActiveOperationTasks"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeActiveOperationTasksResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries O&M events.
//
// @param request - DescribeActiveOperationTasksRequest
//
// @return DescribeActiveOperationTasksResponse
func (client *Client) DescribeActiveOperationTasks(request *DescribeActiveOperationTasksRequest) (_result *DescribeActiveOperationTasksResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeActiveOperationTasksResponse{}
	_body, _err := client.DescribeActiveOperationTasksWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists cold storage tables.
//
// @param request - DescribeArchiveTableListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeArchiveTableListResponse
func (client *Client) DescribeArchiveTableListWithOptions(request *DescribeArchiveTableListRequest, runtime *dara.RuntimeOptions) (_result *DescribeArchiveTableListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.PageIndex) {
		query["PageIndex"] = request.PageIndex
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

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	if !dara.IsNil(request.TableName) {
		query["TableName"] = request.TableName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeArchiveTableList"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeArchiveTableListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists cold storage tables.
//
// @param request - DescribeArchiveTableListRequest
//
// @return DescribeArchiveTableListResponse
func (client *Client) DescribeArchiveTableList(request *DescribeArchiveTableListRequest) (_result *DescribeArchiveTableListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeArchiveTableListResponse{}
	_body, _err := client.DescribeArchiveTableListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of zones that support cross-region operations, typically used for multi-region deployment or data replication scenarios.
//
// @param request - DescribeAvailableCrossRegionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAvailableCrossRegionsResponse
func (client *Client) DescribeAvailableCrossRegionsWithOptions(request *DescribeAvailableCrossRegionsRequest, runtime *dara.RuntimeOptions) (_result *DescribeAvailableCrossRegionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAvailableCrossRegions"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAvailableCrossRegionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of zones that support cross-region operations, typically used for multi-region deployment or data replication scenarios.
//
// @param request - DescribeAvailableCrossRegionsRequest
//
// @return DescribeAvailableCrossRegionsResponse
func (client *Client) DescribeAvailableCrossRegions(request *DescribeAvailableCrossRegionsRequest) (_result *DescribeAvailableCrossRegionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAvailableCrossRegionsResponse{}
	_body, _err := client.DescribeAvailableCrossRegionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the backup settings of an instance.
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
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeBackupPolicy"),
		Version:     dara.String("2020-02-02"),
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
// Queries the backup settings of an instance.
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
// Queries the details of a backup set.
//
// @param request - DescribeBackupSetRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeBackupSetResponse
func (client *Client) DescribeBackupSetWithOptions(request *DescribeBackupSetRequest, runtime *dara.RuntimeOptions) (_result *DescribeBackupSetResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BackupSetId) {
		query["BackupSetId"] = request.BackupSetId
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.DestCrossRegion) {
		query["DestCrossRegion"] = request.DestCrossRegion
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeBackupSet"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeBackupSetResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a backup set.
//
// @param request - DescribeBackupSetRequest
//
// @return DescribeBackupSetResponse
func (client *Client) DescribeBackupSet(request *DescribeBackupSetRequest) (_result *DescribeBackupSetResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeBackupSetResponse{}
	_body, _err := client.DescribeBackupSetWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of backup sets.
//
// @param request - DescribeBackupSetListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeBackupSetListResponse
func (client *Client) DescribeBackupSetListWithOptions(request *DescribeBackupSetListRequest, runtime *dara.RuntimeOptions) (_result *DescribeBackupSetListResponse, _err error) {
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
		Action:      dara.String("DescribeBackupSetList"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeBackupSetListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of backup sets.
//
// @param request - DescribeBackupSetListRequest
//
// @return DescribeBackupSetListResponse
func (client *Client) DescribeBackupSetList(request *DescribeBackupSetListRequest) (_result *DescribeBackupSetListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeBackupSetListResponse{}
	_body, _err := client.DescribeBackupSetListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries binary logs.
//
// Description:
//
// - Binary log files are retained for 15 days by default.
//
// - The returned log list includes all log records whose end time is later than the query start time and whose start time is earlier than the query end time.
//
// - If DownloadLink is not NULL, you can download the backup file by using this URL. The URL is valid for two days after it is generated. Download the file before it expires.
//
// @param request - DescribeBinaryLogListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeBinaryLogListResponse
func (client *Client) DescribeBinaryLogListWithOptions(request *DescribeBinaryLogListRequest, runtime *dara.RuntimeOptions) (_result *DescribeBinaryLogListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceName) {
		query["InstanceName"] = request.InstanceName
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeBinaryLogList"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeBinaryLogListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries binary logs.
//
// Description:
//
// - Binary log files are retained for 15 days by default.
//
// - The returned log list includes all log records whose end time is later than the query start time and whose start time is earlier than the query end time.
//
// - If DownloadLink is not NULL, you can download the backup file by using this URL. The URL is valid for two days after it is generated. Download the file before it expires.
//
// @param request - DescribeBinaryLogListRequest
//
// @return DescribeBinaryLogListResponse
func (client *Client) DescribeBinaryLogList(request *DescribeBinaryLogListRequest) (_result *DescribeBinaryLogListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeBinaryLogListResponse{}
	_body, _err := client.DescribeBinaryLogListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of instance specifications.
//
// Description:
//
// - Binary log files are retained for 15 days by default.
//
// - The returned log list includes all logs log record end time is after the query start time and log record start time is before the query end time.
//
// - When DownloadLink is not NULL, you can download the backup file from this URL. The URL is valid for 2 days after it is generated. Download the file before the expiration time.
//
// @param request - DescribeCdcClassListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCdcClassListResponse
func (client *Client) DescribeCdcClassListWithOptions(request *DescribeCdcClassListRequest, runtime *dara.RuntimeOptions) (_result *DescribeCdcClassListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.InstanceName) {
		query["InstanceName"] = request.InstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCdcClassList"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCdcClassListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of instance specifications.
//
// Description:
//
// - Binary log files are retained for 15 days by default.
//
// - The returned log list includes all logs log record end time is after the query start time and log record start time is before the query end time.
//
// - When DownloadLink is not NULL, you can download the backup file from this URL. The URL is valid for 2 days after it is generated. Download the file before the expiration time.
//
// @param request - DescribeCdcClassListRequest
//
// @return DescribeCdcClassListResponse
func (client *Client) DescribeCdcClassList(request *DescribeCdcClassListRequest) (_result *DescribeCdcClassListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCdcClassListResponse{}
	_body, _err := client.DescribeCdcClassListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the CDC information.
//
// @param request - DescribeCdcInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCdcInfoResponse
func (client *Client) DescribeCdcInfoWithOptions(request *DescribeCdcInfoRequest, runtime *dara.RuntimeOptions) (_result *DescribeCdcInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCdcInfo"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCdcInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the CDC information.
//
// @param request - DescribeCdcInfoRequest
//
// @return DescribeCdcInfoResponse
func (client *Client) DescribeCdcInfo(request *DescribeCdcInfoRequest) (_result *DescribeCdcInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCdcInfoResponse{}
	_body, _err := client.DescribeCdcInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of CDC versions.
//
// Description:
//
// - Binary log files are retained for 15 days by default.
//
// - The returned log list includes all log records whose end time is later than the query start time and whose start time is earlier than the query end time.
//
// - If DownloadLink is not NULL, you can download the backup file by using this URL. The URL is valid for two days after it is generated. Download the file before it expires.
//
// @param request - DescribeCdcVersionListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCdcVersionListResponse
func (client *Client) DescribeCdcVersionListWithOptions(request *DescribeCdcVersionListRequest, runtime *dara.RuntimeOptions) (_result *DescribeCdcVersionListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.InstanceName) {
		query["InstanceName"] = request.InstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCdcVersionList"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCdcVersionListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of CDC versions.
//
// Description:
//
// - Binary log files are retained for 15 days by default.
//
// - The returned log list includes all log records whose end time is later than the query start time and whose start time is earlier than the query end time.
//
// - If DownloadLink is not NULL, you can download the backup file by using this URL. The URL is valid for two days after it is generated. Download the file before it expires.
//
// @param request - DescribeCdcVersionListRequest
//
// @return DescribeCdcVersionListResponse
func (client *Client) DescribeCdcVersionList(request *DescribeCdcVersionListRequest) (_result *DescribeCdcVersionListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCdcVersionListResponse{}
	_body, _err := client.DescribeCdcVersionListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Invokes the DescribeCharacterSet operation to query the character set types supported by the database on the target instance.
//
// @param request - DescribeCharacterSetRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCharacterSetResponse
func (client *Client) DescribeCharacterSetWithOptions(request *DescribeCharacterSetRequest, runtime *dara.RuntimeOptions) (_result *DescribeCharacterSetResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCharacterSet"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCharacterSetResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Invokes the DescribeCharacterSet operation to query the character set types supported by the database on the target instance.
//
// @param request - DescribeCharacterSetRequest
//
// @return DescribeCharacterSetResponse
func (client *Client) DescribeCharacterSet(request *DescribeCharacterSetRequest) (_result *DescribeCharacterSetResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCharacterSetResponse{}
	_body, _err := client.DescribeCharacterSetWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the basic information of cold storage.
//
// @param request - DescribeColdDataBasicInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeColdDataBasicInfoResponse
func (client *Client) DescribeColdDataBasicInfoWithOptions(request *DescribeColdDataBasicInfoRequest, runtime *dara.RuntimeOptions) (_result *DescribeColdDataBasicInfoResponse, _err error) {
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
		Action:      dara.String("DescribeColdDataBasicInfo"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeColdDataBasicInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the basic information of cold storage.
//
// @param request - DescribeColdDataBasicInfoRequest
//
// @return DescribeColdDataBasicInfoResponse
func (client *Client) DescribeColdDataBasicInfo(request *DescribeColdDataBasicInfoRequest) (_result *DescribeColdDataBasicInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeColdDataBasicInfoResponse{}
	_body, _err := client.DescribeColdDataBasicInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the column store specifications of an instance.
//
// @param request - DescribeColumnarClassListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeColumnarClassListResponse
func (client *Client) DescribeColumnarClassListWithOptions(request *DescribeColumnarClassListRequest, runtime *dara.RuntimeOptions) (_result *DescribeColumnarClassListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.InstanceName) {
		query["InstanceName"] = request.InstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeColumnarClassList"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeColumnarClassListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the column store specifications of an instance.
//
// @param request - DescribeColumnarClassListRequest
//
// @return DescribeColumnarClassListResponse
func (client *Client) DescribeColumnarClassList(request *DescribeColumnarClassListRequest) (_result *DescribeColumnarClassListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeColumnarClassListResponse{}
	_body, _err := client.DescribeColumnarClassListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries column store information.
//
// @param request - DescribeColumnarInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeColumnarInfoResponse
func (client *Client) DescribeColumnarInfoWithOptions(request *DescribeColumnarInfoRequest, runtime *dara.RuntimeOptions) (_result *DescribeColumnarInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeColumnarInfo"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeColumnarInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries column store information.
//
// @param request - DescribeColumnarInfoRequest
//
// @return DescribeColumnarInfoResponse
func (client *Client) DescribeColumnarInfo(request *DescribeColumnarInfoRequest) (_result *DescribeColumnarInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeColumnarInfoResponse{}
	_body, _err := client.DescribeColumnarInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the column store version information.
//
// Description:
//
// - Binary log files are retained for 15 days by default.
//
// - The returned log list includes all log records whose end time is later than the query start time and whose start time is earlier than the query end time.
//
// - If DownloadLink is not NULL, you can download the backup file by using this URL. The URL is valid for 2 days after it is generated. Download the file before it expires.
//
// @param request - DescribeColumnarVersionListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeColumnarVersionListResponse
func (client *Client) DescribeColumnarVersionListWithOptions(request *DescribeColumnarVersionListRequest, runtime *dara.RuntimeOptions) (_result *DescribeColumnarVersionListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeColumnarVersionList"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeColumnarVersionListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the column store version information.
//
// Description:
//
// - Binary log files are retained for 15 days by default.
//
// - The returned log list includes all log records whose end time is later than the query start time and whose start time is earlier than the query end time.
//
// - If DownloadLink is not NULL, you can download the backup file by using this URL. The URL is valid for 2 days after it is generated. Download the file before it expires.
//
// @param request - DescribeColumnarVersionListRequest
//
// @return DescribeColumnarVersionListResponse
func (client *Client) DescribeColumnarVersionList(request *DescribeColumnarVersionListRequest) (_result *DescribeColumnarVersionListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeColumnarVersionListResponse{}
	_body, _err := client.DescribeColumnarVersionListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the property information of a specified component, including the property name and type.
//
// @param request - DescribeComponentPropetiesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeComponentPropetiesResponse
func (client *Client) DescribeComponentPropetiesWithOptions(request *DescribeComponentPropetiesRequest, runtime *dara.RuntimeOptions) (_result *DescribeComponentPropetiesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CommodityCode) {
		query["CommodityCode"] = request.CommodityCode
	}

	if !dara.IsNil(request.ComponentName) {
		query["ComponentName"] = request.ComponentName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.StorageType) {
		query["StorageType"] = request.StorageType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeComponentPropeties"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeComponentPropetiesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the property information of a specified component, including the property name and type.
//
// @param request - DescribeComponentPropetiesRequest
//
// @return DescribeComponentPropetiesResponse
func (client *Client) DescribeComponentPropeties(request *DescribeComponentPropetiesRequest) (_result *DescribeComponentPropetiesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeComponentPropetiesResponse{}
	_body, _err := client.DescribeComponentPropetiesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the management credentials of the context service.
//
// Description:
//
// > 	- The SQL audit and analysis feature of PolarDB-X 2.0 is free of charge. However, Simple Log Service charges fees for storage space, read traffic, number of requests, data transformation, and data shipping. For more information about the SQL audit feature, see [Enable SQL audit and analysis](https://help.aliyun.com/document_detail/184619.html).
//
// @param request - DescribeContext0ConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeContext0ConfigResponse
func (client *Client) DescribeContext0ConfigWithOptions(request *DescribeContext0ConfigRequest, runtime *dara.RuntimeOptions) (_result *DescribeContext0ConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeContext0Config"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeContext0ConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the management credentials of the context service.
//
// Description:
//
// > 	- The SQL audit and analysis feature of PolarDB-X 2.0 is free of charge. However, Simple Log Service charges fees for storage space, read traffic, number of requests, data transformation, and data shipping. For more information about the SQL audit feature, see [Enable SQL audit and analysis](https://help.aliyun.com/document_detail/184619.html).
//
// @param request - DescribeContext0ConfigRequest
//
// @return DescribeContext0ConfigResponse
func (client *Client) DescribeContext0Config(request *DescribeContext0ConfigRequest) (_result *DescribeContext0ConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeContext0ConfigResponse{}
	_body, _err := client.DescribeContext0ConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of context service instances.
//
// Description:
//
// > 	- The SQL audit and analysis feature of PolarDB-X 2.0 is free of charge. However, Simple Log Service charges fees for storage space, read traffic, number of requests, data transformation, and data delivery. For more information about the SQL audit feature, see [Enable SQL audit and analysis](https://help.aliyun.com/document_detail/184619.html).
//
// @param request - DescribeContext0InfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeContext0InfoResponse
func (client *Client) DescribeContext0InfoWithOptions(request *DescribeContext0InfoRequest, runtime *dara.RuntimeOptions) (_result *DescribeContext0InfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeContext0Info"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeContext0InfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of context service instances.
//
// Description:
//
// > 	- The SQL audit and analysis feature of PolarDB-X 2.0 is free of charge. However, Simple Log Service charges fees for storage space, read traffic, number of requests, data transformation, and data delivery. For more information about the SQL audit feature, see [Enable SQL audit and analysis](https://help.aliyun.com/document_detail/184619.html).
//
// @param request - DescribeContext0InfoRequest
//
// @return DescribeContext0InfoResponse
func (client *Client) DescribeContext0Info(request *DescribeContext0InfoRequest) (_result *DescribeContext0InfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeContext0InfoResponse{}
	_body, _err := client.DescribeContext0InfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the context service whitelist.
//
// Description:
//
// > 	- The SQL audit and analysis feature of PolarDB-X 2.0 is free of charge. However, Simple Log Service charges fees for storage space, read traffic, number of requests, data processing, and data shipping. For more information about the SQL audit feature, see [Enable SQL audit and analysis](https://help.aliyun.com/document_detail/184619.html).
//
// @param request - DescribeContext0SecurityIpsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeContext0SecurityIpsResponse
func (client *Client) DescribeContext0SecurityIpsWithOptions(request *DescribeContext0SecurityIpsRequest, runtime *dara.RuntimeOptions) (_result *DescribeContext0SecurityIpsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeContext0SecurityIps"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeContext0SecurityIpsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the context service whitelist.
//
// Description:
//
// > 	- The SQL audit and analysis feature of PolarDB-X 2.0 is free of charge. However, Simple Log Service charges fees for storage space, read traffic, number of requests, data processing, and data shipping. For more information about the SQL audit feature, see [Enable SQL audit and analysis](https://help.aliyun.com/document_detail/184619.html).
//
// @param request - DescribeContext0SecurityIpsRequest
//
// @return DescribeContext0SecurityIpsResponse
func (client *Client) DescribeContext0SecurityIps(request *DescribeContext0SecurityIpsRequest) (_result *DescribeContext0SecurityIpsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeContext0SecurityIpsResponse{}
	_body, _err := client.DescribeContext0SecurityIpsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the management credentials of ContextDB-X.
//
// Description:
//
// > 	- The SQL audit and analysis feature of PolarDB-X 2.0 is free of charge. However, Simple Log Service charges fees for storage space, read traffic, number of requests, data transformation, and data shipping. For more information about the SQL audit feature, see [Enable SQL audit and analysis](https://help.aliyun.com/document_detail/184619.html).
//
// @param request - DescribeContextDBConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeContextDBConfigResponse
func (client *Client) DescribeContextDBConfigWithOptions(request *DescribeContextDBConfigRequest, runtime *dara.RuntimeOptions) (_result *DescribeContextDBConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeContextDBConfig"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeContextDBConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the management credentials of ContextDB-X.
//
// Description:
//
// > 	- The SQL audit and analysis feature of PolarDB-X 2.0 is free of charge. However, Simple Log Service charges fees for storage space, read traffic, number of requests, data transformation, and data shipping. For more information about the SQL audit feature, see [Enable SQL audit and analysis](https://help.aliyun.com/document_detail/184619.html).
//
// @param request - DescribeContextDBConfigRequest
//
// @return DescribeContextDBConfigResponse
func (client *Client) DescribeContextDBConfig(request *DescribeContextDBConfigRequest) (_result *DescribeContextDBConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeContextDBConfigResponse{}
	_body, _err := client.DescribeContextDBConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the information of ContextDB-X instances.
//
// Description:
//
// > 	- The SQL audit and analysis feature of PolarDB-X 2.0 is free of charge. However, Simple Log Service charges fees for storage space, read traffic, number of requests, data transformation, and data shipping. For more information about the SQL audit feature, see [Enable SQL audit and analysis](https://help.aliyun.com/document_detail/184619.html).
//
// @param request - DescribeContextDBInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeContextDBInfoResponse
func (client *Client) DescribeContextDBInfoWithOptions(request *DescribeContextDBInfoRequest, runtime *dara.RuntimeOptions) (_result *DescribeContextDBInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeContextDBInfo"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeContextDBInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the information of ContextDB-X instances.
//
// Description:
//
// > 	- The SQL audit and analysis feature of PolarDB-X 2.0 is free of charge. However, Simple Log Service charges fees for storage space, read traffic, number of requests, data transformation, and data shipping. For more information about the SQL audit feature, see [Enable SQL audit and analysis](https://help.aliyun.com/document_detail/184619.html).
//
// @param request - DescribeContextDBInfoRequest
//
// @return DescribeContextDBInfoResponse
func (client *Client) DescribeContextDBInfo(request *DescribeContextDBInfoRequest) (_result *DescribeContextDBInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeContextDBInfoResponse{}
	_body, _err := client.DescribeContextDBInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the ContextDB-X whitelist.
//
// Description:
//
// > 	- The SQL audit and analysis feature of PolarDB-X 2.0 is free of charge. However, Simple Log Service charges fees for storage space, read traffic, number of requests, data transformation, and data delivery. For more information about the SQL audit feature, see [Enable SQL audit and analysis](https://help.aliyun.com/document_detail/184619.html).
//
// @param request - DescribeContextDBSecurityIpsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeContextDBSecurityIpsResponse
func (client *Client) DescribeContextDBSecurityIpsWithOptions(request *DescribeContextDBSecurityIpsRequest, runtime *dara.RuntimeOptions) (_result *DescribeContextDBSecurityIpsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeContextDBSecurityIps"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeContextDBSecurityIpsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the ContextDB-X whitelist.
//
// Description:
//
// > 	- The SQL audit and analysis feature of PolarDB-X 2.0 is free of charge. However, Simple Log Service charges fees for storage space, read traffic, number of requests, data transformation, and data delivery. For more information about the SQL audit feature, see [Enable SQL audit and analysis](https://help.aliyun.com/document_detail/184619.html).
//
// @param request - DescribeContextDBSecurityIpsRequest
//
// @return DescribeContextDBSecurityIpsResponse
func (client *Client) DescribeContextDBSecurityIps(request *DescribeContextDBSecurityIpsRequest) (_result *DescribeContextDBSecurityIpsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeContextDBSecurityIpsResponse{}
	_body, _err := client.DescribeContextDBSecurityIpsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of custom endpoints.
//
// Description:
//
// Retrieves the list of custom endpoints configured by users to facilitate the management and viewing of private connections or VPC endpoint service settings.
//
// @param request - DescribeCustomEndpointListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCustomEndpointListResponse
func (client *Client) DescribeCustomEndpointListWithOptions(request *DescribeCustomEndpointListRequest, runtime *dara.RuntimeOptions) (_result *DescribeCustomEndpointListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CheckDeleteCN) {
		query["CheckDeleteCN"] = request.CheckDeleteCN
	}

	if !dara.IsNil(request.CustomEndpointIds) {
		query["CustomEndpointIds"] = request.CustomEndpointIds
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCustomEndpointList"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCustomEndpointListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of custom endpoints.
//
// Description:
//
// Retrieves the list of custom endpoints configured by users to facilitate the management and viewing of private connections or VPC endpoint service settings.
//
// @param request - DescribeCustomEndpointListRequest
//
// @return DescribeCustomEndpointListResponse
func (client *Client) DescribeCustomEndpointList(request *DescribeCustomEndpointListRequest) (_result *DescribeCustomEndpointListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCustomEndpointListResponse{}
	_body, _err := client.DescribeCustomEndpointListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the attributes of an instance.
//
// Description:
//
// This operation retrieves the list of custom endpoints configured by the user to facilitate the management and viewing of PrivateLink or VPC endpoint service settings.
//
// @param request - DescribeDBInstanceAttributeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDBInstanceAttributeResponse
func (client *Client) DescribeDBInstanceAttributeWithOptions(request *DescribeDBInstanceAttributeRequest, runtime *dara.RuntimeOptions) (_result *DescribeDBInstanceAttributeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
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
		Action:      dara.String("DescribeDBInstanceAttribute"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDBInstanceAttributeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the attributes of an instance.
//
// Description:
//
// This operation retrieves the list of custom endpoints configured by the user to facilitate the management and viewing of PrivateLink or VPC endpoint service settings.
//
// @param request - DescribeDBInstanceAttributeRequest
//
// @return DescribeDBInstanceAttributeResponse
func (client *Client) DescribeDBInstanceAttribute(request *DescribeDBInstanceAttributeRequest) (_result *DescribeDBInstanceAttributeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDBInstanceAttributeResponse{}
	_body, _err := client.DescribeDBInstanceAttributeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the configuration parameters of an instance.
//
// @param request - DescribeDBInstanceConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDBInstanceConfigResponse
func (client *Client) DescribeDBInstanceConfigWithOptions(request *DescribeDBInstanceConfigRequest, runtime *dara.RuntimeOptions) (_result *DescribeDBInstanceConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConfigName) {
		query["ConfigName"] = request.ConfigName
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDBInstanceConfig"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDBInstanceConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the configuration parameters of an instance.
//
// @param request - DescribeDBInstanceConfigRequest
//
// @return DescribeDBInstanceConfigResponse
func (client *Client) DescribeDBInstanceConfig(request *DescribeDBInstanceConfigRequest) (_result *DescribeDBInstanceConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDBInstanceConfigResponse{}
	_body, _err := client.DescribeDBInstanceConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries custom endpoints.
//
// Description:
//
// Retrieves a list of custom endpoints configured by the user to facilitate the management and viewing of private connections or VPC endpoint services.
//
// @param request - DescribeDBInstanceEndpointRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDBInstanceEndpointResponse
func (client *Client) DescribeDBInstanceEndpointWithOptions(request *DescribeDBInstanceEndpointRequest, runtime *dara.RuntimeOptions) (_result *DescribeDBInstanceEndpointResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDBInstanceEndpoint"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDBInstanceEndpointResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries custom endpoints.
//
// Description:
//
// Retrieves a list of custom endpoints configured by the user to facilitate the management and viewing of private connections or VPC endpoint services.
//
// @param request - DescribeDBInstanceEndpointRequest
//
// @return DescribeDBInstanceEndpointResponse
func (client *Client) DescribeDBInstanceEndpoint(request *DescribeDBInstanceEndpointRequest) (_result *DescribeDBInstanceEndpointResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDBInstanceEndpointResponse{}
	_body, _err := client.DescribeDBInstanceEndpointWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the high availability (HA) information of an instance.
//
// @param request - DescribeDBInstanceHARequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDBInstanceHAResponse
func (client *Client) DescribeDBInstanceHAWithOptions(request *DescribeDBInstanceHARequest, runtime *dara.RuntimeOptions) (_result *DescribeDBInstanceHAResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDBInstanceHA"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDBInstanceHAResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the high availability (HA) information of an instance.
//
// @param request - DescribeDBInstanceHARequest
//
// @return DescribeDBInstanceHAResponse
func (client *Client) DescribeDBInstanceHA(request *DescribeDBInstanceHARequest) (_result *DescribeDBInstanceHAResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDBInstanceHAResponse{}
	_body, _err := client.DescribeDBInstanceHAWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves SSL information.
//
// @param request - DescribeDBInstanceSSLRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDBInstanceSSLResponse
func (client *Client) DescribeDBInstanceSSLWithOptions(request *DescribeDBInstanceSSLRequest, runtime *dara.RuntimeOptions) (_result *DescribeDBInstanceSSLResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDBInstanceSSL"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDBInstanceSSLResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves SSL information.
//
// @param request - DescribeDBInstanceSSLRequest
//
// @return DescribeDBInstanceSSLResponse
func (client *Client) DescribeDBInstanceSSL(request *DescribeDBInstanceSSLRequest) (_result *DescribeDBInstanceSSLResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDBInstanceSSLResponse{}
	_body, _err := client.DescribeDBInstanceSSLWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the TDE details of an instance.
//
// @param request - DescribeDBInstanceTDERequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDBInstanceTDEResponse
func (client *Client) DescribeDBInstanceTDEWithOptions(request *DescribeDBInstanceTDERequest, runtime *dara.RuntimeOptions) (_result *DescribeDBInstanceTDEResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDBInstanceTDE"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDBInstanceTDEResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the TDE details of an instance.
//
// @param request - DescribeDBInstanceTDERequest
//
// @return DescribeDBInstanceTDEResponse
func (client *Client) DescribeDBInstanceTDE(request *DescribeDBInstanceTDERequest) (_result *DescribeDBInstanceTDEResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDBInstanceTDEResponse{}
	_body, _err := client.DescribeDBInstanceTDEWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the topology information of an instance.
//
// @param request - DescribeDBInstanceTopologyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDBInstanceTopologyResponse
func (client *Client) DescribeDBInstanceTopologyWithOptions(request *DescribeDBInstanceTopologyRequest, runtime *dara.RuntimeOptions) (_result *DescribeDBInstanceTopologyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.MinuteSimple) {
		query["MinuteSimple"] = request.MinuteSimple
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
		Action:      dara.String("DescribeDBInstanceTopology"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDBInstanceTopologyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the topology information of an instance.
//
// @param request - DescribeDBInstanceTopologyRequest
//
// @return DescribeDBInstanceTopologyResponse
func (client *Client) DescribeDBInstanceTopology(request *DescribeDBInstanceTopologyRequest) (_result *DescribeDBInstanceTopologyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDBInstanceTopologyResponse{}
	_body, _err := client.DescribeDBInstanceTopologyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the basic information of an instance based on its endpoint.
//
// @param request - DescribeDBInstanceViaEndpointRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDBInstanceViaEndpointResponse
func (client *Client) DescribeDBInstanceViaEndpointWithOptions(request *DescribeDBInstanceViaEndpointRequest, runtime *dara.RuntimeOptions) (_result *DescribeDBInstanceViaEndpointResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Endpoint) {
		query["Endpoint"] = request.Endpoint
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDBInstanceViaEndpoint"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDBInstanceViaEndpointResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the basic information of an instance based on its endpoint.
//
// @param request - DescribeDBInstanceViaEndpointRequest
//
// @return DescribeDBInstanceViaEndpointResponse
func (client *Client) DescribeDBInstanceViaEndpoint(request *DescribeDBInstanceViaEndpointRequest) (_result *DescribeDBInstanceViaEndpointResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDBInstanceViaEndpointResponse{}
	_body, _err := client.DescribeDBInstanceViaEndpointWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of instances.
//
// @param request - DescribeDBInstancesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDBInstancesResponse
func (client *Client) DescribeDBInstancesWithOptions(request *DescribeDBInstancesRequest, runtime *dara.RuntimeOptions) (_result *DescribeDBInstancesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DbVersion) {
		query["DbVersion"] = request.DbVersion
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MustHasCdc) {
		query["MustHasCdc"] = request.MustHasCdc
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

	if !dara.IsNil(request.Series) {
		query["Series"] = request.Series
	}

	if !dara.IsNil(request.Tags) {
		query["Tags"] = request.Tags
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDBInstances"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDBInstancesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of instances.
//
// @param request - DescribeDBInstancesRequest
//
// @return DescribeDBInstancesResponse
func (client *Client) DescribeDBInstances(request *DescribeDBInstancesRequest) (_result *DescribeDBInstancesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDBInstancesResponse{}
	_body, _err := client.DescribeDBInstancesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the performance data of an instance.
//
// Description:
//
// Note:
//
// - The **endpoint*	- for this operation is different from other operations. Use **polardbx.aliyuncs.com*	- for the Chinese mainland and Singapore regions, and use **polardbx.{region id}.aliyunc.com*	- for other regions.
//
// - If a "service unavailable" error occurs when debugging this API operation, check whether the **endpoint*	- is correct. You can switch the **service address*	- to **Dubai*	- or **India*	- to change the **endpoint*	- to **polardbx.aliyuncs.com**.
//
// @param request - DescribeDBNodePerformanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDBNodePerformanceResponse
func (client *Client) DescribeDBNodePerformanceWithOptions(request *DescribeDBNodePerformanceRequest, runtime *dara.RuntimeOptions) (_result *DescribeDBNodePerformanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CharacterType) {
		query["CharacterType"] = request.CharacterType
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.DBNodeIds) {
		query["DBNodeIds"] = request.DBNodeIds
	}

	if !dara.IsNil(request.DBNodeRole) {
		query["DBNodeRole"] = request.DBNodeRole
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

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDBNodePerformance"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDBNodePerformanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the performance data of an instance.
//
// Description:
//
// Note:
//
// - The **endpoint*	- for this operation is different from other operations. Use **polardbx.aliyuncs.com*	- for the Chinese mainland and Singapore regions, and use **polardbx.{region id}.aliyunc.com*	- for other regions.
//
// - If a "service unavailable" error occurs when debugging this API operation, check whether the **endpoint*	- is correct. You can switch the **service address*	- to **Dubai*	- or **India*	- to change the **endpoint*	- to **polardbx.aliyuncs.com**.
//
// @param request - DescribeDBNodePerformanceRequest
//
// @return DescribeDBNodePerformanceResponse
func (client *Client) DescribeDBNodePerformance(request *DescribeDBNodePerformanceRequest) (_result *DescribeDBNodePerformanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDBNodePerformanceResponse{}
	_body, _err := client.DescribeDBNodePerformanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the execution details of a data import task.
//
// @param request - DescribeDataImportTaskInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDataImportTaskInfoResponse
func (client *Client) DescribeDataImportTaskInfoWithOptions(request *DescribeDataImportTaskInfoRequest, runtime *dara.RuntimeOptions) (_result *DescribeDataImportTaskInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FailPageNumber) {
		query["FailPageNumber"] = request.FailPageNumber
	}

	if !dara.IsNil(request.FailPageSize) {
		query["FailPageSize"] = request.FailPageSize
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SlinkTaskId) {
		query["SlinkTaskId"] = request.SlinkTaskId
	}

	if !dara.IsNil(request.SuccessPageNumber) {
		query["SuccessPageNumber"] = request.SuccessPageNumber
	}

	if !dara.IsNil(request.SuccessPageSize) {
		query["SuccessPageSize"] = request.SuccessPageSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDataImportTaskInfo"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDataImportTaskInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the execution details of a data import task.
//
// @param request - DescribeDataImportTaskInfoRequest
//
// @return DescribeDataImportTaskInfoResponse
func (client *Client) DescribeDataImportTaskInfo(request *DescribeDataImportTaskInfoRequest) (_result *DescribeDataImportTaskInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDataImportTaskInfoResponse{}
	_body, _err := client.DescribeDataImportTaskInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of databases by calling the DescribeDbList operation.
//
// @param request - DescribeDbListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDbListResponse
func (client *Client) DescribeDbListWithOptions(request *DescribeDbListRequest, runtime *dara.RuntimeOptions) (_result *DescribeDbListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.DBName) {
		query["DBName"] = request.DBName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDbList"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDbListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of databases by calling the DescribeDbList operation.
//
// @param request - DescribeDbListRequest
//
// @return DescribeDbListResponse
func (client *Client) DescribeDbList(request *DescribeDbListRequest) (_result *DescribeDbListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDbListResponse{}
	_body, _err := client.DescribeDbListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of database tables by calling the DescribeDistributeTableList operation.
//
// @param request - DescribeDistributeTableListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDistributeTableListResponse
func (client *Client) DescribeDistributeTableListWithOptions(request *DescribeDistributeTableListRequest, runtime *dara.RuntimeOptions) (_result *DescribeDistributeTableListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.DbName) {
		query["DbName"] = request.DbName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDistributeTableList"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDistributeTableListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of database tables by calling the DescribeDistributeTableList operation.
//
// @param request - DescribeDistributeTableListRequest
//
// @return DescribeDistributeTableListResponse
func (client *Client) DescribeDistributeTableList(request *DescribeDistributeTableListRequest) (_result *DescribeDistributeTableListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDistributeTableListResponse{}
	_body, _err := client.DescribeDistributeTableListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the currently enabled cross-zone configurations.
//
// @param request - DescribeEnabledCrossRegionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeEnabledCrossRegionsResponse
func (client *Client) DescribeEnabledCrossRegionsWithOptions(request *DescribeEnabledCrossRegionsRequest, runtime *dara.RuntimeOptions) (_result *DescribeEnabledCrossRegionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeEnabledCrossRegions"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeEnabledCrossRegionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the currently enabled cross-zone configurations.
//
// @param request - DescribeEnabledCrossRegionsRequest
//
// @return DescribeEnabledCrossRegionsResponse
func (client *Client) DescribeEnabledCrossRegions(request *DescribeEnabledCrossRegionsRequest) (_result *DescribeEnabledCrossRegionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeEnabledCrossRegionsResponse{}
	_body, _err := client.DescribeEnabledCrossRegionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of PolarDB-X assessment import tasks.
//
// @param request - DescribeEvaluateAndImportTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeEvaluateAndImportTaskResponse
func (client *Client) DescribeEvaluateAndImportTaskWithOptions(request *DescribeEvaluateAndImportTaskRequest, runtime *dara.RuntimeOptions) (_result *DescribeEvaluateAndImportTaskResponse, _err error) {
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

	if !dara.IsNil(request.SlinkTaskId) {
		query["SlinkTaskId"] = request.SlinkTaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeEvaluateAndImportTask"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeEvaluateAndImportTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of PolarDB-X assessment import tasks.
//
// @param request - DescribeEvaluateAndImportTaskRequest
//
// @return DescribeEvaluateAndImportTaskResponse
func (client *Client) DescribeEvaluateAndImportTask(request *DescribeEvaluateAndImportTaskRequest) (_result *DescribeEvaluateAndImportTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeEvaluateAndImportTaskResponse{}
	_body, _err := client.DescribeEvaluateAndImportTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of PolarDB-X assessment import tasks.
//
// Description:
//
// The CreateDataImportTask operation creates a data import task. It supports importing SQL or CSV files stored in OSS, on ECS instances, or directly passed in the request into a target database instance. By specifying the instance ID, database name, engine type, data source (such as the OSS path), and import type, the system asynchronously or synchronously writes data. This operation is suitable for scenarios such as data migration, initialization, and data backfilling. It returns a task ID for subsequent status query and management.
//
// @param request - DescribeEvaluateAndImportTasksRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeEvaluateAndImportTasksResponse
func (client *Client) DescribeEvaluateAndImportTasksWithOptions(request *DescribeEvaluateAndImportTasksRequest, runtime *dara.RuntimeOptions) (_result *DescribeEvaluateAndImportTasksResponse, _err error) {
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

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeEvaluateAndImportTasks"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeEvaluateAndImportTasksResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of PolarDB-X assessment import tasks.
//
// Description:
//
// The CreateDataImportTask operation creates a data import task. It supports importing SQL or CSV files stored in OSS, on ECS instances, or directly passed in the request into a target database instance. By specifying the instance ID, database name, engine type, data source (such as the OSS path), and import type, the system asynchronously or synchronously writes data. This operation is suitable for scenarios such as data migration, initialization, and data backfilling. It returns a task ID for subsequent status query and management.
//
// @param request - DescribeEvaluateAndImportTasksRequest
//
// @return DescribeEvaluateAndImportTasksResponse
func (client *Client) DescribeEvaluateAndImportTasks(request *DescribeEvaluateAndImportTasksRequest) (_result *DescribeEvaluateAndImportTasksResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeEvaluateAndImportTasksResponse{}
	_body, _err := client.DescribeEvaluateAndImportTasksWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves historical events.
//
// @param request - DescribeEventsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeEventsResponse
func (client *Client) DescribeEventsWithOptions(request *DescribeEventsRequest, runtime *dara.RuntimeOptions) (_result *DescribeEventsResponse, _err error) {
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
		Action:      dara.String("DescribeEvents"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeEventsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves historical events.
//
// @param request - DescribeEventsRequest
//
// @return DescribeEventsResponse
func (client *Client) DescribeEvents(request *DescribeEventsRequest) (_result *DescribeEventsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeEventsResponse{}
	_body, _err := client.DescribeEventsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of global database network (GDN) instances.
//
// @param request - DescribeGdnInstancesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeGdnInstancesResponse
func (client *Client) DescribeGdnInstancesWithOptions(request *DescribeGdnInstancesRequest, runtime *dara.RuntimeOptions) (_result *DescribeGdnInstancesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FilterType) {
		query["FilterType"] = request.FilterType
	}

	if !dara.IsNil(request.FilterValue) {
		query["FilterValue"] = request.FilterValue
	}

	if !dara.IsNil(request.GDNId) {
		query["GDNId"] = request.GDNId
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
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
		Action:      dara.String("DescribeGdnInstances"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeGdnInstancesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of global database network (GDN) instances.
//
// @param request - DescribeGdnInstancesRequest
//
// @return DescribeGdnInstancesResponse
func (client *Client) DescribeGdnInstances(request *DescribeGdnInstancesRequest) (_result *DescribeGdnInstancesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeGdnInstancesResponse{}
	_body, _err := client.DescribeGdnInstancesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the memory engine information.
//
// Description:
//
// > 	- The SQL audit and analysis feature of PolarDB-X 2.0 is free of charge. However, Simple Log Service charges fees for storage space, read traffic, number of requests, data processing, and data shipping. For more information about the SQL audit feature, see [Enable SQL audit and analysis](https://help.aliyun.com/document_detail/184619.html).
//
// @param request - DescribeMem0InfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeMem0InfoResponse
func (client *Client) DescribeMem0InfoWithOptions(request *DescribeMem0InfoRequest, runtime *dara.RuntimeOptions) (_result *DescribeMem0InfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeMem0Info"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeMem0InfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the memory engine information.
//
// Description:
//
// > 	- The SQL audit and analysis feature of PolarDB-X 2.0 is free of charge. However, Simple Log Service charges fees for storage space, read traffic, number of requests, data processing, and data shipping. For more information about the SQL audit feature, see [Enable SQL audit and analysis](https://help.aliyun.com/document_detail/184619.html).
//
// @param request - DescribeMem0InfoRequest
//
// @return DescribeMem0InfoResponse
func (client *Client) DescribeMem0Info(request *DescribeMem0InfoRequest) (_result *DescribeMem0InfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeMem0InfoResponse{}
	_body, _err := client.DescribeMem0InfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the whitelist of a memory engine.
//
// Description:
//
// > 	- The SQL audit and analysis feature of PolarDB-X 2.0 is free of charge. However, Log Service charges fees for storage space, read traffic, number of requests, data processing, and data shipping. For more information about the SQL audit feature, see [Enable SQL Audit and Analysis](https://help.aliyun.com/document_detail/184619.html).
//
// @param request - DescribeMem0SecurityIpsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeMem0SecurityIpsResponse
func (client *Client) DescribeMem0SecurityIpsWithOptions(request *DescribeMem0SecurityIpsRequest, runtime *dara.RuntimeOptions) (_result *DescribeMem0SecurityIpsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeMem0SecurityIps"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeMem0SecurityIpsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the whitelist of a memory engine.
//
// Description:
//
// > 	- The SQL audit and analysis feature of PolarDB-X 2.0 is free of charge. However, Log Service charges fees for storage space, read traffic, number of requests, data processing, and data shipping. For more information about the SQL audit feature, see [Enable SQL Audit and Analysis](https://help.aliyun.com/document_detail/184619.html).
//
// @param request - DescribeMem0SecurityIpsRequest
//
// @return DescribeMem0SecurityIpsResponse
func (client *Client) DescribeMem0SecurityIps(request *DescribeMem0SecurityIpsRequest) (_result *DescribeMem0SecurityIpsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeMem0SecurityIpsResponse{}
	_body, _err := client.DescribeMem0SecurityIpsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Exposes instance topology information and download links for commercial backup sets to support offline restoration of cloud instances.
//
// @param request - DescribeOpenBackupSetRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeOpenBackupSetResponse
func (client *Client) DescribeOpenBackupSetWithOptions(request *DescribeOpenBackupSetRequest, runtime *dara.RuntimeOptions) (_result *DescribeOpenBackupSetResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RestoreTime) {
		query["RestoreTime"] = request.RestoreTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeOpenBackupSet"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeOpenBackupSetResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Exposes instance topology information and download links for commercial backup sets to support offline restoration of cloud instances.
//
// @param request - DescribeOpenBackupSetRequest
//
// @return DescribeOpenBackupSetResponse
func (client *Client) DescribeOpenBackupSet(request *DescribeOpenBackupSetRequest) (_result *DescribeOpenBackupSetResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeOpenBackupSetResponse{}
	_body, _err := client.DescribeOpenBackupSetWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the account information of PolarDBX Search.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - DescribeOpenSearchAccountInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeOpenSearchAccountInfoResponse
func (client *Client) DescribeOpenSearchAccountInfoWithOptions(request *DescribeOpenSearchAccountInfoRequest, runtime *dara.RuntimeOptions) (_result *DescribeOpenSearchAccountInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeOpenSearchAccountInfo"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeOpenSearchAccountInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the account information of PolarDBX Search.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - DescribeOpenSearchAccountInfoRequest
//
// @return DescribeOpenSearchAccountInfoResponse
func (client *Client) DescribeOpenSearchAccountInfo(request *DescribeOpenSearchAccountInfoRequest) (_result *DescribeOpenSearchAccountInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeOpenSearchAccountInfoResponse{}
	_body, _err := client.DescribeOpenSearchAccountInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the connection information of PolarDB-X Search, including internal, public, and dashboard endpoints and protocols.
//
// Description:
//
// During the data synchronization phase, initiates a diagnostic task for the replication task to check for anomalies such as latency, interruptions, and data inconsistency.
//
// @param request - DescribeOpenSearchConnectionInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeOpenSearchConnectionInfoResponse
func (client *Client) DescribeOpenSearchConnectionInfoWithOptions(request *DescribeOpenSearchConnectionInfoRequest, runtime *dara.RuntimeOptions) (_result *DescribeOpenSearchConnectionInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeOpenSearchConnectionInfo"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeOpenSearchConnectionInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the connection information of PolarDB-X Search, including internal, public, and dashboard endpoints and protocols.
//
// Description:
//
// During the data synchronization phase, initiates a diagnostic task for the replication task to check for anomalies such as latency, interruptions, and data inconsistency.
//
// @param request - DescribeOpenSearchConnectionInfoRequest
//
// @return DescribeOpenSearchConnectionInfoResponse
func (client *Client) DescribeOpenSearchConnectionInfo(request *DescribeOpenSearchConnectionInfoRequest) (_result *DescribeOpenSearchConnectionInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeOpenSearchConnectionInfoResponse{}
	_body, _err := client.DescribeOpenSearchConnectionInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of PolarDB-X Search instances.
//
// Description:
//
// > 	- The SQL audit and analysis feature of PolarDB-X 2.0 is free of charge. However, Simple Log Service charges fees for storage space, read traffic, number of requests, data transformation, and data shipping. For more information about the SQL audit feature, see [Enable SQL audit and analysis](https://help.aliyun.com/document_detail/184619.html).
//
// @param request - DescribeOpenSearchInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeOpenSearchInfoResponse
func (client *Client) DescribeOpenSearchInfoWithOptions(request *DescribeOpenSearchInfoRequest, runtime *dara.RuntimeOptions) (_result *DescribeOpenSearchInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeOpenSearchInfo"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeOpenSearchInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of PolarDB-X Search instances.
//
// Description:
//
// > 	- The SQL audit and analysis feature of PolarDB-X 2.0 is free of charge. However, Simple Log Service charges fees for storage space, read traffic, number of requests, data transformation, and data shipping. For more information about the SQL audit feature, see [Enable SQL audit and analysis](https://help.aliyun.com/document_detail/184619.html).
//
// @param request - DescribeOpenSearchInfoRequest
//
// @return DescribeOpenSearchInfoResponse
func (client *Client) DescribeOpenSearchInfo(request *DescribeOpenSearchInfoRequest) (_result *DescribeOpenSearchInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeOpenSearchInfoResponse{}
	_body, _err := client.DescribeOpenSearchInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries PolarDB-X Search instances.
//
// Description:
//
// Retrieves a list of custom endpoints configured by the user to facilitate the management and viewing of private connection or VPC endpoint service settings.
//
// @param request - DescribeOpenSearchInstancesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeOpenSearchInstancesResponse
func (client *Client) DescribeOpenSearchInstancesWithOptions(request *DescribeOpenSearchInstancesRequest, runtime *dara.RuntimeOptions) (_result *DescribeOpenSearchInstancesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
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
		Action:      dara.String("DescribeOpenSearchInstances"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeOpenSearchInstancesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries PolarDB-X Search instances.
//
// Description:
//
// Retrieves a list of custom endpoints configured by the user to facilitate the management and viewing of private connection or VPC endpoint service settings.
//
// @param request - DescribeOpenSearchInstancesRequest
//
// @return DescribeOpenSearchInstancesResponse
func (client *Client) DescribeOpenSearchInstances(request *DescribeOpenSearchInstancesRequest) (_result *DescribeOpenSearchInstancesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeOpenSearchInstancesResponse{}
	_body, _err := client.DescribeOpenSearchInstancesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of PolarDB-X Search nodes.
//
// Description:
//
// This operation retrieves the list of virtual private clouds (VPCs) available under your account for instances, allowing you to select an appropriate network environment when creating or managing database instances.
//
// @param request - DescribeOpenSearchNodesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeOpenSearchNodesResponse
func (client *Client) DescribeOpenSearchNodesWithOptions(request *DescribeOpenSearchNodesRequest, runtime *dara.RuntimeOptions) (_result *DescribeOpenSearchNodesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeOpenSearchNodes"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeOpenSearchNodesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of PolarDB-X Search nodes.
//
// Description:
//
// This operation retrieves the list of virtual private clouds (VPCs) available under your account for instances, allowing you to select an appropriate network environment when creating or managing database instances.
//
// @param request - DescribeOpenSearchNodesRequest
//
// @return DescribeOpenSearchNodesResponse
func (client *Client) DescribeOpenSearchNodes(request *DescribeOpenSearchNodesRequest) (_result *DescribeOpenSearchNodesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeOpenSearchNodesResponse{}
	_body, _err := client.DescribeOpenSearchNodesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the resource usage of a PolarDB-X Search cluster.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - DescribeOpenSearchResourceUsageRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeOpenSearchResourceUsageResponse
func (client *Client) DescribeOpenSearchResourceUsageWithOptions(request *DescribeOpenSearchResourceUsageRequest, runtime *dara.RuntimeOptions) (_result *DescribeOpenSearchResourceUsageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeOpenSearchResourceUsage"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeOpenSearchResourceUsageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the resource usage of a PolarDB-X Search cluster.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - DescribeOpenSearchResourceUsageRequest
//
// @return DescribeOpenSearchResourceUsageResponse
func (client *Client) DescribeOpenSearchResourceUsage(request *DescribeOpenSearchResourceUsageRequest) (_result *DescribeOpenSearchResourceUsageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeOpenSearchResourceUsageResponse{}
	_body, _err := client.DescribeOpenSearchResourceUsageWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the node topology of a PolarDB-X Search cluster.
//
// Description:
//
// - Binary log files are retained for 15 days by default.
//
// - The returned log list includes all log records whose end time is later than the query start time and whose start time is earlier than the query end time.
//
// - If DownloadLink is not NULL, you can use this URL to download the backup file. The URL is valid for two days after it is generated. Download the file before it expires.
//
// @param request - DescribeOpenSearchTopologyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeOpenSearchTopologyResponse
func (client *Client) DescribeOpenSearchTopologyWithOptions(request *DescribeOpenSearchTopologyRequest, runtime *dara.RuntimeOptions) (_result *DescribeOpenSearchTopologyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeOpenSearchTopology"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeOpenSearchTopologyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the node topology of a PolarDB-X Search cluster.
//
// Description:
//
// - Binary log files are retained for 15 days by default.
//
// - The returned log list includes all log records whose end time is later than the query start time and whose start time is earlier than the query end time.
//
// - If DownloadLink is not NULL, you can use this URL to download the backup file. The URL is valid for two days after it is generated. Download the file before it expires.
//
// @param request - DescribeOpenSearchTopologyRequest
//
// @return DescribeOpenSearchTopologyResponse
func (client *Client) DescribeOpenSearchTopology(request *DescribeOpenSearchTopologyRequest) (_result *DescribeOpenSearchTopologyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeOpenSearchTopologyResponse{}
	_body, _err := client.DescribeOpenSearchTopologyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the PolarDB-X Search whitelists. You can filter the whitelists by network type.
//
// Description:
//
// - Binary log files are retained for 15 days by default.
//
// - The returned log list includes all log records whose end time is later than the query start time and whose start time is earlier than the query end time.
//
// - If DownloadLink is not NULL, you can download the backup file by using this URL. The URL is valid for two days after it is generated. Download the file before it expires.
//
// @param request - DescribeOpenSearchWhitelistsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeOpenSearchWhitelistsResponse
func (client *Client) DescribeOpenSearchWhitelistsWithOptions(request *DescribeOpenSearchWhitelistsRequest, runtime *dara.RuntimeOptions) (_result *DescribeOpenSearchWhitelistsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeOpenSearchWhitelists"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeOpenSearchWhitelistsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the PolarDB-X Search whitelists. You can filter the whitelists by network type.
//
// Description:
//
// - Binary log files are retained for 15 days by default.
//
// - The returned log list includes all log records whose end time is later than the query start time and whose start time is earlier than the query end time.
//
// - If DownloadLink is not NULL, you can download the backup file by using this URL. The URL is valid for two days after it is generated. Download the file before it expires.
//
// @param request - DescribeOpenSearchWhitelistsRequest
//
// @return DescribeOpenSearchWhitelistsResponse
func (client *Client) DescribeOpenSearchWhitelists(request *DescribeOpenSearchWhitelistsRequest) (_result *DescribeOpenSearchWhitelistsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeOpenSearchWhitelistsResponse{}
	_body, _err := client.DescribeOpenSearchWhitelistsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of database parameter groups created by users or supported by the system, including the basic information, associated engine types, and modification time of each parameter group.
//
// @param request - DescribeParameterGroupsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeParameterGroupsResponse
func (client *Client) DescribeParameterGroupsWithOptions(request *DescribeParameterGroupsRequest, runtime *dara.RuntimeOptions) (_result *DescribeParameterGroupsResponse, _err error) {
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
		Action:      dara.String("DescribeParameterGroups"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeParameterGroupsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of database parameter groups created by users or supported by the system, including the basic information, associated engine types, and modification time of each parameter group.
//
// @param request - DescribeParameterGroupsRequest
//
// @return DescribeParameterGroupsResponse
func (client *Client) DescribeParameterGroups(request *DescribeParameterGroupsRequest) (_result *DescribeParameterGroupsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeParameterGroupsResponse{}
	_body, _err := client.DescribeParameterGroupsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the parameter templates of an instance.
//
// @param request - DescribeParameterTemplatesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeParameterTemplatesResponse
func (client *Client) DescribeParameterTemplatesWithOptions(request *DescribeParameterTemplatesRequest, runtime *dara.RuntimeOptions) (_result *DescribeParameterTemplatesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceId) {
		query["DBInstanceId"] = request.DBInstanceId
	}

	if !dara.IsNil(request.EngineVersion) {
		query["EngineVersion"] = request.EngineVersion
	}

	if !dara.IsNil(request.ParamLevel) {
		query["ParamLevel"] = request.ParamLevel
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeParameterTemplates"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeParameterTemplatesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the parameter templates of an instance.
//
// @param request - DescribeParameterTemplatesRequest
//
// @return DescribeParameterTemplatesResponse
func (client *Client) DescribeParameterTemplates(request *DescribeParameterTemplatesRequest) (_result *DescribeParameterTemplatesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeParameterTemplatesResponse{}
	_body, _err := client.DescribeParameterTemplatesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the parameters of an instance.
//
// @param request - DescribeParametersRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeParametersResponse
func (client *Client) DescribeParametersWithOptions(request *DescribeParametersRequest, runtime *dara.RuntimeOptions) (_result *DescribeParametersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceId) {
		query["DBInstanceId"] = request.DBInstanceId
	}

	if !dara.IsNil(request.ParamLevel) {
		query["ParamLevel"] = request.ParamLevel
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeParameters"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeParametersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the parameters of an instance.
//
// @param request - DescribeParametersRequest
//
// @return DescribeParametersResponse
func (client *Client) DescribeParameters(request *DescribeParametersRequest) (_result *DescribeParametersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeParametersResponse{}
	_body, _err := client.DescribeParametersWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of all data nodes in a PolarDB-X instance, including node status, storage usage, and network addresses, to facilitate operations management and monitoring.
//
// @param request - DescribePolarxDataNodesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribePolarxDataNodesResponse
func (client *Client) DescribePolarxDataNodesWithOptions(request *DescribePolarxDataNodesRequest, runtime *dara.RuntimeOptions) (_result *DescribePolarxDataNodesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.NodeType) {
		query["NodeType"] = request.NodeType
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

	if !dara.IsNil(request.SearchKey) {
		query["SearchKey"] = request.SearchKey
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribePolarxDataNodes"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribePolarxDataNodesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of all data nodes in a PolarDB-X instance, including node status, storage usage, and network addresses, to facilitate operations management and monitoring.
//
// @param request - DescribePolarxDataNodesRequest
//
// @return DescribePolarxDataNodesResponse
func (client *Client) DescribePolarxDataNodes(request *DescribePolarxDataNodesRequest) (_result *DescribePolarxDataNodesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribePolarxDataNodesResponse{}
	_body, _err := client.DescribePolarxDataNodesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the access token for the agent file service.
//
// Description:
//
// Queries the access token for the agent file service.
//
// @param request - DescribePxfsAccessTokensRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribePxfsAccessTokensResponse
func (client *Client) DescribePxfsAccessTokensWithOptions(request *DescribePxfsAccessTokensRequest, runtime *dara.RuntimeOptions) (_result *DescribePxfsAccessTokensResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.IdentityName) {
		query["IdentityName"] = request.IdentityName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TenantId) {
		query["TenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribePxfsAccessTokens"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribePxfsAccessTokensResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the access token for the agent file service.
//
// Description:
//
// Queries the access token for the agent file service.
//
// @param request - DescribePxfsAccessTokensRequest
//
// @return DescribePxfsAccessTokensResponse
func (client *Client) DescribePxfsAccessTokens(request *DescribePxfsAccessTokensRequest) (_result *DescribePxfsAccessTokensResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribePxfsAccessTokensResponse{}
	_body, _err := client.DescribePxfsAccessTokensWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the information of an Agent file service instance.
//
// Description:
//
// Queries the information of an Agent file service instance.
//
// @param request - DescribePxfsInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribePxfsInfoResponse
func (client *Client) DescribePxfsInfoWithOptions(request *DescribePxfsInfoRequest, runtime *dara.RuntimeOptions) (_result *DescribePxfsInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribePxfsInfo"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribePxfsInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the information of an Agent file service instance.
//
// Description:
//
// Queries the information of an Agent file service instance.
//
// @param request - DescribePxfsInfoRequest
//
// @return DescribePxfsInfoResponse
func (client *Client) DescribePxfsInfo(request *DescribePxfsInfoRequest) (_result *DescribePxfsInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribePxfsInfoResponse{}
	_body, _err := client.DescribePxfsInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the whitelist for the agent file service.
//
// Description:
//
// Queries the whitelist for the agent file service.
//
// @param request - DescribePxfsSecurityIpsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribePxfsSecurityIpsResponse
func (client *Client) DescribePxfsSecurityIpsWithOptions(request *DescribePxfsSecurityIpsRequest, runtime *dara.RuntimeOptions) (_result *DescribePxfsSecurityIpsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribePxfsSecurityIps"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribePxfsSecurityIpsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the whitelist for the agent file service.
//
// Description:
//
// Queries the whitelist for the agent file service.
//
// @param request - DescribePxfsSecurityIpsRequest
//
// @return DescribePxfsSecurityIpsResponse
func (client *Client) DescribePxfsSecurityIps(request *DescribePxfsSecurityIpsRequest) (_result *DescribePxfsSecurityIpsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribePxfsSecurityIpsResponse{}
	_body, _err := client.DescribePxfsSecurityIpsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the Agent file service tenant.
//
// Description:
//
// Queries the Agent file service tenant.
//
// @param request - DescribePxfsTenantRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribePxfsTenantResponse
func (client *Client) DescribePxfsTenantWithOptions(request *DescribePxfsTenantRequest, runtime *dara.RuntimeOptions) (_result *DescribePxfsTenantResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TenantId) {
		query["TenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribePxfsTenant"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribePxfsTenantResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the Agent file service tenant.
//
// Description:
//
// Queries the Agent file service tenant.
//
// @param request - DescribePxfsTenantRequest
//
// @return DescribePxfsTenantResponse
func (client *Client) DescribePxfsTenant(request *DescribePxfsTenantRequest) (_result *DescribePxfsTenantResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribePxfsTenantResponse{}
	_body, _err := client.DescribePxfsTenantWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the tenant identity of the Agent file service.
//
// Description:
//
// Queries the tenant identity of the Agent file service.
//
// @param request - DescribePxfsUsersRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribePxfsUsersResponse
func (client *Client) DescribePxfsUsersWithOptions(request *DescribePxfsUsersRequest, runtime *dara.RuntimeOptions) (_result *DescribePxfsUsersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TenantId) {
		query["TenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribePxfsUsers"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribePxfsUsersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the tenant identity of the Agent file service.
//
// Description:
//
// Queries the tenant identity of the Agent file service.
//
// @param request - DescribePxfsUsersRequest
//
// @return DescribePxfsUsersResponse
func (client *Client) DescribePxfsUsers(request *DescribePxfsUsersRequest) (_result *DescribePxfsUsersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribePxfsUsersResponse{}
	_body, _err := client.DescribePxfsUsersWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries PXFuse instance information.
//
// Description:
//
// > 	- The SQL audit and analysis feature of PolarDB-X 2.0 is free of charge. However, Simple Log Service charges fees for storage space, read traffic, number of requests, data transformation, and data shipping. For more information about the SQL audit feature, see [Enable SQL audit and analysis](https://help.aliyun.com/document_detail/184619.html).
//
// @param request - DescribePxfuseInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribePxfuseInfoResponse
func (client *Client) DescribePxfuseInfoWithOptions(request *DescribePxfuseInfoRequest, runtime *dara.RuntimeOptions) (_result *DescribePxfuseInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribePxfuseInfo"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribePxfuseInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries PXFuse instance information.
//
// Description:
//
// > 	- The SQL audit and analysis feature of PolarDB-X 2.0 is free of charge. However, Simple Log Service charges fees for storage space, read traffic, number of requests, data transformation, and data shipping. For more information about the SQL audit feature, see [Enable SQL audit and analysis](https://help.aliyun.com/document_detail/184619.html).
//
// @param request - DescribePxfuseInfoRequest
//
// @return DescribePxfuseInfoResponse
func (client *Client) DescribePxfuseInfo(request *DescribePxfuseInfoRequest) (_result *DescribePxfuseInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribePxfuseInfoResponse{}
	_body, _err := client.DescribePxfuseInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the whitelist of a PXFuse instance.
//
// Description:
//
// > 	- The SQL audit and analysis feature of PolarDB-X 2.0 is free of charge. However, Simple Log Service charges fees for storage space, read traffic, number of requests, data transformation, and data shipping. For more information about the SQL audit feature, see [Enable SQL audit and analysis](https://help.aliyun.com/document_detail/184619.html).
//
// @param request - DescribePxfuseSecurityIpsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribePxfuseSecurityIpsResponse
func (client *Client) DescribePxfuseSecurityIpsWithOptions(request *DescribePxfuseSecurityIpsRequest, runtime *dara.RuntimeOptions) (_result *DescribePxfuseSecurityIpsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribePxfuseSecurityIps"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribePxfuseSecurityIpsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the whitelist of a PXFuse instance.
//
// Description:
//
// > 	- The SQL audit and analysis feature of PolarDB-X 2.0 is free of charge. However, Simple Log Service charges fees for storage space, read traffic, number of requests, data transformation, and data shipping. For more information about the SQL audit feature, see [Enable SQL audit and analysis](https://help.aliyun.com/document_detail/184619.html).
//
// @param request - DescribePxfuseSecurityIpsRequest
//
// @return DescribePxfuseSecurityIpsResponse
func (client *Client) DescribePxfuseSecurityIps(request *DescribePxfuseSecurityIpsRequest) (_result *DescribePxfuseSecurityIpsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribePxfuseSecurityIpsResponse{}
	_body, _err := client.DescribePxfuseSecurityIpsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of virtual private clouds (VPCs) available for PolarDB-X.
//
// Description:
//
// Retrieves the list of virtual private clouds (VPCs) available in your account for instances, so that you can select an appropriate network environment when creating or managing database instances.
//
// @param request - DescribeRdsVpcsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeRdsVpcsResponse
func (client *Client) DescribeRdsVpcsWithOptions(request *DescribeRdsVpcsRequest, runtime *dara.RuntimeOptions) (_result *DescribeRdsVpcsResponse, _err error) {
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

	if !dara.IsNil(request.ZoneId) {
		query["ZoneId"] = request.ZoneId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeRdsVpcs"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeRdsVpcsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of virtual private clouds (VPCs) available for PolarDB-X.
//
// Description:
//
// Retrieves the list of virtual private clouds (VPCs) available in your account for instances, so that you can select an appropriate network environment when creating or managing database instances.
//
// @param request - DescribeRdsVpcsRequest
//
// @return DescribeRdsVpcsResponse
func (client *Client) DescribeRdsVpcs(request *DescribeRdsVpcsRequest) (_result *DescribeRdsVpcsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeRdsVpcsResponse{}
	_body, _err := client.DescribeRdsVpcsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of vSwitches available for an ApsaraDB RDS instance in a virtual private cloud (VPC).
//
// Description:
//
// Retrieves the list of virtual private clouds (VPCs) available in your account to help you select an appropriate network environment when you create or manage database instances.
//
// @param request - DescribeRdsVswitchesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeRdsVswitchesResponse
func (client *Client) DescribeRdsVswitchesWithOptions(request *DescribeRdsVswitchesRequest, runtime *dara.RuntimeOptions) (_result *DescribeRdsVswitchesResponse, _err error) {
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

	if !dara.IsNil(request.VpcId) {
		query["VpcId"] = request.VpcId
	}

	if !dara.IsNil(request.ZoneId) {
		query["ZoneId"] = request.ZoneId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeRdsVswitches"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeRdsVswitchesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of vSwitches available for an ApsaraDB RDS instance in a virtual private cloud (VPC).
//
// Description:
//
// Retrieves the list of virtual private clouds (VPCs) available in your account to help you select an appropriate network environment when you create or manage database instances.
//
// @param request - DescribeRdsVswitchesRequest
//
// @return DescribeRdsVswitchesResponse
func (client *Client) DescribeRdsVswitches(request *DescribeRdsVswitchesRequest) (_result *DescribeRdsVswitchesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeRdsVswitchesResponse{}
	_body, _err := client.DescribeRdsVswitchesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of regions.
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeRegionsResponse
func (client *Client) DescribeRegionsWithOptions(runtime *dara.RuntimeOptions) (_result *DescribeRegionsResponse, _err error) {
	req := &openapiutil.OpenApiRequest{}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeRegions"),
		Version:     dara.String("2020-02-02"),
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
// Queries the list of regions.
//
// @return DescribeRegionsResponse
func (client *Client) DescribeRegions() (_result *DescribeRegionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeRegionsResponse{}
	_body, _err := client.DescribeRegionsWithOptions(runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of the replication latency inspection task for an instance.
//
// Description:
//
// During the data synchronization phase, proactively initiates a diagnostic task for the replication task to check for anomalies such as latency, interruption, and data inconsistency.
//
// @param request - DescribeRplInspectionTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeRplInspectionTaskResponse
func (client *Client) DescribeRplInspectionTaskWithOptions(request *DescribeRplInspectionTaskRequest, runtime *dara.RuntimeOptions) (_result *DescribeRplInspectionTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FailPageNumber) {
		query["FailPageNumber"] = request.FailPageNumber
	}

	if !dara.IsNil(request.FailPageSize) {
		query["FailPageSize"] = request.FailPageSize
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SlinkTaskId) {
		query["SlinkTaskId"] = request.SlinkTaskId
	}

	if !dara.IsNil(request.SuccessPageNumber) {
		query["SuccessPageNumber"] = request.SuccessPageNumber
	}

	if !dara.IsNil(request.SuccessPageSize) {
		query["SuccessPageSize"] = request.SuccessPageSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeRplInspectionTask"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeRplInspectionTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of the replication latency inspection task for an instance.
//
// Description:
//
// During the data synchronization phase, proactively initiates a diagnostic task for the replication task to check for anomalies such as latency, interruption, and data inconsistency.
//
// @param request - DescribeRplInspectionTaskRequest
//
// @return DescribeRplInspectionTaskResponse
func (client *Client) DescribeRplInspectionTask(request *DescribeRplInspectionTaskRequest) (_result *DescribeRplInspectionTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeRplInspectionTaskResponse{}
	_body, _err := client.DescribeRplInspectionTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Displays the progress of a scale-out migration task.
//
// @param request - DescribeScaleOutMigrateTaskListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeScaleOutMigrateTaskListResponse
func (client *Client) DescribeScaleOutMigrateTaskListWithOptions(request *DescribeScaleOutMigrateTaskListRequest, runtime *dara.RuntimeOptions) (_result *DescribeScaleOutMigrateTaskListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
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
		Action:      dara.String("DescribeScaleOutMigrateTaskList"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeScaleOutMigrateTaskListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Displays the progress of a scale-out migration task.
//
// @param request - DescribeScaleOutMigrateTaskListRequest
//
// @return DescribeScaleOutMigrateTaskListResponse
func (client *Client) DescribeScaleOutMigrateTaskList(request *DescribeScaleOutMigrateTaskListRequest) (_result *DescribeScaleOutMigrateTaskListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeScaleOutMigrateTaskListResponse{}
	_body, _err := client.DescribeScaleOutMigrateTaskListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the IP address whitelists of an instance.
//
// @param request - DescribeSecurityIpsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSecurityIpsResponse
func (client *Client) DescribeSecurityIpsWithOptions(request *DescribeSecurityIpsRequest, runtime *dara.RuntimeOptions) (_result *DescribeSecurityIpsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSecurityIps"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSecurityIpsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the IP address whitelists of an instance.
//
// @param request - DescribeSecurityIpsRequest
//
// @return DescribeSecurityIpsResponse
func (client *Client) DescribeSecurityIps(request *DescribeSecurityIpsRequest) (_result *DescribeSecurityIpsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSecurityIpsResponse{}
	_body, _err := client.DescribeSecurityIpsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the status of a service account.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - DescribeServiceAccountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeServiceAccountResponse
func (client *Client) DescribeServiceAccountWithOptions(request *DescribeServiceAccountRequest, runtime *dara.RuntimeOptions) (_result *DescribeServiceAccountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeServiceAccount"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeServiceAccountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the status of a service account.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - DescribeServiceAccountRequest
//
// @return DescribeServiceAccountResponse
func (client *Client) DescribeServiceAccount(request *DescribeServiceAccountRequest) (_result *DescribeServiceAccountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeServiceAccountResponse{}
	_body, _err := client.DescribeServiceAccountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the storage space usage details of an instance, including the total capacity, used space, and remaining space.
//
// @param request - DescribeShowStorageInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeShowStorageInfoResponse
func (client *Client) DescribeShowStorageInfoWithOptions(request *DescribeShowStorageInfoRequest, runtime *dara.RuntimeOptions) (_result *DescribeShowStorageInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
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
		Action:      dara.String("DescribeShowStorageInfo"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeShowStorageInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the storage space usage details of an instance, including the total capacity, used space, and remaining space.
//
// @param request - DescribeShowStorageInfoRequest
//
// @return DescribeShowStorageInfoResponse
func (client *Client) DescribeShowStorageInfo(request *DescribeShowStorageInfoRequest) (_result *DescribeShowStorageInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeShowStorageInfoResponse{}
	_body, _err := client.DescribeShowStorageInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of slow SQL queries on compute nodes and storage nodes of PolarDB-X.
//
// @param request - DescribeSlowLogRecordsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSlowLogRecordsResponse
func (client *Client) DescribeSlowLogRecordsWithOptions(request *DescribeSlowLogRecordsRequest, runtime *dara.RuntimeOptions) (_result *DescribeSlowLogRecordsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CharacterType) {
		query["CharacterType"] = request.CharacterType
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.DBName) {
		query["DBName"] = request.DBName
	}

	if !dara.IsNil(request.DBNodeIds) {
		query["DBNodeIds"] = request.DBNodeIds
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Page) {
		query["Page"] = request.Page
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSlowLogRecords"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSlowLogRecordsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of slow SQL queries on compute nodes and storage nodes of PolarDB-X.
//
// @param request - DescribeSlowLogRecordsRequest
//
// @return DescribeSlowLogRecordsResponse
func (client *Client) DescribeSlowLogRecords(request *DescribeSlowLogRecordsRequest) (_result *DescribeSlowLogRecordsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSlowLogRecordsResponse{}
	_body, _err := client.DescribeSlowLogRecordsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves SQL audit information.
//
// Description:
//
// > 	- The SQL audit and analysis feature of PolarDB-X 2.0 is free of charge. However, Simple Log Service charges fees for storage space, read traffic, number of requests, data transformation, and data shipping. For more information about the SQL audit feature, see [Enable SQL audit and analysis](https://help.aliyun.com/document_detail/184619.html).
//
// @param request - DescribeSqlAuditInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSqlAuditInfoResponse
func (client *Client) DescribeSqlAuditInfoWithOptions(request *DescribeSqlAuditInfoRequest, runtime *dara.RuntimeOptions) (_result *DescribeSqlAuditInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuditAccountName) {
		query["AuditAccountName"] = request.AuditAccountName
	}

	if !dara.IsNil(request.AuditAccountPassword) {
		query["AuditAccountPassword"] = request.AuditAccountPassword
	}

	if !dara.IsNil(request.DBInstanceId) {
		query["DBInstanceId"] = request.DBInstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSqlAuditInfo"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSqlAuditInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves SQL audit information.
//
// Description:
//
// > 	- The SQL audit and analysis feature of PolarDB-X 2.0 is free of charge. However, Simple Log Service charges fees for storage space, read traffic, number of requests, data transformation, and data shipping. For more information about the SQL audit feature, see [Enable SQL audit and analysis](https://help.aliyun.com/document_detail/184619.html).
//
// @param request - DescribeSqlAuditInfoRequest
//
// @return DescribeSqlAuditInfoResponse
func (client *Client) DescribeSqlAuditInfo(request *DescribeSqlAuditInfoRequest) (_result *DescribeSqlAuditInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSqlAuditInfoResponse{}
	_body, _err := client.DescribeSqlAuditInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of SQL flashback tasks by calling the DescribeSqlFlashbackTaskList operation.
//
// @param request - DescribeSqlFlashbackTaskListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSqlFlashbackTaskListResponse
func (client *Client) DescribeSqlFlashbackTaskListWithOptions(request *DescribeSqlFlashbackTaskListRequest, runtime *dara.RuntimeOptions) (_result *DescribeSqlFlashbackTaskListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PolardbxInstanceId) {
		query["PolardbxInstanceId"] = request.PolardbxInstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSqlFlashbackTaskList"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSqlFlashbackTaskListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of SQL flashback tasks by calling the DescribeSqlFlashbackTaskList operation.
//
// @param request - DescribeSqlFlashbackTaskListRequest
//
// @return DescribeSqlFlashbackTaskListResponse
func (client *Client) DescribeSqlFlashbackTaskList(request *DescribeSqlFlashbackTaskListRequest) (_result *DescribeSqlFlashbackTaskListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSqlFlashbackTaskListResponse{}
	_body, _err := client.DescribeSqlFlashbackTaskListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of storage pools, including capacity, usage, and status.
//
// @param request - DescribeStoragePoolInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeStoragePoolInfoResponse
func (client *Client) DescribeStoragePoolInfoWithOptions(request *DescribeStoragePoolInfoRequest, runtime *dara.RuntimeOptions) (_result *DescribeStoragePoolInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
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
		Action:      dara.String("DescribeStoragePoolInfo"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeStoragePoolInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of storage pools, including capacity, usage, and status.
//
// @param request - DescribeStoragePoolInfoRequest
//
// @return DescribeStoragePoolInfoResponse
func (client *Client) DescribeStoragePoolInfo(request *DescribeStoragePoolInfoRequest) (_result *DescribeStoragePoolInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeStoragePoolInfoResponse{}
	_body, _err := client.DescribeStoragePoolInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a database structure import task.
//
// Description:
//
// The CreateDataImportTask operation creates a data import task. It supports importing SQL or CSV files stored in OSS, on ECS instances, or directly passed in the request into a target database instance. By specifying the instance ID, database name, engine type, data source (such as the OSS path), and import type, the system asynchronously or synchronously performs data write operations. This operation is applicable to scenarios such as data migration, initialization, and data backfilling. It returns a task ID for subsequent status query and management.
//
// @param request - DescribeStructureImportTaskInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeStructureImportTaskInfoResponse
func (client *Client) DescribeStructureImportTaskInfoWithOptions(request *DescribeStructureImportTaskInfoRequest, runtime *dara.RuntimeOptions) (_result *DescribeStructureImportTaskInfoResponse, _err error) {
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

	if !dara.IsNil(request.SlinkTaskId) {
		query["SlinkTaskId"] = request.SlinkTaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeStructureImportTaskInfo"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeStructureImportTaskInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a database structure import task.
//
// Description:
//
// The CreateDataImportTask operation creates a data import task. It supports importing SQL or CSV files stored in OSS, on ECS instances, or directly passed in the request into a target database instance. By specifying the instance ID, database name, engine type, data source (such as the OSS path), and import type, the system asynchronously or synchronously performs data write operations. This operation is applicable to scenarios such as data migration, initialization, and data backfilling. It returns a task ID for subsequent status query and management.
//
// @param request - DescribeStructureImportTaskInfoRequest
//
// @return DescribeStructureImportTaskInfoResponse
func (client *Client) DescribeStructureImportTaskInfo(request *DescribeStructureImportTaskInfoRequest) (_result *DescribeStructureImportTaskInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeStructureImportTaskInfoResponse{}
	_body, _err := client.DescribeStructureImportTaskInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the Supabase API key.
//
// Description:
//
// - Binary log files are retained for 15 days by default.
//
// - The returned log list includes all logs whose log record end time is after the query start time and whose log record start time is before the query end time.
//
// - If DownloadLink is not NULL, you can use this URL to download the backup file. The URL is valid for 2 days after it is generated. Download the file before it expires.
//
// @param request - DescribeSupabaseApiKeyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSupabaseApiKeyResponse
func (client *Client) DescribeSupabaseApiKeyWithOptions(request *DescribeSupabaseApiKeyRequest, runtime *dara.RuntimeOptions) (_result *DescribeSupabaseApiKeyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSupabaseApiKey"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSupabaseApiKeyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the Supabase API key.
//
// Description:
//
// - Binary log files are retained for 15 days by default.
//
// - The returned log list includes all logs whose log record end time is after the query start time and whose log record start time is before the query end time.
//
// - If DownloadLink is not NULL, you can use this URL to download the backup file. The URL is valid for 2 days after it is generated. Download the file before it expires.
//
// @param request - DescribeSupabaseApiKeyRequest
//
// @return DescribeSupabaseApiKeyResponse
func (client *Client) DescribeSupabaseApiKey(request *DescribeSupabaseApiKeyRequest) (_result *DescribeSupabaseApiKeyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSupabaseApiKeyResponse{}
	_body, _err := client.DescribeSupabaseApiKeyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a Supabase instance.
//
// Description:
//
// ***
//
// @param request - DescribeSupabaseInstanceAttributeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSupabaseInstanceAttributeResponse
func (client *Client) DescribeSupabaseInstanceAttributeWithOptions(request *DescribeSupabaseInstanceAttributeRequest, runtime *dara.RuntimeOptions) (_result *DescribeSupabaseInstanceAttributeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSupabaseInstanceAttribute"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSupabaseInstanceAttributeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a Supabase instance.
//
// Description:
//
// ***
//
// @param request - DescribeSupabaseInstanceAttributeRequest
//
// @return DescribeSupabaseInstanceAttributeResponse
func (client *Client) DescribeSupabaseInstanceAttribute(request *DescribeSupabaseInstanceAttributeRequest) (_result *DescribeSupabaseInstanceAttributeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSupabaseInstanceAttributeResponse{}
	_body, _err := client.DescribeSupabaseInstanceAttributeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of Supabase instances.
//
// Description:
//
// Retrieves the list of custom endpoints configured by the user to facilitate the management and viewing of private connections or VPC endpoint service settings.
//
// @param request - DescribeSupabaseInstancesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSupabaseInstancesResponse
func (client *Client) DescribeSupabaseInstancesWithOptions(request *DescribeSupabaseInstancesRequest, runtime *dara.RuntimeOptions) (_result *DescribeSupabaseInstancesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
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
		Action:      dara.String("DescribeSupabaseInstances"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSupabaseInstancesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of Supabase instances.
//
// Description:
//
// Retrieves the list of custom endpoints configured by the user to facilitate the management and viewing of private connections or VPC endpoint service settings.
//
// @param request - DescribeSupabaseInstancesRequest
//
// @return DescribeSupabaseInstancesResponse
func (client *Client) DescribeSupabaseInstances(request *DescribeSupabaseInstancesRequest) (_result *DescribeSupabaseInstancesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSupabaseInstancesResponse{}
	_body, _err := client.DescribeSupabaseInstancesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the Supabase IP whitelist.
//
// Description:
//
// - Binary log files are retained for 15 days by default.
//
// - The returned log list includes all log records whose log record end time is after the query start time and whose log record start time is before the query end time.
//
// - If DownloadLink is not NULL, you can download the backup file by using this URL. The URL is valid for 2 days after it is generated. Download the file before it expires.
//
// @param request - DescribeSupabaseIpWhitelistRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSupabaseIpWhitelistResponse
func (client *Client) DescribeSupabaseIpWhitelistWithOptions(request *DescribeSupabaseIpWhitelistRequest, runtime *dara.RuntimeOptions) (_result *DescribeSupabaseIpWhitelistResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.GroupName) {
		query["GroupName"] = request.GroupName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSupabaseIpWhitelist"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSupabaseIpWhitelistResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the Supabase IP whitelist.
//
// Description:
//
// - Binary log files are retained for 15 days by default.
//
// - The returned log list includes all log records whose log record end time is after the query start time and whose log record start time is before the query end time.
//
// - If DownloadLink is not NULL, you can download the backup file by using this URL. The URL is valid for 2 days after it is generated. Download the file before it expires.
//
// @param request - DescribeSupabaseIpWhitelistRequest
//
// @return DescribeSupabaseIpWhitelistResponse
func (client *Client) DescribeSupabaseIpWhitelist(request *DescribeSupabaseIpWhitelistRequest) (_result *DescribeSupabaseIpWhitelistResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSupabaseIpWhitelistResponse{}
	_body, _err := client.DescribeSupabaseIpWhitelistWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves tag information.
//
// @param request - DescribeTagsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeTagsResponse
func (client *Client) DescribeTagsWithOptions(request *DescribeTagsRequest, runtime *dara.RuntimeOptions) (_result *DescribeTagsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TagKey) {
		query["TagKey"] = request.TagKey
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeTags"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeTagsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves tag information.
//
// @param request - DescribeTagsRequest
//
// @return DescribeTagsResponse
func (client *Client) DescribeTags(request *DescribeTagsRequest) (_result *DescribeTagsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeTagsResponse{}
	_body, _err := client.DescribeTagsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the list of tasks for an instance.
//
// @param request - DescribeTasksRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeTasksResponse
func (client *Client) DescribeTasksWithOptions(request *DescribeTasksRequest, runtime *dara.RuntimeOptions) (_result *DescribeTasksResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceId) {
		query["DBInstanceId"] = request.DBInstanceId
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
		Action:      dara.String("DescribeTasks"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeTasksResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the list of tasks for an instance.
//
// @param request - DescribeTasksRequest
//
// @return DescribeTasksResponse
func (client *Client) DescribeTasks(request *DescribeTasksRequest) (_result *DescribeTasksResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeTasksResponse{}
	_body, _err := client.DescribeTasksWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the current status of a task that upgrades or converts a standard instance to an Enterprise instance.
//
// @param request - DescribeTransformStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeTransformStatusResponse
func (client *Client) DescribeTransformStatusWithOptions(request *DescribeTransformStatusRequest, runtime *dara.RuntimeOptions) (_result *DescribeTransformStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.QueryReport) {
		query["QueryReport"] = request.QueryReport
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeTransformStatus"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeTransformStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the current status of a task that upgrades or converts a standard instance to an Enterprise instance.
//
// @param request - DescribeTransformStatusRequest
//
// @return DescribeTransformStatusResponse
func (client *Client) DescribeTransformStatus(request *DescribeTransformStatusRequest) (_result *DescribeTransformStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeTransformStatusResponse{}
	_body, _err := client.DescribeTransformStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the list of user TDE keys.
//
// @param request - DescribeUserEncryptionKeyListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeUserEncryptionKeyListResponse
func (client *Client) DescribeUserEncryptionKeyListWithOptions(request *DescribeUserEncryptionKeyListRequest, runtime *dara.RuntimeOptions) (_result *DescribeUserEncryptionKeyListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeUserEncryptionKeyList"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeUserEncryptionKeyListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the list of user TDE keys.
//
// @param request - DescribeUserEncryptionKeyListRequest
//
// @return DescribeUserEncryptionKeyListResponse
func (client *Client) DescribeUserEncryptionKeyList(request *DescribeUserEncryptionKeyListRequest) (_result *DescribeUserEncryptionKeyListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeUserEncryptionKeyListResponse{}
	_body, _err := client.DescribeUserEncryptionKeyListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables public network access to PolarDB-X Search.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - DisableOpenSearchPublicEndpointRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableOpenSearchPublicEndpointResponse
func (client *Client) DisableOpenSearchPublicEndpointWithOptions(request *DisableOpenSearchPublicEndpointRequest, runtime *dara.RuntimeOptions) (_result *DisableOpenSearchPublicEndpointResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.NodeType) {
		query["NodeType"] = request.NodeType
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableOpenSearchPublicEndpoint"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableOpenSearchPublicEndpointResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables public network access to PolarDB-X Search.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - DisableOpenSearchPublicEndpointRequest
//
// @return DisableOpenSearchPublicEndpointResponse
func (client *Client) DisableOpenSearchPublicEndpoint(request *DisableOpenSearchPublicEndpointRequest) (_result *DisableOpenSearchPublicEndpointResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableOpenSearchPublicEndpointResponse{}
	_body, _err := client.DisableOpenSearchPublicEndpointWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables the three-role mode.
//
// @param request - DisableRightsSeparationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableRightsSeparationResponse
func (client *Client) DisableRightsSeparationWithOptions(request *DisableRightsSeparationRequest, runtime *dara.RuntimeOptions) (_result *DisableRightsSeparationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.DbaAccountName) {
		query["DbaAccountName"] = request.DbaAccountName
	}

	if !dara.IsNil(request.DbaAccountPassword) {
		query["DbaAccountPassword"] = request.DbaAccountPassword
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableRightsSeparation"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableRightsSeparationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables the three-role mode.
//
// @param request - DisableRightsSeparationRequest
//
// @return DisableRightsSeparationResponse
func (client *Client) DisableRightsSeparation(request *DisableRightsSeparationRequest) (_result *DisableRightsSeparationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableRightsSeparationResponse{}
	_body, _err := client.DisableRightsSeparationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables the SQL audit feature.
//
// Description:
//
// > After the SQL audit and analysis feature is disabled, data is no longer written to Simple Log Service. However, you can still view historical data, which incurs storage and indexing fees. You can delete all data to deactivate Simple Log Service. After Simple Log Service is deactivated, no further fees are incurred. For more information about deactivating Simple Log Service, see [Deactivate Simple Log Service](https://help.aliyun.com/document_detail/90650.html).
//
// @param request - DisableSqlAuditRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableSqlAuditResponse
func (client *Client) DisableSqlAuditWithOptions(request *DisableSqlAuditRequest, runtime *dara.RuntimeOptions) (_result *DisableSqlAuditResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuditAccountName) {
		query["AuditAccountName"] = request.AuditAccountName
	}

	if !dara.IsNil(request.AuditAccountPassword) {
		query["AuditAccountPassword"] = request.AuditAccountPassword
	}

	if !dara.IsNil(request.DBInstanceId) {
		query["DBInstanceId"] = request.DBInstanceId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableSqlAudit"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableSqlAuditResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables the SQL audit feature.
//
// Description:
//
// > After the SQL audit and analysis feature is disabled, data is no longer written to Simple Log Service. However, you can still view historical data, which incurs storage and indexing fees. You can delete all data to deactivate Simple Log Service. After Simple Log Service is deactivated, no further fees are incurred. For more information about deactivating Simple Log Service, see [Deactivate Simple Log Service](https://help.aliyun.com/document_detail/90650.html).
//
// @param request - DisableSqlAuditRequest
//
// @return DisableSqlAuditResponse
func (client *Client) DisableSqlAudit(request *DisableSqlAuditRequest) (_result *DisableSqlAuditResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableSqlAuditResponse{}
	_body, _err := client.DisableSqlAuditWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables public network access for PolarDB-X Search.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - EnableOpenSearchPublicEndpointRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableOpenSearchPublicEndpointResponse
func (client *Client) EnableOpenSearchPublicEndpointWithOptions(request *EnableOpenSearchPublicEndpointRequest, runtime *dara.RuntimeOptions) (_result *EnableOpenSearchPublicEndpointResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.NodeType) {
		query["NodeType"] = request.NodeType
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableOpenSearchPublicEndpoint"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableOpenSearchPublicEndpointResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables public network access for PolarDB-X Search.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - EnableOpenSearchPublicEndpointRequest
//
// @return EnableOpenSearchPublicEndpointResponse
func (client *Client) EnableOpenSearchPublicEndpoint(request *EnableOpenSearchPublicEndpointRequest) (_result *EnableOpenSearchPublicEndpointResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableOpenSearchPublicEndpointResponse{}
	_body, _err := client.EnableOpenSearchPublicEndpointWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables the three-role mode.
//
// @param request - EnableRightsSeparationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableRightsSeparationResponse
func (client *Client) EnableRightsSeparationWithOptions(request *EnableRightsSeparationRequest, runtime *dara.RuntimeOptions) (_result *EnableRightsSeparationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuditAccountDescription) {
		query["AuditAccountDescription"] = request.AuditAccountDescription
	}

	if !dara.IsNil(request.AuditAccountName) {
		query["AuditAccountName"] = request.AuditAccountName
	}

	if !dara.IsNil(request.AuditAccountPassword) {
		query["AuditAccountPassword"] = request.AuditAccountPassword
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SecurityAccountDescription) {
		query["SecurityAccountDescription"] = request.SecurityAccountDescription
	}

	if !dara.IsNil(request.SecurityAccountName) {
		query["SecurityAccountName"] = request.SecurityAccountName
	}

	if !dara.IsNil(request.SecurityAccountPassword) {
		query["SecurityAccountPassword"] = request.SecurityAccountPassword
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableRightsSeparation"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableRightsSeparationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables the three-role mode.
//
// @param request - EnableRightsSeparationRequest
//
// @return EnableRightsSeparationResponse
func (client *Client) EnableRightsSeparation(request *EnableRightsSeparationRequest) (_result *EnableRightsSeparationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableRightsSeparationResponse{}
	_body, _err := client.EnableRightsSeparationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables the SQL audit feature.
//
// Description:
//
// > 	- The SQL audit and analysis feature of PolarDB-X 2.0 is free of charge. However, Simple Log Service charges fees for storage space, read traffic, number of requests, data transformation, and data shipping. For more information about the SQL audit feature, see [Enable SQL audit and analysis](https://help.aliyun.com/document_detail/184619.html).
//
// @param request - EnableSqlAuditRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableSqlAuditResponse
func (client *Client) EnableSqlAuditWithOptions(request *EnableSqlAuditRequest, runtime *dara.RuntimeOptions) (_result *EnableSqlAuditResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AuditAccountName) {
		query["AuditAccountName"] = request.AuditAccountName
	}

	if !dara.IsNil(request.AuditAccountPassword) {
		query["AuditAccountPassword"] = request.AuditAccountPassword
	}

	if !dara.IsNil(request.DBInstanceId) {
		query["DBInstanceId"] = request.DBInstanceId
	}

	if !dara.IsNil(request.ExpireAfterDays) {
		query["ExpireAfterDays"] = request.ExpireAfterDays
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableSqlAudit"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableSqlAuditResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables the SQL audit feature.
//
// Description:
//
// > 	- The SQL audit and analysis feature of PolarDB-X 2.0 is free of charge. However, Simple Log Service charges fees for storage space, read traffic, number of requests, data transformation, and data shipping. For more information about the SQL audit feature, see [Enable SQL audit and analysis](https://help.aliyun.com/document_detail/184619.html).
//
// @param request - EnableSqlAuditRequest
//
// @return EnableSqlAuditResponse
func (client *Client) EnableSqlAudit(request *EnableSqlAuditRequest) (_result *EnableSqlAuditResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableSqlAuditResponse{}
	_body, _err := client.EnableSqlAuditWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Executes a metadata query.
//
// Description:
//
// Deletes the custom endpoint of a specified database instance and disables access to the domain name.
//
// @param request - ExecuteMetaQueryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExecuteMetaQueryResponse
func (client *Client) ExecuteMetaQueryWithOptions(request *ExecuteMetaQueryRequest, runtime *dara.RuntimeOptions) (_result *ExecuteMetaQueryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.MaxResultRows) {
		query["MaxResultRows"] = request.MaxResultRows
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Sql) {
		query["Sql"] = request.Sql
	}

	if !dara.IsNil(request.StorageInstId) {
		query["StorageInstId"] = request.StorageInstId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ExecuteMetaQuery"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ExecuteMetaQueryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Executes a metadata query.
//
// Description:
//
// Deletes the custom endpoint of a specified database instance and disables access to the domain name.
//
// @param request - ExecuteMetaQueryRequest
//
// @return ExecuteMetaQueryResponse
func (client *Client) ExecuteMetaQuery(request *ExecuteMetaQueryRequest) (_result *ExecuteMetaQueryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ExecuteMetaQueryResponse{}
	_body, _err := client.ExecuteMetaQueryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of PXFS tenants.
//
// Description:
//
// Queries the list of PXFS tenants under a specified PolarDB-X instance and returns the tenant quota, throttling, and usage information.
//
// @param request - ListPxfsTenantsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListPxfsTenantsResponse
func (client *Client) ListPxfsTenantsWithOptions(request *ListPxfsTenantsRequest, runtime *dara.RuntimeOptions) (_result *ListPxfsTenantsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListPxfsTenants"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListPxfsTenantsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of PXFS tenants.
//
// Description:
//
// Queries the list of PXFS tenants under a specified PolarDB-X instance and returns the tenant quota, throttling, and usage information.
//
// @param request - ListPxfsTenantsRequest
//
// @return ListPxfsTenantsResponse
func (client *Client) ListPxfsTenants(request *ListPxfsTenantsRequest) (_result *ListPxfsTenantsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListPxfsTenantsResponse{}
	_body, _err := client.ListPxfsTenantsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of tags.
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
		Version:     dara.String("2020-02-02"),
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
// Retrieves a list of tags.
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
// Migrates an instance from one zone to another.
//
// @param request - MigrateDBInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return MigrateDBInstanceResponse
func (client *Client) MigrateDBInstanceWithOptions(request *MigrateDBInstanceRequest, runtime *dara.RuntimeOptions) (_result *MigrateDBInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.PrimaryZoneId) {
		query["PrimaryZoneId"] = request.PrimaryZoneId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SecondaryZoneId) {
		query["SecondaryZoneId"] = request.SecondaryZoneId
	}

	if !dara.IsNil(request.SwitchMode) {
		query["SwitchMode"] = request.SwitchMode
	}

	if !dara.IsNil(request.TertiaryZoneId) {
		query["TertiaryZoneId"] = request.TertiaryZoneId
	}

	if !dara.IsNil(request.TopologyType) {
		query["TopologyType"] = request.TopologyType
	}

	if !dara.IsNil(request.VpcId) {
		query["VpcId"] = request.VpcId
	}

	if !dara.IsNil(request.VswitchId) {
		query["VswitchId"] = request.VswitchId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("MigrateDBInstance"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &MigrateDBInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Migrates an instance from one zone to another.
//
// @param request - MigrateDBInstanceRequest
//
// @return MigrateDBInstanceResponse
func (client *Client) MigrateDBInstance(request *MigrateDBInstanceRequest) (_result *MigrateDBInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &MigrateDBInstanceResponse{}
	_body, _err := client.MigrateDBInstanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the description of an account by calling the ModifyAccountDescription operation.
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

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyAccountDescription"),
		Version:     dara.String("2020-02-02"),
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
// Modifies the description of an account by calling the ModifyAccountDescription operation.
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
// Modifies the permissions of a standard account.
//
// @param request - ModifyAccountPrivilegeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyAccountPrivilegeResponse
func (client *Client) ModifyAccountPrivilegeWithOptions(request *ModifyAccountPrivilegeRequest, runtime *dara.RuntimeOptions) (_result *ModifyAccountPrivilegeResponse, _err error) {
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

	if !dara.IsNil(request.AccountPrivilege) {
		query["AccountPrivilege"] = request.AccountPrivilege
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.DbName) {
		query["DbName"] = request.DbName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SecurityAccountName) {
		query["SecurityAccountName"] = request.SecurityAccountName
	}

	if !dara.IsNil(request.SecurityAccountPassword) {
		query["SecurityAccountPassword"] = request.SecurityAccountPassword
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyAccountPrivilege"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyAccountPrivilegeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the permissions of a standard account.
//
// @param request - ModifyAccountPrivilegeRequest
//
// @return ModifyAccountPrivilegeResponse
func (client *Client) ModifyAccountPrivilege(request *ModifyAccountPrivilegeRequest) (_result *ModifyAccountPrivilegeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyAccountPrivilegeResponse{}
	_body, _err := client.ModifyAccountPrivilegeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the time configuration for O&M events.
//
// @param request - ModifyActiveOperationMaintainConfRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyActiveOperationMaintainConfResponse
func (client *Client) ModifyActiveOperationMaintainConfWithOptions(request *ModifyActiveOperationMaintainConfRequest, runtime *dara.RuntimeOptions) (_result *ModifyActiveOperationMaintainConfResponse, _err error) {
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
		Action:      dara.String("ModifyActiveOperationMaintainConf"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyActiveOperationMaintainConfResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the time configuration for O&M events.
//
// @param request - ModifyActiveOperationMaintainConfRequest
//
// @return ModifyActiveOperationMaintainConfResponse
func (client *Client) ModifyActiveOperationMaintainConf(request *ModifyActiveOperationMaintainConfRequest) (_result *ModifyActiveOperationMaintainConfResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyActiveOperationMaintainConfResponse{}
	_body, _err := client.ModifyActiveOperationMaintainConfWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the execution time of O&M events.
//
// @param request - ModifyActiveOperationTasksRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyActiveOperationTasksResponse
func (client *Client) ModifyActiveOperationTasksWithOptions(request *ModifyActiveOperationTasksRequest, runtime *dara.RuntimeOptions) (_result *ModifyActiveOperationTasksResponse, _err error) {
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

	if !dara.IsNil(request.ImmediateStart) {
		query["ImmediateStart"] = request.ImmediateStart
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SwitchTime) {
		query["SwitchTime"] = request.SwitchTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyActiveOperationTasks"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyActiveOperationTasksResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the execution time of O&M events.
//
// @param request - ModifyActiveOperationTasksRequest
//
// @return ModifyActiveOperationTasksResponse
func (client *Client) ModifyActiveOperationTasks(request *ModifyActiveOperationTasksRequest) (_result *ModifyActiveOperationTasksResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyActiveOperationTasksResponse{}
	_body, _err := client.ModifyActiveOperationTasksWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the CDC configuration.
//
// Description:
//
// ***
//
// @param request - ModifyCdcClassRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyCdcClassResponse
func (client *Client) ModifyCdcClassWithOptions(request *ModifyCdcClassRequest, runtime *dara.RuntimeOptions) (_result *ModifyCdcClassResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CDCNodeCount) {
		query["CDCNodeCount"] = request.CDCNodeCount
	}

	if !dara.IsNil(request.CdcClass) {
		query["CdcClass"] = request.CdcClass
	}

	if !dara.IsNil(request.InstanceName) {
		query["InstanceName"] = request.InstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SwitchMode) {
		query["SwitchMode"] = request.SwitchMode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyCdcClass"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyCdcClassResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the CDC configuration.
//
// Description:
//
// ***
//
// @param request - ModifyCdcClassRequest
//
// @return ModifyCdcClassResponse
func (client *Client) ModifyCdcClass(request *ModifyCdcClassRequest) (_result *ModifyCdcClassResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyCdcClassResponse{}
	_body, _err := client.ModifyCdcClassWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the column store specifications.
//
// Description:
//
// ***
//
// @param request - ModifyColumnarClassRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyColumnarClassResponse
func (client *Client) ModifyColumnarClassWithOptions(request *ModifyColumnarClassRequest, runtime *dara.RuntimeOptions) (_result *ModifyColumnarClassResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ColumnarClass) {
		query["ColumnarClass"] = request.ColumnarClass
	}

	if !dara.IsNil(request.ColumnarNodeCount) {
		query["ColumnarNodeCount"] = request.ColumnarNodeCount
	}

	if !dara.IsNil(request.InstanceName) {
		query["InstanceName"] = request.InstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SwitchMode) {
		query["SwitchMode"] = request.SwitchMode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyColumnarClass"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyColumnarClassResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the column store specifications.
//
// Description:
//
// ***
//
// @param request - ModifyColumnarClassRequest
//
// @return ModifyColumnarClassResponse
func (client *Client) ModifyColumnarClass(request *ModifyColumnarClassRequest) (_result *ModifyColumnarClassResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyColumnarClassResponse{}
	_body, _err := client.ModifyColumnarClassWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Synchronously modifies the whitelists for the context service and dashboard.
//
// Description:
//
// ***
//
// @param request - ModifyContext0SecurityIpsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyContext0SecurityIpsResponse
func (client *Client) ModifyContext0SecurityIpsWithOptions(request *ModifyContext0SecurityIpsRequest, runtime *dara.RuntimeOptions) (_result *ModifyContext0SecurityIpsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.GroupName) {
		query["GroupName"] = request.GroupName
	}

	if !dara.IsNil(request.ModifyMode) {
		query["ModifyMode"] = request.ModifyMode
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SecurityIPList) {
		query["SecurityIPList"] = request.SecurityIPList
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyContext0SecurityIps"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyContext0SecurityIpsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Synchronously modifies the whitelists for the context service and dashboard.
//
// Description:
//
// ***
//
// @param request - ModifyContext0SecurityIpsRequest
//
// @return ModifyContext0SecurityIpsResponse
func (client *Client) ModifyContext0SecurityIps(request *ModifyContext0SecurityIpsRequest) (_result *ModifyContext0SecurityIpsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyContext0SecurityIpsResponse{}
	_body, _err := client.ModifyContext0SecurityIpsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the whitelist for a ContextDB-X service ReplicaSet.
//
// Description:
//
// ***
//
// @param request - ModifyContextDBSecurityIpsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyContextDBSecurityIpsResponse
func (client *Client) ModifyContextDBSecurityIpsWithOptions(request *ModifyContextDBSecurityIpsRequest, runtime *dara.RuntimeOptions) (_result *ModifyContextDBSecurityIpsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.GroupName) {
		query["GroupName"] = request.GroupName
	}

	if !dara.IsNil(request.ModifyMode) {
		query["ModifyMode"] = request.ModifyMode
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SecurityIPList) {
		query["SecurityIPList"] = request.SecurityIPList
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyContextDBSecurityIps"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyContextDBSecurityIpsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the whitelist for a ContextDB-X service ReplicaSet.
//
// Description:
//
// ***
//
// @param request - ModifyContextDBSecurityIpsRequest
//
// @return ModifyContextDBSecurityIpsResponse
func (client *Client) ModifyContextDBSecurityIps(request *ModifyContextDBSecurityIpsRequest) (_result *ModifyContextDBSecurityIpsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyContextDBSecurityIpsResponse{}
	_body, _err := client.ModifyContextDBSecurityIpsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the configuration of a custom endpoint.
//
// Description:
//
// In PolarDB-X, in addition to the default primary endpoint and read-only endpoint, you can create custom endpoints to implement more flexible read/write splitting, load balancing, or business isolation strategies. The ModifyCustomEndpoint operation allows you to dynamically adjust the attributes of these custom endpoints without restarting the instance.
//
// @param request - ModifyCustomEndpointRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyCustomEndpointResponse
func (client *Client) ModifyCustomEndpointWithOptions(request *ModifyCustomEndpointRequest, runtime *dara.RuntimeOptions) (_result *ModifyCustomEndpointResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CustomEndpointId) {
		query["CustomEndpointId"] = request.CustomEndpointId
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.NodeAutoEnter) {
		query["NodeAutoEnter"] = request.NodeAutoEnter
	}

	if !dara.IsNil(request.NodeIds) {
		query["NodeIds"] = request.NodeIds
	}

	if !dara.IsNil(request.NodeRole) {
		query["NodeRole"] = request.NodeRole
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyCustomEndpoint"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyCustomEndpointResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the configuration of a custom endpoint.
//
// Description:
//
// In PolarDB-X, in addition to the default primary endpoint and read-only endpoint, you can create custom endpoints to implement more flexible read/write splitting, load balancing, or business isolation strategies. The ModifyCustomEndpoint operation allows you to dynamically adjust the attributes of these custom endpoints without restarting the instance.
//
// @param request - ModifyCustomEndpointRequest
//
// @return ModifyCustomEndpointResponse
func (client *Client) ModifyCustomEndpoint(request *ModifyCustomEndpointRequest) (_result *ModifyCustomEndpointResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyCustomEndpointResponse{}
	_body, _err := client.ModifyCustomEndpointWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the network configurations of a custom network endpoint, such as the subnet, security group, and public network access settings.
//
// Description:
//
// Deletes the custom endpoint of a specified database instance and disables access through the domain name.
//
// @param request - ModifyCustomEndpointNetRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyCustomEndpointNetResponse
func (client *Client) ModifyCustomEndpointNetWithOptions(request *ModifyCustomEndpointNetRequest, runtime *dara.RuntimeOptions) (_result *ModifyCustomEndpointNetResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConnPrefix) {
		query["ConnPrefix"] = request.ConnPrefix
	}

	if !dara.IsNil(request.CustomEndpointId) {
		query["CustomEndpointId"] = request.CustomEndpointId
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.Port) {
		query["Port"] = request.Port
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.VSwitchId) {
		query["VSwitchId"] = request.VSwitchId
	}

	if !dara.IsNil(request.VpcId) {
		query["VpcId"] = request.VpcId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyCustomEndpointNet"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyCustomEndpointNetResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the network configurations of a custom network endpoint, such as the subnet, security group, and public network access settings.
//
// Description:
//
// Deletes the custom endpoint of a specified database instance and disables access through the domain name.
//
// @param request - ModifyCustomEndpointNetRequest
//
// @return ModifyCustomEndpointNetResponse
func (client *Client) ModifyCustomEndpointNet(request *ModifyCustomEndpointNetRequest) (_result *ModifyCustomEndpointNetResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyCustomEndpointNetResponse{}
	_body, _err := client.ModifyCustomEndpointNetWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the specifications of an instance.
//
// @param request - ModifyDBInstanceClassRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDBInstanceClassResponse
func (client *Client) ModifyDBInstanceClassWithOptions(request *ModifyDBInstanceClassRequest, runtime *dara.RuntimeOptions) (_result *ModifyDBInstanceClassResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AlignStoragePrimaryAzone) {
		query["AlignStoragePrimaryAzone"] = request.AlignStoragePrimaryAzone
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CnClass) {
		query["CnClass"] = request.CnClass
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.DnClass) {
		query["DnClass"] = request.DnClass
	}

	if !dara.IsNil(request.DnStorageSpace) {
		query["DnStorageSpace"] = request.DnStorageSpace
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SpecifiedDNScale) {
		query["SpecifiedDNScale"] = request.SpecifiedDNScale
	}

	if !dara.IsNil(request.SpecifiedDNSpecMapJson) {
		query["SpecifiedDNSpecMapJson"] = request.SpecifiedDNSpecMapJson
	}

	if !dara.IsNil(request.StorageType) {
		query["StorageType"] = request.StorageType
	}

	if !dara.IsNil(request.SwitchTime) {
		query["SwitchTime"] = request.SwitchTime
	}

	if !dara.IsNil(request.SwitchTimeMode) {
		query["SwitchTimeMode"] = request.SwitchTimeMode
	}

	if !dara.IsNil(request.TargetDBInstanceClass) {
		query["TargetDBInstanceClass"] = request.TargetDBInstanceClass
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyDBInstanceClass"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyDBInstanceClassResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the specifications of an instance.
//
// @param request - ModifyDBInstanceClassRequest
//
// @return ModifyDBInstanceClassResponse
func (client *Client) ModifyDBInstanceClass(request *ModifyDBInstanceClassRequest) (_result *ModifyDBInstanceClassResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyDBInstanceClassResponse{}
	_body, _err := client.ModifyDBInstanceClassWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Calls the ModifyDBInstanceConfig operation to modify an instance configuration item.
//
// @param request - ModifyDBInstanceConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDBInstanceConfigResponse
func (client *Client) ModifyDBInstanceConfigWithOptions(request *ModifyDBInstanceConfigRequest, runtime *dara.RuntimeOptions) (_result *ModifyDBInstanceConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConfigName) {
		query["ConfigName"] = request.ConfigName
	}

	if !dara.IsNil(request.ConfigValue) {
		query["ConfigValue"] = request.ConfigValue
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyDBInstanceConfig"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyDBInstanceConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Calls the ModifyDBInstanceConfig operation to modify an instance configuration item.
//
// @param request - ModifyDBInstanceConfigRequest
//
// @return ModifyDBInstanceConfigResponse
func (client *Client) ModifyDBInstanceConfig(request *ModifyDBInstanceConfigRequest) (_result *ModifyDBInstanceConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyDBInstanceConfigResponse{}
	_body, _err := client.ModifyDBInstanceConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the connection string of an instance endpoint.
//
// @param request - ModifyDBInstanceConnectionStringRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDBInstanceConnectionStringResponse
func (client *Client) ModifyDBInstanceConnectionStringWithOptions(request *ModifyDBInstanceConnectionStringRequest, runtime *dara.RuntimeOptions) (_result *ModifyDBInstanceConnectionStringResponse, _err error) {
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

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.NewPort) {
		query["NewPort"] = request.NewPort
	}

	if !dara.IsNil(request.NewPrefix) {
		query["NewPrefix"] = request.NewPrefix
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyDBInstanceConnectionString"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyDBInstanceConnectionStringResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the connection string of an instance endpoint.
//
// @param request - ModifyDBInstanceConnectionStringRequest
//
// @return ModifyDBInstanceConnectionStringResponse
func (client *Client) ModifyDBInstanceConnectionString(request *ModifyDBInstanceConnectionStringRequest) (_result *ModifyDBInstanceConnectionStringResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyDBInstanceConnectionStringResponse{}
	_body, _err := client.ModifyDBInstanceConnectionStringWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Calls the ModifyDBInstanceDescription operation to modify the description of an instance.
//
// @param request - ModifyDBInstanceDescriptionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDBInstanceDescriptionResponse
func (client *Client) ModifyDBInstanceDescriptionWithOptions(request *ModifyDBInstanceDescriptionRequest, runtime *dara.RuntimeOptions) (_result *ModifyDBInstanceDescriptionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceDescription) {
		query["DBInstanceDescription"] = request.DBInstanceDescription
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyDBInstanceDescription"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyDBInstanceDescriptionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Calls the ModifyDBInstanceDescription operation to modify the description of an instance.
//
// @param request - ModifyDBInstanceDescriptionRequest
//
// @return ModifyDBInstanceDescriptionResponse
func (client *Client) ModifyDBInstanceDescription(request *ModifyDBInstanceDescriptionRequest) (_result *ModifyDBInstanceDescriptionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyDBInstanceDescriptionResponse{}
	_body, _err := client.ModifyDBInstanceDescriptionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the maintenance window of an instance.
//
// Description:
//
// ***
//
// @param request - ModifyDBInstanceMaintainTimeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDBInstanceMaintainTimeResponse
func (client *Client) ModifyDBInstanceMaintainTimeWithOptions(request *ModifyDBInstanceMaintainTimeRequest, runtime *dara.RuntimeOptions) (_result *ModifyDBInstanceMaintainTimeResponse, _err error) {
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

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.MaintainTime) {
		query["MaintainTime"] = request.MaintainTime
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyDBInstanceMaintainTime"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyDBInstanceMaintainTimeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the maintenance window of an instance.
//
// Description:
//
// ***
//
// @param request - ModifyDBInstanceMaintainTimeRequest
//
// @return ModifyDBInstanceMaintainTimeResponse
func (client *Client) ModifyDBInstanceMaintainTime(request *ModifyDBInstanceMaintainTimeRequest) (_result *ModifyDBInstanceMaintainTimeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyDBInstanceMaintainTimeResponse{}
	_body, _err := client.ModifyDBInstanceMaintainTimeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the virtual IP address or network properties of a database instance. This operation supports changing the internal IP address, adjusting the subnet, and migrating across zones.
//
// Description:
//
// ***
//
// @param request - ModifyDBInstanceVipRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDBInstanceVipResponse
func (client *Client) ModifyDBInstanceVipWithOptions(request *ModifyDBInstanceVipRequest, runtime *dara.RuntimeOptions) (_result *ModifyDBInstanceVipResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.InstanceClusterName) {
		query["InstanceClusterName"] = request.InstanceClusterName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.VSwitchId) {
		query["VSwitchId"] = request.VSwitchId
	}

	if !dara.IsNil(request.VpcId) {
		query["VpcId"] = request.VpcId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyDBInstanceVip"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyDBInstanceVipResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the virtual IP address or network properties of a database instance. This operation supports changing the internal IP address, adjusting the subnet, and migrating across zones.
//
// Description:
//
// ***
//
// @param request - ModifyDBInstanceVipRequest
//
// @return ModifyDBInstanceVipResponse
func (client *Client) ModifyDBInstanceVip(request *ModifyDBInstanceVipRequest) (_result *ModifyDBInstanceVipResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyDBInstanceVipResponse{}
	_body, _err := client.ModifyDBInstanceVipWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the description of a database.
//
// @param request - ModifyDatabaseDescriptionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDatabaseDescriptionResponse
func (client *Client) ModifyDatabaseDescriptionWithOptions(request *ModifyDatabaseDescriptionRequest, runtime *dara.RuntimeOptions) (_result *ModifyDatabaseDescriptionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.DbDescription) {
		query["DbDescription"] = request.DbDescription
	}

	if !dara.IsNil(request.DbName) {
		query["DbName"] = request.DbName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyDatabaseDescription"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyDatabaseDescriptionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the description of a database.
//
// @param request - ModifyDatabaseDescriptionRequest
//
// @return ModifyDatabaseDescriptionResponse
func (client *Client) ModifyDatabaseDescription(request *ModifyDatabaseDescriptionRequest) (_result *ModifyDatabaseDescriptionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyDatabaseDescriptionResponse{}
	_body, _err := client.ModifyDatabaseDescriptionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the configuration or migration parameters of a database engine migration task, such as the source database, destination database, migration objects, or migration mode.
//
// Description:
//
// ***
//
// @param request - ModifyEngineMigrationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyEngineMigrationResponse
func (client *Client) ModifyEngineMigrationWithOptions(request *ModifyEngineMigrationRequest, runtime *dara.RuntimeOptions) (_result *ModifyEngineMigrationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConnectionStrings) {
		query["ConnectionStrings"] = request.ConnectionStrings
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.NewMasterDBInstanceName) {
		query["NewMasterDBInstanceName"] = request.NewMasterDBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SourceDBInstanceName) {
		query["SourceDBInstanceName"] = request.SourceDBInstanceName
	}

	if !dara.IsNil(request.SwapConnectionString) {
		query["SwapConnectionString"] = request.SwapConnectionString
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyEngineMigration"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyEngineMigrationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the configuration or migration parameters of a database engine migration task, such as the source database, destination database, migration objects, or migration mode.
//
// Description:
//
// ***
//
// @param request - ModifyEngineMigrationRequest
//
// @return ModifyEngineMigrationResponse
func (client *Client) ModifyEngineMigration(request *ModifyEngineMigrationRequest) (_result *ModifyEngineMigrationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyEngineMigrationResponse{}
	_body, _err := client.ModifyEngineMigrationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the memory engine whitelist.
//
// Description:
//
// ***
//
// @param request - ModifyMem0SecurityIpsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyMem0SecurityIpsResponse
func (client *Client) ModifyMem0SecurityIpsWithOptions(request *ModifyMem0SecurityIpsRequest, runtime *dara.RuntimeOptions) (_result *ModifyMem0SecurityIpsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.GroupName) {
		query["GroupName"] = request.GroupName
	}

	if !dara.IsNil(request.ModifyMode) {
		query["ModifyMode"] = request.ModifyMode
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SecurityIPList) {
		query["SecurityIPList"] = request.SecurityIPList
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyMem0SecurityIps"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyMem0SecurityIpsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the memory engine whitelist.
//
// Description:
//
// ***
//
// @param request - ModifyMem0SecurityIpsRequest
//
// @return ModifyMem0SecurityIpsResponse
func (client *Client) ModifyMem0SecurityIps(request *ModifyMem0SecurityIpsRequest) (_result *ModifyMem0SecurityIpsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyMem0SecurityIpsResponse{}
	_body, _err := client.ModifyMem0SecurityIpsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Switches the access protocol (HTTP/HTTPS) for PolarDB-X Search.
//
// Description:
//
// ***
//
// @param request - ModifyOpenSearchAccessProtocolRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyOpenSearchAccessProtocolResponse
func (client *Client) ModifyOpenSearchAccessProtocolWithOptions(request *ModifyOpenSearchAccessProtocolRequest, runtime *dara.RuntimeOptions) (_result *ModifyOpenSearchAccessProtocolResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.Protocol) {
		query["Protocol"] = request.Protocol
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyOpenSearchAccessProtocol"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyOpenSearchAccessProtocolResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Switches the access protocol (HTTP/HTTPS) for PolarDB-X Search.
//
// Description:
//
// ***
//
// @param request - ModifyOpenSearchAccessProtocolRequest
//
// @return ModifyOpenSearchAccessProtocolResponse
func (client *Client) ModifyOpenSearchAccessProtocol(request *ModifyOpenSearchAccessProtocolRequest) (_result *ModifyOpenSearchAccessProtocolResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyOpenSearchAccessProtocolResponse{}
	_body, _err := client.ModifyOpenSearchAccessProtocolWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the specifications of a PolarDB-X Search instance.
//
// Description:
//
// ***
//
// @param request - ModifyOpenSearchClassRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyOpenSearchClassResponse
func (client *Client) ModifyOpenSearchClassWithOptions(request *ModifyOpenSearchClassRequest, runtime *dara.RuntimeOptions) (_result *ModifyOpenSearchClassResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceDiskSize) {
		query["DBInstanceDiskSize"] = request.DBInstanceDiskSize
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SearchClassCode) {
		query["SearchClassCode"] = request.SearchClassCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyOpenSearchClass"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyOpenSearchClassResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the specifications of a PolarDB-X Search instance.
//
// Description:
//
// ***
//
// @param request - ModifyOpenSearchClassRequest
//
// @return ModifyOpenSearchClassResponse
func (client *Client) ModifyOpenSearchClass(request *ModifyOpenSearchClassRequest) (_result *ModifyOpenSearchClassResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyOpenSearchClassResponse{}
	_body, _err := client.ModifyOpenSearchClassWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies a PolarDB-X Search whitelist group.
//
// Description:
//
// ***
//
// @param request - ModifyOpenSearchWhitelistGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyOpenSearchWhitelistGroupResponse
func (client *Client) ModifyOpenSearchWhitelistGroupWithOptions(request *ModifyOpenSearchWhitelistGroupRequest, runtime *dara.RuntimeOptions) (_result *ModifyOpenSearchWhitelistGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.GroupId) {
		query["GroupId"] = request.GroupId
	}

	if !dara.IsNil(request.IPs) {
		query["IPs"] = request.IPs
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Remark) {
		query["Remark"] = request.Remark
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyOpenSearchWhitelistGroup"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyOpenSearchWhitelistGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies a PolarDB-X Search whitelist group.
//
// Description:
//
// ***
//
// @param request - ModifyOpenSearchWhitelistGroupRequest
//
// @return ModifyOpenSearchWhitelistGroupResponse
func (client *Client) ModifyOpenSearchWhitelistGroup(request *ModifyOpenSearchWhitelistGroupRequest) (_result *ModifyOpenSearchWhitelistGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyOpenSearchWhitelistGroupResponse{}
	_body, _err := client.ModifyOpenSearchWhitelistGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the parameters of an instance, including the compute and storage layer parameters.
//
// @param request - ModifyParameterRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyParameterResponse
func (client *Client) ModifyParameterWithOptions(request *ModifyParameterRequest, runtime *dara.RuntimeOptions) (_result *ModifyParameterResponse, _err error) {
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

	if !dara.IsNil(request.DBInstanceId) {
		query["DBInstanceId"] = request.DBInstanceId
	}

	if !dara.IsNil(request.ParamLevel) {
		query["ParamLevel"] = request.ParamLevel
	}

	if !dara.IsNil(request.ParameterGroupId) {
		query["ParameterGroupId"] = request.ParameterGroupId
	}

	if !dara.IsNil(request.Parameters) {
		query["Parameters"] = request.Parameters
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyParameter"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyParameterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the parameters of an instance, including the compute and storage layer parameters.
//
// @param request - ModifyParameterRequest
//
// @return ModifyParameterResponse
func (client *Client) ModifyParameter(request *ModifyParameterRequest) (_result *ModifyParameterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyParameterResponse{}
	_body, _err := client.ModifyParameterWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the whitelist for the Agent file service.
//
// Description:
//
// Modifies the whitelist for the Agent file service.
//
// @param request - ModifyPxfsSecurityIpsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyPxfsSecurityIpsResponse
func (client *Client) ModifyPxfsSecurityIpsWithOptions(request *ModifyPxfsSecurityIpsRequest, runtime *dara.RuntimeOptions) (_result *ModifyPxfsSecurityIpsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.GroupName) {
		query["GroupName"] = request.GroupName
	}

	if !dara.IsNil(request.ModifyMode) {
		query["ModifyMode"] = request.ModifyMode
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SecurityIPList) {
		query["SecurityIPList"] = request.SecurityIPList
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyPxfsSecurityIps"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyPxfsSecurityIpsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the whitelist for the Agent file service.
//
// Description:
//
// Modifies the whitelist for the Agent file service.
//
// @param request - ModifyPxfsSecurityIpsRequest
//
// @return ModifyPxfsSecurityIpsResponse
func (client *Client) ModifyPxfsSecurityIps(request *ModifyPxfsSecurityIpsRequest) (_result *ModifyPxfsSecurityIpsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyPxfsSecurityIpsResponse{}
	_body, _err := client.ModifyPxfsSecurityIpsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adjusts the quotas of a PXFS tenant.
//
// Description:
//
// Adjusts the storage capacity quota, file count quota, maximum request rate, and maximum write bandwidth of a specified PXFS tenant. Parameters that are not passed remain unchanged.
//
// @param request - ModifyPxfsTenantQuotaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyPxfsTenantQuotaResponse
func (client *Client) ModifyPxfsTenantQuotaWithOptions(request *ModifyPxfsTenantQuotaRequest, runtime *dara.RuntimeOptions) (_result *ModifyPxfsTenantQuotaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.QuotaBytes) {
		query["QuotaBytes"] = request.QuotaBytes
	}

	if !dara.IsNil(request.QuotaFiles) {
		query["QuotaFiles"] = request.QuotaFiles
	}

	if !dara.IsNil(request.RateLimitRps) {
		query["RateLimitRps"] = request.RateLimitRps
	}

	if !dara.IsNil(request.RateLimitWbps) {
		query["RateLimitWbps"] = request.RateLimitWbps
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TenantId) {
		query["TenantId"] = request.TenantId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyPxfsTenantQuota"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyPxfsTenantQuotaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adjusts the quotas of a PXFS tenant.
//
// Description:
//
// Adjusts the storage capacity quota, file count quota, maximum request rate, and maximum write bandwidth of a specified PXFS tenant. Parameters that are not passed remain unchanged.
//
// @param request - ModifyPxfsTenantQuotaRequest
//
// @return ModifyPxfsTenantQuotaResponse
func (client *Client) ModifyPxfsTenantQuota(request *ModifyPxfsTenantQuotaRequest) (_result *ModifyPxfsTenantQuotaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyPxfsTenantQuotaResponse{}
	_body, _err := client.ModifyPxfsTenantQuotaWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the whitelist of a PXFuse node.
//
// Description:
//
// ***
//
// @param request - ModifyPxfuseSecurityIpsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyPxfuseSecurityIpsResponse
func (client *Client) ModifyPxfuseSecurityIpsWithOptions(request *ModifyPxfuseSecurityIpsRequest, runtime *dara.RuntimeOptions) (_result *ModifyPxfuseSecurityIpsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.GroupName) {
		query["GroupName"] = request.GroupName
	}

	if !dara.IsNil(request.ModifyMode) {
		query["ModifyMode"] = request.ModifyMode
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SecurityIPList) {
		query["SecurityIPList"] = request.SecurityIPList
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyPxfuseSecurityIps"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyPxfuseSecurityIpsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the whitelist of a PXFuse node.
//
// Description:
//
// ***
//
// @param request - ModifyPxfuseSecurityIpsRequest
//
// @return ModifyPxfuseSecurityIpsResponse
func (client *Client) ModifyPxfuseSecurityIps(request *ModifyPxfuseSecurityIpsRequest) (_result *ModifyPxfuseSecurityIpsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyPxfuseSecurityIpsResponse{}
	_body, _err := client.ModifyPxfuseSecurityIpsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Calls the ModifySecurityIps operation to modify the whitelist of an instance.
//
// @param request - ModifySecurityIpsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifySecurityIpsResponse
func (client *Client) ModifySecurityIpsWithOptions(request *ModifySecurityIpsRequest, runtime *dara.RuntimeOptions) (_result *ModifySecurityIpsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.GroupName) {
		query["GroupName"] = request.GroupName
	}

	if !dara.IsNil(request.ModifyMode) {
		query["ModifyMode"] = request.ModifyMode
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SecurityIPList) {
		query["SecurityIPList"] = request.SecurityIPList
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifySecurityIps"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifySecurityIpsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Calls the ModifySecurityIps operation to modify the whitelist of an instance.
//
// @param request - ModifySecurityIpsRequest
//
// @return ModifySecurityIpsResponse
func (client *Client) ModifySecurityIps(request *ModifySecurityIpsRequest) (_result *ModifySecurityIpsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifySecurityIpsResponse{}
	_body, _err := client.ModifySecurityIpsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the password for the Supabase dashboard.
//
// Description:
//
// ***
//
// @param request - ModifySupabaseDashboardPasswordRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifySupabaseDashboardPasswordResponse
func (client *Client) ModifySupabaseDashboardPasswordWithOptions(request *ModifySupabaseDashboardPasswordRequest, runtime *dara.RuntimeOptions) (_result *ModifySupabaseDashboardPasswordResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.NewPassword) {
		query["NewPassword"] = request.NewPassword
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifySupabaseDashboardPassword"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifySupabaseDashboardPasswordResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the password for the Supabase dashboard.
//
// Description:
//
// ***
//
// @param request - ModifySupabaseDashboardPasswordRequest
//
// @return ModifySupabaseDashboardPasswordResponse
func (client *Client) ModifySupabaseDashboardPassword(request *ModifySupabaseDashboardPasswordRequest) (_result *ModifySupabaseDashboardPasswordResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifySupabaseDashboardPasswordResponse{}
	_body, _err := client.ModifySupabaseDashboardPasswordWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the Supabase IP whitelist.
//
// Description:
//
// ***
//
// @param request - ModifySupabaseSecurityIPListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifySupabaseSecurityIPListResponse
func (client *Client) ModifySupabaseSecurityIPListWithOptions(request *ModifySupabaseSecurityIPListRequest, runtime *dara.RuntimeOptions) (_result *ModifySupabaseSecurityIPListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.GroupName) {
		query["GroupName"] = request.GroupName
	}

	if !dara.IsNil(request.ModifyMode) {
		query["ModifyMode"] = request.ModifyMode
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SecurityIPList) {
		query["SecurityIPList"] = request.SecurityIPList
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifySupabaseSecurityIPList"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifySupabaseSecurityIPListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the Supabase IP whitelist.
//
// Description:
//
// ***
//
// @param request - ModifySupabaseSecurityIPListRequest
//
// @return ModifySupabaseSecurityIPListResponse
func (client *Client) ModifySupabaseSecurityIPList(request *ModifySupabaseSecurityIPListRequest) (_result *ModifySupabaseSecurityIPListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifySupabaseSecurityIPListResponse{}
	_body, _err := client.ModifySupabaseSecurityIPListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a pre-check and feasibility assessment on a recovery task before executing SQL flashback recovery.
//
// @param request - PreCheckSqlFlashbackTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return PreCheckSqlFlashbackTaskResponse
func (client *Client) PreCheckSqlFlashbackTaskWithOptions(request *PreCheckSqlFlashbackTaskRequest, runtime *dara.RuntimeOptions) (_result *PreCheckSqlFlashbackTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DbName) {
		query["DbName"] = request.DbName
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.PolardbxInstanceId) {
		query["PolardbxInstanceId"] = request.PolardbxInstanceId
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
		Action:      dara.String("PreCheckSqlFlashbackTask"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &PreCheckSqlFlashbackTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a pre-check and feasibility assessment on a recovery task before executing SQL flashback recovery.
//
// @param request - PreCheckSqlFlashbackTaskRequest
//
// @return PreCheckSqlFlashbackTaskResponse
func (client *Client) PreCheckSqlFlashbackTask(request *PreCheckSqlFlashbackTaskRequest) (_result *PreCheckSqlFlashbackTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &PreCheckSqlFlashbackTaskResponse{}
	_body, _err := client.PreCheckSqlFlashbackTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries column store audit logs.
//
// Description:
//
// ***
//
// @param request - QueryColumnarLogRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryColumnarLogResponse
func (client *Client) QueryColumnarLogWithOptions(request *QueryColumnarLogRequest, runtime *dara.RuntimeOptions) (_result *QueryColumnarLogResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.MaxResultRows) {
		query["MaxResultRows"] = request.MaxResultRows
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SQL) {
		query["SQL"] = request.SQL
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryColumnarLog"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryColumnarLogResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries column store audit logs.
//
// Description:
//
// ***
//
// @param request - QueryColumnarLogRequest
//
// @return QueryColumnarLogResponse
func (client *Client) QueryColumnarLog(request *QueryColumnarLogRequest) (_result *QueryColumnarLogResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryColumnarLogResponse{}
	_body, _err := client.QueryColumnarLogWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Streams the complete column store audit logs.
//
// Description:
//
// ***
//
// @param request - QueryColumnarLogSSERequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryColumnarLogSSEResponse
func (client *Client) QueryColumnarLogSSEWithSSE(request *QueryColumnarLogSSERequest, runtime *dara.RuntimeOptions, _yield chan *QueryColumnarLogSSEResponse, _yieldErr chan error) {
	defer close(_yield)
	client.queryColumnarLogSSEWithSSE_opYieldFunc(_yield, _yieldErr, request, runtime)
	return
}

// Summary:
//
// Streams the complete column store audit logs.
//
// Description:
//
// ***
//
// @param request - QueryColumnarLogSSERequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryColumnarLogSSEResponse
func (client *Client) QueryColumnarLogSSEWithOptions(request *QueryColumnarLogSSERequest, runtime *dara.RuntimeOptions) (_result *QueryColumnarLogSSEResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.MaxResultRows) {
		query["MaxResultRows"] = request.MaxResultRows
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SQL) {
		query["SQL"] = request.SQL
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryColumnarLogSSE"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryColumnarLogSSEResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Streams the complete column store audit logs.
//
// Description:
//
// ***
//
// @param request - QueryColumnarLogSSERequest
//
// @return QueryColumnarLogSSEResponse
func (client *Client) QueryColumnarLogSSE(request *QueryColumnarLogSSERequest) (_result *QueryColumnarLogSSEResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryColumnarLogSSEResponse{}
	_body, _err := client.QueryColumnarLogSSEWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the database and table definitions, sessions, transactions, locks, and running status of a PolarDB-X instance based on the query type, and returns the results for the specified page.
//
// Description:
//
// Specify the target instance and `Key`. The API operation executes the corresponding read-only SHOW query based on the `Key`. To specify a database or table, pass the original name, and the API operation constructs the query. If you call this operation as a RAM user, you must have the `polardbx:QueryShow` permission on the target instance.
//
// For Enterprise Edition, compute nodes are queried. For Standard Edition, the primary storage node is queried. Available query types, `Full` parameter support, and returned columns vary based on the version and kernel capabilities. If the target instance cannot execute the selected query, the API operation may return `UnsupportedCapability`.
//
// Each pagination request triggers a new query. Real-time data such as sessions, locks, and transactions may change between calls. If a single query returns more than 5,000 rows or a single page exceeds 60 KiB, `MetaQueryResultExceeded` is returned. If a single page is too large, reduce `PageSize`.
//
// The following table lists the default SQL statements executed. `{db}` and `{table}` are derived from `DatabaseName` and `TableName`, respectively. Queries that require a database name but do not specify it in the SQL statement are executed in the specified database. If `Full=true` is specified, the API operation uses `SHOW FULL`, and support is determined by the target kernel. `?` represents the bound variable name.
//
// | Key | Query content | Name parameters | Corresponding SQL |
//
// | --- | --- | --- | --- |
//
// | `DATABASES` | Database list | None | `SHOW DATABASES` |
//
// | `CREATE_DATABASE` | Database definition | Database name | “ SHOW CREATE DATABASE `{db}` “ |
//
// | `CREATE_TABLE` | Table definition | Database name, table name | “ SHOW CREATE TABLE `{db}`.`{table}` “ |
//
// | `TABLES` | List of tables and views in the database | Database name | “ SHOW TABLES FROM `{db}` “ |
//
// | `BROADCASTS` | Broadcast table list | Database name | `SHOW BROADCASTS` |
//
// | `TABLEGROUP` | Table group information | Database name | `SHOW TABLEGROUP` |
//
// | `TOPOLOGY` | Physical topology of the table | Database name, table name | “ SHOW TOPOLOGY FROM `{db}`.`{table}` “ |
//
// | `TABLE_INFO` | Detailed information of the table | Database name, table name | “ SHOW TABLE INFO `{db}`.`{table}` “ |
//
// | `STORAGE` | Storage node information | None | `SHOW STORAGE` |
//
// | `DS` | Data source information | None | `SHOW DS` |
//
// | `PROCESSLIST` | Sessions and executing statements | None | `SHOW PROCESSLIST` |
//
// | `PHYSICAL_PROCESSLIST` | Sessions on physical storage nodes | None | `SHOW PHYSICAL_PROCESSLIST` |
//
// | `TRANS` | Active transactions | Database name | `SHOW TRANS` |
//
// | `COLUMNAR_TRANS` | Column store transactions | Database name | `SHOW COLUMNAR TRANS` |
//
// | `LOCAL_DEADLOCKS` | Local deadlocks | None | `SHOW LOCAL DEADLOCKS` |
//
// | `GLOBAL_DEADLOCKS` | Global deadlocks | None | `SHOW GLOBAL DEADLOCKS` |
//
// | `METADATA_LOCK` | Metadata locks of the table | Database name, table name | “ SHOW METADATA LOCK `{db}`.`{table}` “ |
//
// | `VARIABLES` | Global variables | Variable name | `SHOW GLOBAL VARIABLES`. If `VariableName` is specified, `SHOW GLOBAL VARIABLES WHERE Variable_name = ?` is executed. |
//
// | `STATS` | Instance running statistics | None | `SHOW STATS` |
//
// | `DDL` | DDL job list | Database name | `SHOW DDL` |
//
// | `DDL_RESULT` | DDL job execution results | Database name | `SHOW DDL RESULT` |
//
// | `DDL_STATUS` | DDL job execution status | Database name | `SHOW DDL STATUS` |
//
// | `CCL_RULES` | Concurrency control rules | None | `SHOW CCL_RULES` |
//
// | `SEQUENCES` | Sequence list | Database name | `SHOW SEQUENCES` |
//
// @param request - QueryShowRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryShowResponse
func (client *Client) QueryShowWithOptions(request *QueryShowRequest, runtime *dara.RuntimeOptions) (_result *QueryShowResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceId) {
		query["DBInstanceId"] = request.DBInstanceId
	}

	if !dara.IsNil(request.DatabaseName) {
		query["DatabaseName"] = request.DatabaseName
	}

	if !dara.IsNil(request.Full) {
		query["Full"] = request.Full
	}

	if !dara.IsNil(request.Key) {
		query["Key"] = request.Key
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

	if !dara.IsNil(request.TableName) {
		query["TableName"] = request.TableName
	}

	if !dara.IsNil(request.VariableName) {
		query["VariableName"] = request.VariableName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryShow"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryShowResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the database and table definitions, sessions, transactions, locks, and running status of a PolarDB-X instance based on the query type, and returns the results for the specified page.
//
// Description:
//
// Specify the target instance and `Key`. The API operation executes the corresponding read-only SHOW query based on the `Key`. To specify a database or table, pass the original name, and the API operation constructs the query. If you call this operation as a RAM user, you must have the `polardbx:QueryShow` permission on the target instance.
//
// For Enterprise Edition, compute nodes are queried. For Standard Edition, the primary storage node is queried. Available query types, `Full` parameter support, and returned columns vary based on the version and kernel capabilities. If the target instance cannot execute the selected query, the API operation may return `UnsupportedCapability`.
//
// Each pagination request triggers a new query. Real-time data such as sessions, locks, and transactions may change between calls. If a single query returns more than 5,000 rows or a single page exceeds 60 KiB, `MetaQueryResultExceeded` is returned. If a single page is too large, reduce `PageSize`.
//
// The following table lists the default SQL statements executed. `{db}` and `{table}` are derived from `DatabaseName` and `TableName`, respectively. Queries that require a database name but do not specify it in the SQL statement are executed in the specified database. If `Full=true` is specified, the API operation uses `SHOW FULL`, and support is determined by the target kernel. `?` represents the bound variable name.
//
// | Key | Query content | Name parameters | Corresponding SQL |
//
// | --- | --- | --- | --- |
//
// | `DATABASES` | Database list | None | `SHOW DATABASES` |
//
// | `CREATE_DATABASE` | Database definition | Database name | “ SHOW CREATE DATABASE `{db}` “ |
//
// | `CREATE_TABLE` | Table definition | Database name, table name | “ SHOW CREATE TABLE `{db}`.`{table}` “ |
//
// | `TABLES` | List of tables and views in the database | Database name | “ SHOW TABLES FROM `{db}` “ |
//
// | `BROADCASTS` | Broadcast table list | Database name | `SHOW BROADCASTS` |
//
// | `TABLEGROUP` | Table group information | Database name | `SHOW TABLEGROUP` |
//
// | `TOPOLOGY` | Physical topology of the table | Database name, table name | “ SHOW TOPOLOGY FROM `{db}`.`{table}` “ |
//
// | `TABLE_INFO` | Detailed information of the table | Database name, table name | “ SHOW TABLE INFO `{db}`.`{table}` “ |
//
// | `STORAGE` | Storage node information | None | `SHOW STORAGE` |
//
// | `DS` | Data source information | None | `SHOW DS` |
//
// | `PROCESSLIST` | Sessions and executing statements | None | `SHOW PROCESSLIST` |
//
// | `PHYSICAL_PROCESSLIST` | Sessions on physical storage nodes | None | `SHOW PHYSICAL_PROCESSLIST` |
//
// | `TRANS` | Active transactions | Database name | `SHOW TRANS` |
//
// | `COLUMNAR_TRANS` | Column store transactions | Database name | `SHOW COLUMNAR TRANS` |
//
// | `LOCAL_DEADLOCKS` | Local deadlocks | None | `SHOW LOCAL DEADLOCKS` |
//
// | `GLOBAL_DEADLOCKS` | Global deadlocks | None | `SHOW GLOBAL DEADLOCKS` |
//
// | `METADATA_LOCK` | Metadata locks of the table | Database name, table name | “ SHOW METADATA LOCK `{db}`.`{table}` “ |
//
// | `VARIABLES` | Global variables | Variable name | `SHOW GLOBAL VARIABLES`. If `VariableName` is specified, `SHOW GLOBAL VARIABLES WHERE Variable_name = ?` is executed. |
//
// | `STATS` | Instance running statistics | None | `SHOW STATS` |
//
// | `DDL` | DDL job list | Database name | `SHOW DDL` |
//
// | `DDL_RESULT` | DDL job execution results | Database name | `SHOW DDL RESULT` |
//
// | `DDL_STATUS` | DDL job execution status | Database name | `SHOW DDL STATUS` |
//
// | `CCL_RULES` | Concurrency control rules | None | `SHOW CCL_RULES` |
//
// | `SEQUENCES` | Sequence list | Database name | `SHOW SEQUENCES` |
//
// @param request - QueryShowRequest
//
// @return QueryShowResponse
func (client *Client) QueryShow(request *QueryShowRequest) (_result *QueryShowResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryShowResponse{}
	_body, _err := client.QueryShowWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Refreshes the metadata of an import task.
//
// @param request - RefreshImportMetaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RefreshImportMetaResponse
func (client *Client) RefreshImportMetaWithOptions(request *RefreshImportMetaRequest, runtime *dara.RuntimeOptions) (_result *RefreshImportMetaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SlinkTaskId) {
		query["SlinkTaskId"] = request.SlinkTaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RefreshImportMeta"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RefreshImportMetaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Refreshes the metadata of an import task.
//
// @param request - RefreshImportMetaRequest
//
// @return RefreshImportMetaResponse
func (client *Client) RefreshImportMeta(request *RefreshImportMetaRequest) (_result *RefreshImportMetaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RefreshImportMetaResponse{}
	_body, _err := client.RefreshImportMetaWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Calls the ReleaseColdDataVolume operation.
//
// @param request - ReleaseColdDataVolumeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReleaseColdDataVolumeResponse
func (client *Client) ReleaseColdDataVolumeWithOptions(request *ReleaseColdDataVolumeRequest, runtime *dara.RuntimeOptions) (_result *ReleaseColdDataVolumeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReleaseColdDataVolume"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ReleaseColdDataVolumeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Calls the ReleaseColdDataVolume operation.
//
// @param request - ReleaseColdDataVolumeRequest
//
// @return ReleaseColdDataVolumeResponse
func (client *Client) ReleaseColdDataVolume(request *ReleaseColdDataVolumeRequest) (_result *ReleaseColdDataVolumeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ReleaseColdDataVolumeResponse{}
	_body, _err := client.ReleaseColdDataVolumeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Closes the public network connection of a specified physical ReplicaSet for the context service.
//
// Description:
//
// This operation verifies that no active connections exist before a rollback task to ensure operational security.
//
// @param request - ReleaseContext0PublicConnectionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReleaseContext0PublicConnectionResponse
func (client *Client) ReleaseContext0PublicConnectionWithOptions(request *ReleaseContext0PublicConnectionRequest, runtime *dara.RuntimeOptions) (_result *ReleaseContext0PublicConnectionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CurrentConnectionString) {
		query["CurrentConnectionString"] = request.CurrentConnectionString
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.NodeType) {
		query["NodeType"] = request.NodeType
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReleaseContext0PublicConnection"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ReleaseContext0PublicConnectionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Closes the public network connection of a specified physical ReplicaSet for the context service.
//
// Description:
//
// This operation verifies that no active connections exist before a rollback task to ensure operational security.
//
// @param request - ReleaseContext0PublicConnectionRequest
//
// @return ReleaseContext0PublicConnectionResponse
func (client *Client) ReleaseContext0PublicConnection(request *ReleaseContext0PublicConnectionRequest) (_result *ReleaseContext0PublicConnectionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ReleaseContext0PublicConnectionResponse{}
	_body, _err := client.ReleaseContext0PublicConnectionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Closes the public network connection for the ContextDB-X service ReplicaSet.
//
// Description:
//
// This API operation verifies that no active connections exist before a rollback task to ensure operational security.
//
// @param request - ReleaseContextDBPublicConnectionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReleaseContextDBPublicConnectionResponse
func (client *Client) ReleaseContextDBPublicConnectionWithOptions(request *ReleaseContextDBPublicConnectionRequest, runtime *dara.RuntimeOptions) (_result *ReleaseContextDBPublicConnectionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CurrentConnectionString) {
		query["CurrentConnectionString"] = request.CurrentConnectionString
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.NodeType) {
		query["NodeType"] = request.NodeType
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReleaseContextDBPublicConnection"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ReleaseContextDBPublicConnectionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Closes the public network connection for the ContextDB-X service ReplicaSet.
//
// Description:
//
// This API operation verifies that no active connections exist before a rollback task to ensure operational security.
//
// @param request - ReleaseContextDBPublicConnectionRequest
//
// @return ReleaseContextDBPublicConnectionResponse
func (client *Client) ReleaseContextDBPublicConnection(request *ReleaseContextDBPublicConnectionRequest) (_result *ReleaseContextDBPublicConnectionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ReleaseContextDBPublicConnectionResponse{}
	_body, _err := client.ReleaseContextDBPublicConnectionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Releases the public network connection of an instance.
//
// @param request - ReleaseInstancePublicConnectionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReleaseInstancePublicConnectionResponse
func (client *Client) ReleaseInstancePublicConnectionWithOptions(request *ReleaseInstancePublicConnectionRequest, runtime *dara.RuntimeOptions) (_result *ReleaseInstancePublicConnectionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CurrentConnectionString) {
		query["CurrentConnectionString"] = request.CurrentConnectionString
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReleaseInstancePublicConnection"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ReleaseInstancePublicConnectionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Releases the public network connection of an instance.
//
// @param request - ReleaseInstancePublicConnectionRequest
//
// @return ReleaseInstancePublicConnectionResponse
func (client *Client) ReleaseInstancePublicConnection(request *ReleaseInstancePublicConnectionRequest) (_result *ReleaseInstancePublicConnectionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ReleaseInstancePublicConnectionResponse{}
	_body, _err := client.ReleaseInstancePublicConnectionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Releases the public domain name for a Mem0 instance.
//
// Description:
//
// This operation verifies that no active connections exist before a rollback task to ensure operational security.
//
// @param request - ReleaseMem0PublicConnectionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReleaseMem0PublicConnectionResponse
func (client *Client) ReleaseMem0PublicConnectionWithOptions(request *ReleaseMem0PublicConnectionRequest, runtime *dara.RuntimeOptions) (_result *ReleaseMem0PublicConnectionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CurrentConnectionString) {
		query["CurrentConnectionString"] = request.CurrentConnectionString
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReleaseMem0PublicConnection"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ReleaseMem0PublicConnectionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Releases the public domain name for a Mem0 instance.
//
// Description:
//
// This operation verifies that no active connections exist before a rollback task to ensure operational security.
//
// @param request - ReleaseMem0PublicConnectionRequest
//
// @return ReleaseMem0PublicConnectionResponse
func (client *Client) ReleaseMem0PublicConnection(request *ReleaseMem0PublicConnectionRequest) (_result *ReleaseMem0PublicConnectionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ReleaseMem0PublicConnectionResponse{}
	_body, _err := client.ReleaseMem0PublicConnectionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables the public network connection for the Agent file service.
//
// Description:
//
// Disables the public network connection for the Agent file service.
//
// @param request - ReleasePxfsPublicConnectionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReleasePxfsPublicConnectionResponse
func (client *Client) ReleasePxfsPublicConnectionWithOptions(request *ReleasePxfsPublicConnectionRequest, runtime *dara.RuntimeOptions) (_result *ReleasePxfsPublicConnectionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReleasePxfsPublicConnection"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ReleasePxfsPublicConnectionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables the public network connection for the Agent file service.
//
// Description:
//
// Disables the public network connection for the Agent file service.
//
// @param request - ReleasePxfsPublicConnectionRequest
//
// @return ReleasePxfsPublicConnectionResponse
func (client *Client) ReleasePxfsPublicConnection(request *ReleasePxfsPublicConnectionRequest) (_result *ReleasePxfsPublicConnectionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ReleasePxfsPublicConnectionResponse{}
	_body, _err := client.ReleasePxfsPublicConnectionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Resets the password of an account.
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
	if !dara.IsNil(request.AccountName) {
		query["AccountName"] = request.AccountName
	}

	if !dara.IsNil(request.AccountPassword) {
		query["AccountPassword"] = request.AccountPassword
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SecurityAccountName) {
		query["SecurityAccountName"] = request.SecurityAccountName
	}

	if !dara.IsNil(request.SecurityAccountPassword) {
		query["SecurityAccountPassword"] = request.SecurityAccountPassword
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ResetAccountPassword"),
		Version:     dara.String("2020-02-02"),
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
// Resets the password of an account.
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
// Resets the password of an account.
//
// Description:
//
// ***
//
// @param request - ResetAccountPasswordRestrictRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ResetAccountPasswordRestrictResponse
func (client *Client) ResetAccountPasswordRestrictWithOptions(request *ResetAccountPasswordRestrictRequest, runtime *dara.RuntimeOptions) (_result *ResetAccountPasswordRestrictResponse, _err error) {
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

	if !dara.IsNil(request.AccountPassword) {
		query["AccountPassword"] = request.AccountPassword
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SecurityAccountName) {
		query["SecurityAccountName"] = request.SecurityAccountName
	}

	if !dara.IsNil(request.SecurityAccountPassword) {
		query["SecurityAccountPassword"] = request.SecurityAccountPassword
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ResetAccountPasswordRestrict"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ResetAccountPasswordRestrictResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Resets the password of an account.
//
// Description:
//
// ***
//
// @param request - ResetAccountPasswordRestrictRequest
//
// @return ResetAccountPasswordRestrictResponse
func (client *Client) ResetAccountPasswordRestrict(request *ResetAccountPasswordRestrictRequest) (_result *ResetAccountPasswordRestrictResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ResetAccountPasswordRestrictResponse{}
	_body, _err := client.ResetAccountPasswordRestrictWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Resets the API key of the memory engine.
//
// Description:
//
// ***
//
// @param request - ResetMem0AccountPasswordRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ResetMem0AccountPasswordResponse
func (client *Client) ResetMem0AccountPasswordWithOptions(request *ResetMem0AccountPasswordRequest, runtime *dara.RuntimeOptions) (_result *ResetMem0AccountPasswordResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.Mem0ApiKey) {
		query["Mem0ApiKey"] = request.Mem0ApiKey
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ResetMem0AccountPassword"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ResetMem0AccountPasswordResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Resets the API key of the memory engine.
//
// Description:
//
// ***
//
// @param request - ResetMem0AccountPasswordRequest
//
// @return ResetMem0AccountPasswordResponse
func (client *Client) ResetMem0AccountPassword(request *ResetMem0AccountPasswordRequest) (_result *ResetMem0AccountPasswordResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ResetMem0AccountPasswordResponse{}
	_body, _err := client.ResetMem0AccountPasswordWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Resets the password of a PolarDB-X Search instance without requiring the old password. RAM permission verification is required.
//
// Description:
//
// ***
//
// @param request - ResetOpenSearchPasswordRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ResetOpenSearchPasswordResponse
func (client *Client) ResetOpenSearchPasswordWithOptions(request *ResetOpenSearchPasswordRequest, runtime *dara.RuntimeOptions) (_result *ResetOpenSearchPasswordResponse, _err error) {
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

	if !dara.IsNil(request.AccountPassword) {
		query["AccountPassword"] = request.AccountPassword
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ResetOpenSearchPassword"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ResetOpenSearchPasswordResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Resets the password of a PolarDB-X Search instance without requiring the old password. RAM permission verification is required.
//
// Description:
//
// ***
//
// @param request - ResetOpenSearchPasswordRequest
//
// @return ResetOpenSearchPasswordResponse
func (client *Client) ResetOpenSearchPassword(request *ResetOpenSearchPasswordRequest) (_result *ResetOpenSearchPasswordResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ResetOpenSearchPasswordResponse{}
	_body, _err := client.ResetOpenSearchPasswordWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Restarts an instance by calling the RestartDBInstance operation.
//
// @param request - RestartDBInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RestartDBInstanceResponse
func (client *Client) RestartDBInstanceWithOptions(request *RestartDBInstanceRequest, runtime *dara.RuntimeOptions) (_result *RestartDBInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RestartDBInstance"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RestartDBInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Restarts an instance by calling the RestartDBInstance operation.
//
// @param request - RestartDBInstanceRequest
//
// @return RestartDBInstanceResponse
func (client *Client) RestartDBInstance(request *RestartDBInstanceRequest) (_result *RestartDBInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RestartDBInstanceResponse{}
	_body, _err := client.RestartDBInstanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Restarts a data import task.
//
// @param request - RestartDataImportTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RestartDataImportTaskResponse
func (client *Client) RestartDataImportTaskWithOptions(request *RestartDataImportTaskRequest, runtime *dara.RuntimeOptions) (_result *RestartDataImportTaskResponse, _err error) {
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

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SlinkTaskId) {
		query["SlinkTaskId"] = request.SlinkTaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RestartDataImportTask"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RestartDataImportTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Restarts a data import task.
//
// @param request - RestartDataImportTaskRequest
//
// @return RestartDataImportTaskResponse
func (client *Client) RestartDataImportTask(request *RestartDataImportTaskRequest) (_result *RestartDataImportTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RestartDataImportTaskResponse{}
	_body, _err := client.RestartDataImportTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Restarts a PolarDB-X Search instance.
//
// Description:
//
// ***
//
// @param request - RestartOpenSearchRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RestartOpenSearchResponse
func (client *Client) RestartOpenSearchWithOptions(request *RestartOpenSearchRequest, runtime *dara.RuntimeOptions) (_result *RestartOpenSearchResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RestartOpenSearch"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RestartOpenSearchResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Restarts a PolarDB-X Search instance.
//
// Description:
//
// ***
//
// @param request - RestartOpenSearchRequest
//
// @return RestartOpenSearchResponse
func (client *Client) RestartOpenSearch(request *RestartOpenSearchRequest) (_result *RestartOpenSearchResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RestartOpenSearchResponse{}
	_body, _err := client.RestartOpenSearchWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Restarts an Agent file service instance.
//
// Description:
//
// Restarts an Agent file service instance.
//
// @param request - RestartPxfsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RestartPxfsResponse
func (client *Client) RestartPxfsWithOptions(request *RestartPxfsRequest, runtime *dara.RuntimeOptions) (_result *RestartPxfsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RestartPxfs"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RestartPxfsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Restarts an Agent file service instance.
//
// Description:
//
// Restarts an Agent file service instance.
//
// @param request - RestartPxfsRequest
//
// @return RestartPxfsResponse
func (client *Client) RestartPxfs(request *RestartPxfsRequest) (_result *RestartPxfsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RestartPxfsResponse{}
	_body, _err := client.RestartPxfsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Restarts a Supabase instance.
//
// Description:
//
// ***
//
// @param request - RestartSupabaseInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RestartSupabaseInstanceResponse
func (client *Client) RestartSupabaseInstanceWithOptions(request *RestartSupabaseInstanceRequest, runtime *dara.RuntimeOptions) (_result *RestartSupabaseInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RestartSupabaseInstance"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RestartSupabaseInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Restarts a Supabase instance.
//
// Description:
//
// ***
//
// @param request - RestartSupabaseInstanceRequest
//
// @return RestartSupabaseInstanceResponse
func (client *Client) RestartSupabaseInstance(request *RestartSupabaseInstanceRequest) (_result *RestartSupabaseInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RestartSupabaseInstanceResponse{}
	_body, _err := client.RestartSupabaseInstanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Clones a PolarDB-X instance.
//
// Description:
//
// ***
//
// @param request - RestoreDBInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RestoreDBInstanceResponse
func (client *Client) RestoreDBInstanceWithOptions(request *RestoreDBInstanceRequest, runtime *dara.RuntimeOptions) (_result *RestoreDBInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AutoRenew) {
		query["AutoRenew"] = request.AutoRenew
	}

	if !dara.IsNil(request.BackupSetId) {
		query["BackupSetId"] = request.BackupSetId
	}

	if !dara.IsNil(request.BackupSetRegion) {
		query["BackupSetRegion"] = request.BackupSetRegion
	}

	if !dara.IsNil(request.CNNodeCount) {
		query["CNNodeCount"] = request.CNNodeCount
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CloneInstanceName) {
		query["CloneInstanceName"] = request.CloneInstanceName
	}

	if !dara.IsNil(request.CnClass) {
		query["CnClass"] = request.CnClass
	}

	if !dara.IsNil(request.DBNodeClass) {
		query["DBNodeClass"] = request.DBNodeClass
	}

	if !dara.IsNil(request.DBNodeCount) {
		query["DBNodeCount"] = request.DBNodeCount
	}

	if !dara.IsNil(request.DNNodeCount) {
		query["DNNodeCount"] = request.DNNodeCount
	}

	if !dara.IsNil(request.DnClass) {
		query["DnClass"] = request.DnClass
	}

	if !dara.IsNil(request.EngineVersion) {
		query["EngineVersion"] = request.EngineVersion
	}

	if !dara.IsNil(request.GdnRole) {
		query["GdnRole"] = request.GdnRole
	}

	if !dara.IsNil(request.NetworkType) {
		query["NetworkType"] = request.NetworkType
	}

	if !dara.IsNil(request.PayType) {
		query["PayType"] = request.PayType
	}

	if !dara.IsNil(request.Period) {
		query["Period"] = request.Period
	}

	if !dara.IsNil(request.PrimaryZone) {
		query["PrimaryZone"] = request.PrimaryZone
	}

	if !dara.IsNil(request.RecoveryTypeCode) {
		query["RecoveryTypeCode"] = request.RecoveryTypeCode
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.RestoreTime) {
		query["RestoreTime"] = request.RestoreTime
	}

	if !dara.IsNil(request.SecondaryZone) {
		query["SecondaryZone"] = request.SecondaryZone
	}

	if !dara.IsNil(request.Series) {
		query["Series"] = request.Series
	}

	if !dara.IsNil(request.ServerlessConfiguration) {
		query["ServerlessConfiguration"] = request.ServerlessConfiguration
	}

	if !dara.IsNil(request.SourceInstanceRegion) {
		query["SourceInstanceRegion"] = request.SourceInstanceRegion
	}

	if !dara.IsNil(request.StorageType) {
		query["StorageType"] = request.StorageType
	}

	if !dara.IsNil(request.TargetMode) {
		query["TargetMode"] = request.TargetMode
	}

	if !dara.IsNil(request.TertiaryZone) {
		query["TertiaryZone"] = request.TertiaryZone
	}

	if !dara.IsNil(request.TopologyType) {
		query["TopologyType"] = request.TopologyType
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
		Action:      dara.String("RestoreDBInstance"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RestoreDBInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Clones a PolarDB-X instance.
//
// Description:
//
// ***
//
// @param request - RestoreDBInstanceRequest
//
// @return RestoreDBInstanceResponse
func (client *Client) RestoreDBInstance(request *RestoreDBInstanceRequest) (_result *RestoreDBInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RestoreDBInstanceResponse{}
	_body, _err := client.RestoreDBInstanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Revokes an access token for the Agent file service.
//
// Description:
//
// Revokes an access token for the Agent file service.
//
// @param request - RevokePxfsAccessTokenRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RevokePxfsAccessTokenResponse
func (client *Client) RevokePxfsAccessTokenWithOptions(request *RevokePxfsAccessTokenRequest, runtime *dara.RuntimeOptions) (_result *RevokePxfsAccessTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TenantId) {
		query["TenantId"] = request.TenantId
	}

	if !dara.IsNil(request.TokenId) {
		query["TokenId"] = request.TokenId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RevokePxfsAccessToken"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RevokePxfsAccessTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Revokes an access token for the Agent file service.
//
// Description:
//
// Revokes an access token for the Agent file service.
//
// @param request - RevokePxfsAccessTokenRequest
//
// @return RevokePxfsAccessTokenResponse
func (client *Client) RevokePxfsAccessToken(request *RevokePxfsAccessTokenRequest) (_result *RevokePxfsAccessTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RevokePxfsAccessTokenResponse{}
	_body, _err := client.RevokePxfsAccessTokenWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Scales down nodes in a PolarDB-X Search cluster.
//
// Description:
//
// ***
//
// @param request - ScaleInOpenSearchRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ScaleInOpenSearchResponse
func (client *Client) ScaleInOpenSearchWithOptions(request *ScaleInOpenSearchRequest, runtime *dara.RuntimeOptions) (_result *ScaleInOpenSearchResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SearchNodeCount) {
		query["SearchNodeCount"] = request.SearchNodeCount
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ScaleInOpenSearch"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ScaleInOpenSearchResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Scales down nodes in a PolarDB-X Search cluster.
//
// Description:
//
// ***
//
// @param request - ScaleInOpenSearchRequest
//
// @return ScaleInOpenSearchResponse
func (client *Client) ScaleInOpenSearch(request *ScaleInOpenSearchRequest) (_result *ScaleInOpenSearchResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ScaleInOpenSearchResponse{}
	_body, _err := client.ScaleInOpenSearchWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Scales out nodes in a PolarDB-X Search cluster.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - ScaleOutOpenSearchRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ScaleOutOpenSearchResponse
func (client *Client) ScaleOutOpenSearchWithOptions(request *ScaleOutOpenSearchRequest, runtime *dara.RuntimeOptions) (_result *ScaleOutOpenSearchResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SearchNodeCount) {
		query["SearchNodeCount"] = request.SearchNodeCount
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ScaleOutOpenSearch"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ScaleOutOpenSearchResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Scales out nodes in a PolarDB-X Search cluster.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - ScaleOutOpenSearchRequest
//
// @return ScaleOutOpenSearchResponse
func (client *Client) ScaleOutOpenSearch(request *ScaleOutOpenSearchRequest) (_result *ScaleOutOpenSearchResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ScaleOutOpenSearchResponse{}
	_body, _err := client.ScaleOutOpenSearchWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Skips the current step.
//
// @param request - SkipCurrentStepRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SkipCurrentStepResponse
func (client *Client) SkipCurrentStepWithOptions(request *SkipCurrentStepRequest, runtime *dara.RuntimeOptions) (_result *SkipCurrentStepResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CurrentStep) {
		query["CurrentStep"] = request.CurrentStep
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SlinkTaskId) {
		query["SlinkTaskId"] = request.SlinkTaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SkipCurrentStep"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SkipCurrentStepResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Skips the current step.
//
// @param request - SkipCurrentStepRequest
//
// @return SkipCurrentStepResponse
func (client *Client) SkipCurrentStep(request *SkipCurrentStepRequest) (_result *SkipCurrentStepResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SkipCurrentStepResponse{}
	_body, _err := client.SkipCurrentStepWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Starts a database cutover for a database migration or synchronization task.
//
// @param request - StartSwitchDatabaseRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StartSwitchDatabaseResponse
func (client *Client) StartSwitchDatabaseWithOptions(request *StartSwitchDatabaseRequest, runtime *dara.RuntimeOptions) (_result *StartSwitchDatabaseResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.DstMainConnectString) {
		query["DstMainConnectString"] = request.DstMainConnectString
	}

	if !dara.IsNil(request.DstMainPort) {
		query["DstMainPort"] = request.DstMainPort
	}

	if !dara.IsNil(request.IsModifyEndpoint) {
		query["IsModifyEndpoint"] = request.IsModifyEndpoint
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SlinkTaskId) {
		query["SlinkTaskId"] = request.SlinkTaskId
	}

	if !dara.IsNil(request.SrcMainConnectString) {
		query["SrcMainConnectString"] = request.SrcMainConnectString
	}

	if !dara.IsNil(request.SrcMainPort) {
		query["SrcMainPort"] = request.SrcMainPort
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StartSwitchDatabase"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &StartSwitchDatabaseResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Starts a database cutover for a database migration or synchronization task.
//
// @param request - StartSwitchDatabaseRequest
//
// @return StartSwitchDatabaseResponse
func (client *Client) StartSwitchDatabase(request *StartSwitchDatabaseRequest) (_result *StartSwitchDatabaseResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &StartSwitchDatabaseResponse{}
	_body, _err := client.StartSwitchDatabaseWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Stops a data import task.
//
// @param request - StopDataImportTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StopDataImportTaskResponse
func (client *Client) StopDataImportTaskWithOptions(request *StopDataImportTaskRequest, runtime *dara.RuntimeOptions) (_result *StopDataImportTaskResponse, _err error) {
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

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SlinkTaskId) {
		query["SlinkTaskId"] = request.SlinkTaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StopDataImportTask"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &StopDataImportTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Stops a data import task.
//
// @param request - StopDataImportTaskRequest
//
// @return StopDataImportTaskResponse
func (client *Client) StopDataImportTask(request *StopDataImportTaskRequest) (_result *StopDataImportTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &StopDataImportTaskResponse{}
	_body, _err := client.StopDataImportTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a SQL flashback task by calling the SubmitSqlFlashbackTask operation.
//
// @param request - SubmitSqlFlashbackTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitSqlFlashbackTaskResponse
func (client *Client) SubmitSqlFlashbackTaskWithOptions(request *SubmitSqlFlashbackTaskRequest, runtime *dara.RuntimeOptions) (_result *SubmitSqlFlashbackTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DbName) {
		query["DbName"] = request.DbName
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.PolardbxInstanceId) {
		query["PolardbxInstanceId"] = request.PolardbxInstanceId
	}

	if !dara.IsNil(request.RecallRestoreType) {
		query["RecallRestoreType"] = request.RecallRestoreType
	}

	if !dara.IsNil(request.RecallType) {
		query["RecallType"] = request.RecallType
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SqlPk) {
		query["SqlPk"] = request.SqlPk
	}

	if !dara.IsNil(request.SqlType) {
		query["SqlType"] = request.SqlType
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.TableName) {
		query["TableName"] = request.TableName
	}

	if !dara.IsNil(request.TraceId) {
		query["TraceId"] = request.TraceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitSqlFlashbackTask"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitSqlFlashbackTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a SQL flashback task by calling the SubmitSqlFlashbackTask operation.
//
// @param request - SubmitSqlFlashbackTaskRequest
//
// @return SubmitSqlFlashbackTaskResponse
func (client *Client) SubmitSqlFlashbackTask(request *SubmitSqlFlashbackTaskRequest) (_result *SubmitSqlFlashbackTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SubmitSqlFlashbackTaskResponse{}
	_body, _err := client.SubmitSqlFlashbackTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Switches the zone of the primary node for a PolarDB-X instance.
//
// @param request - SwitchDBInstanceHARequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SwitchDBInstanceHAResponse
func (client *Client) SwitchDBInstanceHAWithOptions(request *SwitchDBInstanceHARequest, runtime *dara.RuntimeOptions) (_result *SwitchDBInstanceHAResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SwitchTime) {
		query["SwitchTime"] = request.SwitchTime
	}

	if !dara.IsNil(request.SwitchTimeMode) {
		query["SwitchTimeMode"] = request.SwitchTimeMode
	}

	if !dara.IsNil(request.TargetPrimaryAzoneId) {
		query["TargetPrimaryAzoneId"] = request.TargetPrimaryAzoneId
	}

	if !dara.IsNil(request.TargetPrimaryRegionId) {
		query["TargetPrimaryRegionId"] = request.TargetPrimaryRegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SwitchDBInstanceHA"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SwitchDBInstanceHAResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Switches the zone of the primary node for a PolarDB-X instance.
//
// @param request - SwitchDBInstanceHARequest
//
// @return SwitchDBInstanceHAResponse
func (client *Client) SwitchDBInstanceHA(request *SwitchDBInstanceHARequest) (_result *SwitchDBInstanceHAResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SwitchDBInstanceHAResponse{}
	_body, _err := client.SwitchDBInstanceHAWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a primary/secondary switchover for a global database network (GDN).
//
// @param request - SwitchGdnMemberRoleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SwitchGdnMemberRoleResponse
func (client *Client) SwitchGdnMemberRoleWithOptions(request *SwitchGdnMemberRoleRequest, runtime *dara.RuntimeOptions) (_result *SwitchGdnMemberRoleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.DstMainConnectString) {
		query["DstMainConnectString"] = request.DstMainConnectString
	}

	if !dara.IsNil(request.DstMainPort) {
		query["DstMainPort"] = request.DstMainPort
	}

	if !dara.IsNil(request.IsModifyEndpoint) {
		query["IsModifyEndpoint"] = request.IsModifyEndpoint
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SrcMainConnectString) {
		query["SrcMainConnectString"] = request.SrcMainConnectString
	}

	if !dara.IsNil(request.SrcMainPort) {
		query["SrcMainPort"] = request.SrcMainPort
	}

	if !dara.IsNil(request.SwitchMode) {
		query["SwitchMode"] = request.SwitchMode
	}

	if !dara.IsNil(request.TaskTimeout) {
		query["TaskTimeout"] = request.TaskTimeout
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SwitchGdnMemberRole"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SwitchGdnMemberRoleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a primary/secondary switchover for a global database network (GDN).
//
// @param request - SwitchGdnMemberRoleRequest
//
// @return SwitchGdnMemberRoleResponse
func (client *Client) SwitchGdnMemberRole(request *SwitchGdnMemberRoleRequest) (_result *SwitchGdnMemberRoleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SwitchGdnMemberRoleResponse{}
	_body, _err := client.SwitchGdnMemberRoleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Calls the TagResources operation to add tags to resources.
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
		Version:     dara.String("2020-02-02"),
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
// Calls the TagResources operation to add tags to resources.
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
// Removes tags from resources.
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
		Version:     dara.String("2020-02-02"),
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
// Removes tags from resources.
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
// Modifies the backup policy of an instance.
//
// @param request - UpdateBackupPolicyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateBackupPolicyResponse
func (client *Client) UpdateBackupPolicyWithOptions(request *UpdateBackupPolicyRequest, runtime *dara.RuntimeOptions) (_result *UpdateBackupPolicyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BackupPeriod) {
		query["BackupPeriod"] = request.BackupPeriod
	}

	if !dara.IsNil(request.BackupPlanBegin) {
		query["BackupPlanBegin"] = request.BackupPlanBegin
	}

	if !dara.IsNil(request.BackupSetRetention) {
		query["BackupSetRetention"] = request.BackupSetRetention
	}

	if !dara.IsNil(request.BackupType) {
		query["BackupType"] = request.BackupType
	}

	if !dara.IsNil(request.BackupWay) {
		query["BackupWay"] = request.BackupWay
	}

	if !dara.IsNil(request.ColdDataBackupInterval) {
		query["ColdDataBackupInterval"] = request.ColdDataBackupInterval
	}

	if !dara.IsNil(request.ColdDataBackupRetention) {
		query["ColdDataBackupRetention"] = request.ColdDataBackupRetention
	}

	if !dara.IsNil(request.CrossRegionDataBackupRetention) {
		query["CrossRegionDataBackupRetention"] = request.CrossRegionDataBackupRetention
	}

	if !dara.IsNil(request.CrossRegionFilterValue) {
		query["CrossRegionFilterValue"] = request.CrossRegionFilterValue
	}

	if !dara.IsNil(request.CrossRegionLogBackupRetention) {
		query["CrossRegionLogBackupRetention"] = request.CrossRegionLogBackupRetention
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.DestCrossRegion) {
		query["DestCrossRegion"] = request.DestCrossRegion
	}

	if !dara.IsNil(request.EnableImmutableBackup) {
		query["EnableImmutableBackup"] = request.EnableImmutableBackup
	}

	if !dara.IsNil(request.ForceCleanOnHighSpaceUsage) {
		query["ForceCleanOnHighSpaceUsage"] = request.ForceCleanOnHighSpaceUsage
	}

	if !dara.IsNil(request.IsCrossRegionDataBackupEnabled) {
		query["IsCrossRegionDataBackupEnabled"] = request.IsCrossRegionDataBackupEnabled
	}

	if !dara.IsNil(request.IsCrossRegionLogBackupEnabled) {
		query["IsCrossRegionLogBackupEnabled"] = request.IsCrossRegionLogBackupEnabled
	}

	if !dara.IsNil(request.IsEnabled) {
		query["IsEnabled"] = request.IsEnabled
	}

	if !dara.IsNil(request.LocalLogRetention) {
		query["LocalLogRetention"] = request.LocalLogRetention
	}

	if !dara.IsNil(request.LocalLogRetentionNumber) {
		query["LocalLogRetentionNumber"] = request.LocalLogRetentionNumber
	}

	if !dara.IsNil(request.LogLocalRetentionSpace) {
		query["LogLocalRetentionSpace"] = request.LogLocalRetentionSpace
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RemoveLogRetention) {
		query["RemoveLogRetention"] = request.RemoveLogRetention
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateBackupPolicy"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateBackupPolicyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the backup policy of an instance.
//
// @param request - UpdateBackupPolicyRequest
//
// @return UpdateBackupPolicyResponse
func (client *Client) UpdateBackupPolicy(request *UpdateBackupPolicyRequest) (_result *UpdateBackupPolicyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateBackupPolicyResponse{}
	_body, _err := client.UpdateBackupPolicyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies instance labels.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - UpdateCustinsParamRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateCustinsParamResponse
func (client *Client) UpdateCustinsParamWithOptions(request *UpdateCustinsParamRequest, runtime *dara.RuntimeOptions) (_result *UpdateCustinsParamResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Value) {
		query["Value"] = request.Value
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateCustinsParam"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateCustinsParamResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies instance labels.
//
// Description:
//
// <props="china">For more information about instance accounts, see [Account management](https://help.aliyun.com/document_detail/172163.html).
//
// @param request - UpdateCustinsParamRequest
//
// @return UpdateCustinsParamResponse
func (client *Client) UpdateCustinsParam(request *UpdateCustinsParamRequest) (_result *UpdateCustinsParamResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateCustinsParamResponse{}
	_body, _err := client.UpdateCustinsParamWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the SSL configuration of an instance.
//
// @param request - UpdateDBInstanceSSLRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDBInstanceSSLResponse
func (client *Client) UpdateDBInstanceSSLWithOptions(request *UpdateDBInstanceSSLRequest, runtime *dara.RuntimeOptions) (_result *UpdateDBInstanceSSLResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CertCommonName) {
		query["CertCommonName"] = request.CertCommonName
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.EnableSSL) {
		query["EnableSSL"] = request.EnableSSL
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDBInstanceSSL"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDBInstanceSSLResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the SSL configuration of an instance.
//
// @param request - UpdateDBInstanceSSLRequest
//
// @return UpdateDBInstanceSSLResponse
func (client *Client) UpdateDBInstanceSSL(request *UpdateDBInstanceSSLRequest) (_result *UpdateDBInstanceSSLResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateDBInstanceSSLResponse{}
	_body, _err := client.UpdateDBInstanceSSLWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables Transparent Data Encryption (TDE) for an instance.
//
// @param request - UpdateDBInstanceTDERequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDBInstanceTDEResponse
func (client *Client) UpdateDBInstanceTDEWithOptions(request *UpdateDBInstanceTDERequest, runtime *dara.RuntimeOptions) (_result *UpdateDBInstanceTDEResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.EncryptionKey) {
		query["EncryptionKey"] = request.EncryptionKey
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleArn) {
		query["RoleArn"] = request.RoleArn
	}

	if !dara.IsNil(request.TDEStatus) {
		query["TDEStatus"] = request.TDEStatus
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDBInstanceTDE"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDBInstanceTDEResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables Transparent Data Encryption (TDE) for an instance.
//
// @param request - UpdateDBInstanceTDERequest
//
// @return UpdateDBInstanceTDEResponse
func (client *Client) UpdateDBInstanceTDE(request *UpdateDBInstanceTDERequest) (_result *UpdateDBInstanceTDEResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateDBInstanceTDEResponse{}
	_body, _err := client.UpdateDBInstanceTDEWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Changes the number of nodes for a PolarDB-X instance, including scaling out and scaling in. This request generates an order.
//
// @param request - UpdatePolarDBXInstanceNodeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdatePolarDBXInstanceNodeResponse
func (client *Client) UpdatePolarDBXInstanceNodeWithOptions(request *UpdatePolarDBXInstanceNodeRequest, runtime *dara.RuntimeOptions) (_result *UpdatePolarDBXInstanceNodeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AddDNSpec) {
		query["AddDNSpec"] = request.AddDNSpec
	}

	if !dara.IsNil(request.CNNodeCount) {
		query["CNNodeCount"] = request.CNNodeCount
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.DNNodeCount) {
		query["DNNodeCount"] = request.DNNodeCount
	}

	if !dara.IsNil(request.DbInstanceNodeCount) {
		query["DbInstanceNodeCount"] = request.DbInstanceNodeCount
	}

	if !dara.IsNil(request.DeleteDNIds) {
		query["DeleteDNIds"] = request.DeleteDNIds
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.StoragePoolName) {
		query["StoragePoolName"] = request.StoragePoolName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdatePolarDBXInstanceNode"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdatePolarDBXInstanceNodeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Changes the number of nodes for a PolarDB-X instance, including scaling out and scaling in. This request generates an order.
//
// @param request - UpdatePolarDBXInstanceNodeRequest
//
// @return UpdatePolarDBXInstanceNodeResponse
func (client *Client) UpdatePolarDBXInstanceNode(request *UpdatePolarDBXInstanceNodeRequest) (_result *UpdatePolarDBXInstanceNodeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdatePolarDBXInstanceNodeResponse{}
	_body, _err := client.UpdatePolarDBXInstanceNodeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Upgrades the version of a PolarDB-X CDC node.
//
// @param request - UpgradeCDCVersionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpgradeCDCVersionResponse
func (client *Client) UpgradeCDCVersionWithOptions(request *UpgradeCDCVersionRequest, runtime *dara.RuntimeOptions) (_result *UpgradeCDCVersionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CdcDbVersion) {
		query["CdcDbVersion"] = request.CdcDbVersion
	}

	if !dara.IsNil(request.CdcMinorVersion) {
		query["CdcMinorVersion"] = request.CdcMinorVersion
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.InstanceName) {
		query["InstanceName"] = request.InstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SwitchMode) {
		query["SwitchMode"] = request.SwitchMode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpgradeCDCVersion"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpgradeCDCVersionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Upgrades the version of a PolarDB-X CDC node.
//
// @param request - UpgradeCDCVersionRequest
//
// @return UpgradeCDCVersionResponse
func (client *Client) UpgradeCDCVersion(request *UpgradeCDCVersionRequest) (_result *UpgradeCDCVersionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpgradeCDCVersionResponse{}
	_body, _err := client.UpgradeCDCVersionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the column store version.
//
// @param request - UpgradeColumnarVersionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpgradeColumnarVersionResponse
func (client *Client) UpgradeColumnarVersionWithOptions(request *UpgradeColumnarVersionRequest, runtime *dara.RuntimeOptions) (_result *UpgradeColumnarVersionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ColumnarVersion) {
		query["ColumnarVersion"] = request.ColumnarVersion
	}

	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.InstanceName) {
		query["InstanceName"] = request.InstanceName
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SwitchMode) {
		query["SwitchMode"] = request.SwitchMode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpgradeColumnarVersion"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpgradeColumnarVersionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the column store version.
//
// @param request - UpgradeColumnarVersionRequest
//
// @return UpgradeColumnarVersionResponse
func (client *Client) UpgradeColumnarVersion(request *UpgradeColumnarVersionRequest) (_result *UpgradeColumnarVersionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpgradeColumnarVersionResponse{}
	_body, _err := client.UpgradeColumnarVersionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Invokes the UpgradeDBInstanceKernelVersion operation to update the kernel version of an instance.
//
// @param request - UpgradeDBInstanceKernelVersionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpgradeDBInstanceKernelVersionResponse
func (client *Client) UpgradeDBInstanceKernelVersionWithOptions(request *UpgradeDBInstanceKernelVersionRequest, runtime *dara.RuntimeOptions) (_result *UpgradeDBInstanceKernelVersionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.MinorVersion) {
		query["MinorVersion"] = request.MinorVersion
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SwitchMode) {
		query["SwitchMode"] = request.SwitchMode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpgradeDBInstanceKernelVersion"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpgradeDBInstanceKernelVersionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Invokes the UpgradeDBInstanceKernelVersion operation to update the kernel version of an instance.
//
// @param request - UpgradeDBInstanceKernelVersionRequest
//
// @return UpgradeDBInstanceKernelVersionResponse
func (client *Client) UpgradeDBInstanceKernelVersion(request *UpgradeDBInstanceKernelVersionRequest) (_result *UpgradeDBInstanceKernelVersionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpgradeDBInstanceKernelVersionResponse{}
	_body, _err := client.UpgradeDBInstanceKernelVersionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Upgrades the minor version of the Agent file service.
//
// Description:
//
// Upgrades the minor version of the Agent file service.
//
// @param request - UpgradePxfsVersionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpgradePxfsVersionResponse
func (client *Client) UpgradePxfsVersionWithOptions(request *UpgradePxfsVersionRequest, runtime *dara.RuntimeOptions) (_result *UpgradePxfsVersionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.MinorVersion) {
		query["MinorVersion"] = request.MinorVersion
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpgradePxfsVersion"),
		Version:     dara.String("2020-02-02"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpgradePxfsVersionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Upgrades the minor version of the Agent file service.
//
// Description:
//
// Upgrades the minor version of the Agent file service.
//
// @param request - UpgradePxfsVersionRequest
//
// @return UpgradePxfsVersionResponse
func (client *Client) UpgradePxfsVersion(request *UpgradePxfsVersionRequest) (_result *UpgradePxfsVersionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpgradePxfsVersionResponse{}
	_body, _err := client.UpgradePxfsVersionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) queryColumnarLogSSEWithSSE_opYieldFunc(_yield chan *QueryColumnarLogSSEResponse, _yieldErr chan error, request *QueryColumnarLogSSERequest, runtime *dara.RuntimeOptions) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err := request.Validate()
		if _err != nil {
			_yieldErr <- _err
			return
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceName) {
		query["DBInstanceName"] = request.DBInstanceName
	}

	if !dara.IsNil(request.MaxResultRows) {
		query["MaxResultRows"] = request.MaxResultRows
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SQL) {
		query["SQL"] = request.SQL
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryColumnarLogSSE"),
		Version:     dara.String("2020-02-02"),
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
