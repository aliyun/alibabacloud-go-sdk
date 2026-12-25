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
	client.ProductId = dara.String("sgw")
	gatewayClient, _err := gatewayclient.NewClient()
	if _err != nil {
		return _err
	}

	client.Spi = gatewayClient
	client.EndpointRule = dara.String("regional")
	client.EndpointMap = map[string]*string{
		"cn-qingdao":            dara.String("sgw.cn-shanghai.aliyuncs.com"),
		"cn-beijing":            dara.String("sgw.cn-shanghai.aliyuncs.com"),
		"cn-chengdu":            dara.String("sgw.cn-shanghai.aliyuncs.com"),
		"cn-zhangjiakou":        dara.String("sgw.cn-shanghai.aliyuncs.com"),
		"cn-huhehaote":          dara.String("sgw.cn-shanghai.aliyuncs.com"),
		"cn-hangzhou":           dara.String("sgw.cn-shanghai.aliyuncs.com"),
		"cn-shenzhen":           dara.String("sgw.cn-shanghai.aliyuncs.com"),
		"cn-hongkong":           dara.String("sgw.cn-shanghai.aliyuncs.com"),
		"us-east-1":             dara.String("sgw.us-west-1.aliyuncs.com"),
		"cn-guangzhou":          dara.String("sgw.cn-shanghai.aliyuncs.com"),
		"cn-heyuan":             dara.String("sgw.cn-shanghai.aliyuncs.com"),
		"cn-wulanchabu":         dara.String("sgw.cn-shanghai.aliyuncs.com"),
		"cn-shenzhen-finance-1": dara.String("sgw.cn-shanghai-finance-1.aliyuncs.com"),
	}
	_err = client.CheckConfig(config)
	if _err != nil {
		return _err
	}
	client.Endpoint, _err = client.GetEndpoint(dara.String("sgw"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// Adds one or more shares to an express synchronization group.
//
// Description:
//
// When you call this operation, note the following items:
//
// - Make sure that you have created an express synchronization group. If not, you can call CreateExpressSync to create an express synchronization group. The bucket of the synchronization group must be the same as the bucket of the share.
//
// - If the share name you specify is empty, the request is ignored.
//
// @param request - AddSharesToExpressSyncRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddSharesToExpressSyncResponse
func (client *Client) AddSharesToExpressSyncWithOptions(request *AddSharesToExpressSyncRequest, runtime *dara.RuntimeOptions) (_result *AddSharesToExpressSyncResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ExpressSyncId) {
		query["ExpressSyncId"] = request.ExpressSyncId
	}

	if !dara.IsNil(request.GatewayShares) {
		query["GatewayShares"] = request.GatewayShares
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddSharesToExpressSync"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddSharesToExpressSyncResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds one or more shares to an express synchronization group.
//
// Description:
//
// When you call this operation, note the following items:
//
// - Make sure that you have created an express synchronization group. If not, you can call CreateExpressSync to create an express synchronization group. The bucket of the synchronization group must be the same as the bucket of the share.
//
// - If the share name you specify is empty, the request is ignored.
//
// @param request - AddSharesToExpressSyncRequest
//
// @return AddSharesToExpressSyncResponse
func (client *Client) AddSharesToExpressSync(request *AddSharesToExpressSyncRequest) (_result *AddSharesToExpressSyncResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddSharesToExpressSyncResponse{}
	_body, _err := client.AddSharesToExpressSyncWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an express synchronization group.
//
// Description:
//
// ### Operation description
//
// When you invoke this operation, take note of the following items:
//
// <props="china">- Make sure that you fully understand the billing methods and [pricing](https://www.alibabacloud.com/help/en/mns/product-overview/pricing-1) of Simple Message Queue (formerly MNS) before you invoke this operation. The fees for Simple Message Queue (formerly MNS) consist of topic and queue fees, and are billed on a daily basis. Each express synchronization group is billed as one topic, and each share added to the synchronization group is billed as one queue.<props="intl">- Make sure that you fully understand the billing methods and pricing of Simple Message Queue (formerly MNS) before you invoke this operation. The fees for Simple Message Queue (formerly MNS) consist of topic and queue fees, and are billed on a daily basis. Each express synchronization group is billed as one topic, and each share added to the synchronization group is billed as one queue.
//
// - The express synchronization feature relies on Simple Message Queue (formerly MNS). Therefore, using express synchronization incurs fees for the corresponding service.
//
// - By using the express synchronization feature, you can add one or more shares connected to the same OSS bucket to a synchronization group. Any changes made to the data in the bucket are synchronized to the local clients of all shares in the synchronization group. This eliminates the need to perform reverse synchronization for each share individually, improving the efficiency and accuracy of data synchronization.
//
// - Currently, only standard, enhanced, and compute-optimized instance cloud storage gateways support the express synchronization feature.
//
// - Confirm that you have created a file gateway and added a cache. If not, create a file gateway and add a cache.
//
// - Confirm that you have created an OSS bucket and configured an NFS or SMB share between the file gateway and the OSS bucket.
//
// - You can invoke the DescribeSharesBucketInfoForExpressSync operation to query the information about buckets that can be added to an express synchronization group.
//
// - Confirm that you have activated Simple Message Queue (formerly MNS) and completed the authorization.
//
// @param request - CreateExpressSyncRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateExpressSyncResponse
func (client *Client) CreateExpressSyncWithOptions(request *CreateExpressSyncRequest, runtime *dara.RuntimeOptions) (_result *CreateExpressSyncResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BucketName) {
		query["BucketName"] = request.BucketName
	}

	if !dara.IsNil(request.BucketPrefix) {
		query["BucketPrefix"] = request.BucketPrefix
	}

	if !dara.IsNil(request.BucketRegion) {
		query["BucketRegion"] = request.BucketRegion
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateExpressSync"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateExpressSyncResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an express synchronization group.
//
// Description:
//
// ### Operation description
//
// When you invoke this operation, take note of the following items:
//
// <props="china">- Make sure that you fully understand the billing methods and [pricing](https://www.alibabacloud.com/help/en/mns/product-overview/pricing-1) of Simple Message Queue (formerly MNS) before you invoke this operation. The fees for Simple Message Queue (formerly MNS) consist of topic and queue fees, and are billed on a daily basis. Each express synchronization group is billed as one topic, and each share added to the synchronization group is billed as one queue.<props="intl">- Make sure that you fully understand the billing methods and pricing of Simple Message Queue (formerly MNS) before you invoke this operation. The fees for Simple Message Queue (formerly MNS) consist of topic and queue fees, and are billed on a daily basis. Each express synchronization group is billed as one topic, and each share added to the synchronization group is billed as one queue.
//
// - The express synchronization feature relies on Simple Message Queue (formerly MNS). Therefore, using express synchronization incurs fees for the corresponding service.
//
// - By using the express synchronization feature, you can add one or more shares connected to the same OSS bucket to a synchronization group. Any changes made to the data in the bucket are synchronized to the local clients of all shares in the synchronization group. This eliminates the need to perform reverse synchronization for each share individually, improving the efficiency and accuracy of data synchronization.
//
// - Currently, only standard, enhanced, and compute-optimized instance cloud storage gateways support the express synchronization feature.
//
// - Confirm that you have created a file gateway and added a cache. If not, create a file gateway and add a cache.
//
// - Confirm that you have created an OSS bucket and configured an NFS or SMB share between the file gateway and the OSS bucket.
//
// - You can invoke the DescribeSharesBucketInfoForExpressSync operation to query the information about buckets that can be added to an express synchronization group.
//
// - Confirm that you have activated Simple Message Queue (formerly MNS) and completed the authorization.
//
// @param request - CreateExpressSyncRequest
//
// @return CreateExpressSyncResponse
func (client *Client) CreateExpressSync(request *CreateExpressSyncRequest) (_result *CreateExpressSyncResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateExpressSyncResponse{}
	_body, _err := client.CreateExpressSyncWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a subscription or pay-as-you-go gateway.
//
// Description:
//
// ### Operation description
//
// When you invoke this operation, take note of the following items:
//
// <props="china">- Make sure that you fully understand the billing methods and [pricing](https://www.aliyun.com/price/product?spm=5176.144914.752642.btn2.1fea7d70I6QIr5&aly_as=C81M1m5N#/hcs_sgw/detail) of Cloud Storage Gateway before you invoke this operation.<props="intl">- Make sure that you fully understand the billing methods and pricing of Cloud Storage Gateway before you invoke this operation.
//
// - You have registered an Alibaba Cloud account and completed real-name verification.
//
// - You have activated Cloud Storage Gateway.
//
// - You have an active VPC and vSwitch in the region where you want to create a cloud gateway.
//
// - You have an active Elastic Computing Service in the region where you want to create a cloud gateway, and the server belongs to the VPC that you created.
//
// - Before you create a gateway, make sure that you have created a gateway cluster. If you have not created a gateway cluster, you can invoke the [CreateStorageBundle](https://help.aliyun.com/document_detail/170260.html) operation to create one.
//
// - If the billing method of your gateway is subscription, you must use the purchase URL returned in the response to purchase the gateway after you invoke this operation.
//
// @param request - CreateGatewayRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateGatewayResponse
func (client *Client) CreateGatewayWithOptions(request *CreateGatewayRequest, runtime *dara.RuntimeOptions) (_result *CreateGatewayResponse, _err error) {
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

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.GatewayClass) {
		query["GatewayClass"] = request.GatewayClass
	}

	if !dara.IsNil(request.Location) {
		query["Location"] = request.Location
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.PostPaid) {
		query["PostPaid"] = request.PostPaid
	}

	if !dara.IsNil(request.PublicNetworkBandwidth) {
		query["PublicNetworkBandwidth"] = request.PublicNetworkBandwidth
	}

	if !dara.IsNil(request.ReleaseAfterExpiration) {
		query["ReleaseAfterExpiration"] = request.ReleaseAfterExpiration
	}

	if !dara.IsNil(request.ResourceRegionId) {
		query["ResourceRegionId"] = request.ResourceRegionId
	}

	if !dara.IsNil(request.SecondaryVSwitchId) {
		query["SecondaryVSwitchId"] = request.SecondaryVSwitchId
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.StorageBundleId) {
		query["StorageBundleId"] = request.StorageBundleId
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	if !dara.IsNil(request.UntrustedEnvId) {
		query["UntrustedEnvId"] = request.UntrustedEnvId
	}

	if !dara.IsNil(request.UntrustedEnvInstanceType) {
		query["UntrustedEnvInstanceType"] = request.UntrustedEnvInstanceType
	}

	if !dara.IsNil(request.VSwitchId) {
		query["VSwitchId"] = request.VSwitchId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateGateway"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateGatewayResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a subscription or pay-as-you-go gateway.
//
// Description:
//
// ### Operation description
//
// When you invoke this operation, take note of the following items:
//
// <props="china">- Make sure that you fully understand the billing methods and [pricing](https://www.aliyun.com/price/product?spm=5176.144914.752642.btn2.1fea7d70I6QIr5&aly_as=C81M1m5N#/hcs_sgw/detail) of Cloud Storage Gateway before you invoke this operation.<props="intl">- Make sure that you fully understand the billing methods and pricing of Cloud Storage Gateway before you invoke this operation.
//
// - You have registered an Alibaba Cloud account and completed real-name verification.
//
// - You have activated Cloud Storage Gateway.
//
// - You have an active VPC and vSwitch in the region where you want to create a cloud gateway.
//
// - You have an active Elastic Computing Service in the region where you want to create a cloud gateway, and the server belongs to the VPC that you created.
//
// - Before you create a gateway, make sure that you have created a gateway cluster. If you have not created a gateway cluster, you can invoke the [CreateStorageBundle](https://help.aliyun.com/document_detail/170260.html) operation to create one.
//
// - If the billing method of your gateway is subscription, you must use the purchase URL returned in the response to purchase the gateway after you invoke this operation.
//
// @param request - CreateGatewayRequest
//
// @return CreateGatewayResponse
func (client *Client) CreateGateway(request *CreateGatewayRequest) (_result *CreateGatewayResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateGatewayResponse{}
	_body, _err := client.CreateGatewayWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a block volume (iSCSI) under a block gateway.
//
// Description:
//
// When you call this operation, note the following items:
//
// - A block gateway is created and deployed. If you use the cache mode, the gateway must have an unused cache disk. If you use the write-through mode, a cache disk is not required.
//
// - You have an Object Storage Service (OSS) bucket.
//
// @param request - CreateGatewayBlockVolumeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateGatewayBlockVolumeResponse
func (client *Client) CreateGatewayBlockVolumeWithOptions(request *CreateGatewayBlockVolumeRequest, runtime *dara.RuntimeOptions) (_result *CreateGatewayBlockVolumeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CacheMode) {
		query["CacheMode"] = request.CacheMode
	}

	if !dara.IsNil(request.ChapEnabled) {
		query["ChapEnabled"] = request.ChapEnabled
	}

	if !dara.IsNil(request.ChapInPassword) {
		query["ChapInPassword"] = request.ChapInPassword
	}

	if !dara.IsNil(request.ChapInUser) {
		query["ChapInUser"] = request.ChapInUser
	}

	if !dara.IsNil(request.ChunkSize) {
		query["ChunkSize"] = request.ChunkSize
	}

	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.LocalFilePath) {
		query["LocalFilePath"] = request.LocalFilePath
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.OssBucketName) {
		query["OssBucketName"] = request.OssBucketName
	}

	if !dara.IsNil(request.OssBucketRegionId) {
		query["OssBucketRegionId"] = request.OssBucketRegionId
	}

	if !dara.IsNil(request.OssBucketSsl) {
		query["OssBucketSsl"] = request.OssBucketSsl
	}

	if !dara.IsNil(request.OssEndpoint) {
		query["OssEndpoint"] = request.OssEndpoint
	}

	if !dara.IsNil(request.Recovery) {
		query["Recovery"] = request.Recovery
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.Size) {
		query["Size"] = request.Size
	}

	if !dara.IsNil(request.VolumeProtocol) {
		query["VolumeProtocol"] = request.VolumeProtocol
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateGatewayBlockVolume"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateGatewayBlockVolumeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a block volume (iSCSI) under a block gateway.
//
// Description:
//
// When you call this operation, note the following items:
//
// - A block gateway is created and deployed. If you use the cache mode, the gateway must have an unused cache disk. If you use the write-through mode, a cache disk is not required.
//
// - You have an Object Storage Service (OSS) bucket.
//
// @param request - CreateGatewayBlockVolumeRequest
//
// @return CreateGatewayBlockVolumeResponse
func (client *Client) CreateGatewayBlockVolume(request *CreateGatewayBlockVolumeRequest) (_result *CreateGatewayBlockVolumeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateGatewayBlockVolumeResponse{}
	_body, _err := client.CreateGatewayBlockVolumeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a cache disk for a gateway.
//
// Description:
//
// ### Operation description
//
// When you call this operation, note the following items:
//
// - This operation is valid only for online gateways.
//
// - If the gateway uses the subscription billing method, this operation returns a buyURL. The cache disk is automatically created after you complete the payment.
//
// - If the gateway uses the pay-as-you-go billing method, this operation returns the ID of the task that creates the cache disk.
//
// @param request - CreateGatewayCacheDiskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateGatewayCacheDiskResponse
func (client *Client) CreateGatewayCacheDiskWithOptions(request *CreateGatewayCacheDiskRequest, runtime *dara.RuntimeOptions) (_result *CreateGatewayCacheDiskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CacheDiskCategory) {
		query["CacheDiskCategory"] = request.CacheDiskCategory
	}

	if !dara.IsNil(request.CacheDiskSizeInGB) {
		query["CacheDiskSizeInGB"] = request.CacheDiskSizeInGB
	}

	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.PerformanceLevel) {
		query["PerformanceLevel"] = request.PerformanceLevel
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateGatewayCacheDisk"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateGatewayCacheDiskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a cache disk for a gateway.
//
// Description:
//
// ### Operation description
//
// When you call this operation, note the following items:
//
// - This operation is valid only for online gateways.
//
// - If the gateway uses the subscription billing method, this operation returns a buyURL. The cache disk is automatically created after you complete the payment.
//
// - If the gateway uses the pay-as-you-go billing method, this operation returns the ID of the task that creates the cache disk.
//
// @param request - CreateGatewayCacheDiskRequest
//
// @return CreateGatewayCacheDiskResponse
func (client *Client) CreateGatewayCacheDisk(request *CreateGatewayCacheDiskRequest) (_result *CreateGatewayCacheDiskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateGatewayCacheDiskResponse{}
	_body, _err := client.CreateGatewayCacheDiskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a file share on a file gateway.
//
// Description:
//
// When you call this operation, take note of the following items:
//
// - A file gateway is deployed and has an unused cache disk.
//
// - You have an Object Storage Service (OSS) bucket.
//
// @param tmpReq - CreateGatewayFileShareRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateGatewayFileShareResponse
func (client *Client) CreateGatewayFileShareWithOptions(tmpReq *CreateGatewayFileShareRequest, runtime *dara.RuntimeOptions) (_result *CreateGatewayFileShareResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateGatewayFileShareShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.BucketInfos) {
		request.BucketInfosShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.BucketInfos, dara.String("BucketInfos"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AccessBasedEnumeration) {
		query["AccessBasedEnumeration"] = request.AccessBasedEnumeration
	}

	if !dara.IsNil(request.BackendLimit) {
		query["BackendLimit"] = request.BackendLimit
	}

	if !dara.IsNil(request.BindIPAddr) {
		query["BindIPAddr"] = request.BindIPAddr
	}

	if !dara.IsNil(request.Browsable) {
		query["Browsable"] = request.Browsable
	}

	if !dara.IsNil(request.BucketInfosShrink) {
		query["BucketInfos"] = request.BucketInfosShrink
	}

	if !dara.IsNil(request.BucketStub) {
		query["BucketStub"] = request.BucketStub
	}

	if !dara.IsNil(request.BypassCacheRead) {
		query["BypassCacheRead"] = request.BypassCacheRead
	}

	if !dara.IsNil(request.CacheMode) {
		query["CacheMode"] = request.CacheMode
	}

	if !dara.IsNil(request.ClientSideCmk) {
		query["ClientSideCmk"] = request.ClientSideCmk
	}

	if !dara.IsNil(request.ClientSideEncryption) {
		query["ClientSideEncryption"] = request.ClientSideEncryption
	}

	if !dara.IsNil(request.DirectIO) {
		query["DirectIO"] = request.DirectIO
	}

	if !dara.IsNil(request.DownloadLimit) {
		query["DownloadLimit"] = request.DownloadLimit
	}

	if !dara.IsNil(request.FastReclaim) {
		query["FastReclaim"] = request.FastReclaim
	}

	if !dara.IsNil(request.FrontendLimit) {
		query["FrontendLimit"] = request.FrontendLimit
	}

	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.IgnoreDelete) {
		query["IgnoreDelete"] = request.IgnoreDelete
	}

	if !dara.IsNil(request.InPlace) {
		query["InPlace"] = request.InPlace
	}

	if !dara.IsNil(request.KmsRotatePeriod) {
		query["KmsRotatePeriod"] = request.KmsRotatePeriod
	}

	if !dara.IsNil(request.LagPeriod) {
		query["LagPeriod"] = request.LagPeriod
	}

	if !dara.IsNil(request.LocalFilePath) {
		query["LocalFilePath"] = request.LocalFilePath
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.NfsV4Optimization) {
		query["NfsV4Optimization"] = request.NfsV4Optimization
	}

	if !dara.IsNil(request.OssBucketName) {
		query["OssBucketName"] = request.OssBucketName
	}

	if !dara.IsNil(request.OssBucketRegionId) {
		query["OssBucketRegionId"] = request.OssBucketRegionId
	}

	if !dara.IsNil(request.OssBucketSsl) {
		query["OssBucketSsl"] = request.OssBucketSsl
	}

	if !dara.IsNil(request.OssEndpoint) {
		query["OssEndpoint"] = request.OssEndpoint
	}

	if !dara.IsNil(request.PartialSyncPaths) {
		query["PartialSyncPaths"] = request.PartialSyncPaths
	}

	if !dara.IsNil(request.PathPrefix) {
		query["PathPrefix"] = request.PathPrefix
	}

	if !dara.IsNil(request.PollingInterval) {
		query["PollingInterval"] = request.PollingInterval
	}

	if !dara.IsNil(request.ReadOnlyClientList) {
		query["ReadOnlyClientList"] = request.ReadOnlyClientList
	}

	if !dara.IsNil(request.ReadOnlyUserList) {
		query["ReadOnlyUserList"] = request.ReadOnlyUserList
	}

	if !dara.IsNil(request.ReadWriteClientList) {
		query["ReadWriteClientList"] = request.ReadWriteClientList
	}

	if !dara.IsNil(request.ReadWriteUserList) {
		query["ReadWriteUserList"] = request.ReadWriteUserList
	}

	if !dara.IsNil(request.RemoteSync) {
		query["RemoteSync"] = request.RemoteSync
	}

	if !dara.IsNil(request.RemoteSyncDownload) {
		query["RemoteSyncDownload"] = request.RemoteSyncDownload
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.ServerSideAlgorithm) {
		query["ServerSideAlgorithm"] = request.ServerSideAlgorithm
	}

	if !dara.IsNil(request.ServerSideCmk) {
		query["ServerSideCmk"] = request.ServerSideCmk
	}

	if !dara.IsNil(request.ServerSideEncryption) {
		query["ServerSideEncryption"] = request.ServerSideEncryption
	}

	if !dara.IsNil(request.ShareProtocol) {
		query["ShareProtocol"] = request.ShareProtocol
	}

	if !dara.IsNil(request.Squash) {
		query["Squash"] = request.Squash
	}

	if !dara.IsNil(request.SupportArchive) {
		query["SupportArchive"] = request.SupportArchive
	}

	if !dara.IsNil(request.TransferAcceleration) {
		query["TransferAcceleration"] = request.TransferAcceleration
	}

	if !dara.IsNil(request.WindowsAcl) {
		query["WindowsAcl"] = request.WindowsAcl
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateGatewayFileShare"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateGatewayFileShareResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a file share on a file gateway.
//
// Description:
//
// When you call this operation, take note of the following items:
//
// - A file gateway is deployed and has an unused cache disk.
//
// - You have an Object Storage Service (OSS) bucket.
//
// @param request - CreateGatewayFileShareRequest
//
// @return CreateGatewayFileShareResponse
func (client *Client) CreateGatewayFileShare(request *CreateGatewayFileShareRequest) (_result *CreateGatewayFileShareResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateGatewayFileShareResponse{}
	_body, _err := client.CreateGatewayFileShareWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates gateway log monitoring.
//
// @param request - CreateGatewayLoggingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateGatewayLoggingResponse
func (client *Client) CreateGatewayLoggingWithOptions(request *CreateGatewayLoggingRequest, runtime *dara.RuntimeOptions) (_result *CreateGatewayLoggingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.SlsLogstore) {
		query["SlsLogstore"] = request.SlsLogstore
	}

	if !dara.IsNil(request.SlsProject) {
		query["SlsProject"] = request.SlsProject
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateGatewayLogging"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateGatewayLoggingResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates gateway log monitoring.
//
// @param request - CreateGatewayLoggingRequest
//
// @return CreateGatewayLoggingResponse
func (client *Client) CreateGatewayLogging(request *CreateGatewayLoggingRequest) (_result *CreateGatewayLoggingResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateGatewayLoggingResponse{}
	_body, _err := client.CreateGatewayLoggingWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds an SMB user to a file gateway.
//
// Description:
//
// When you call this operation, note the following items:
//
// - If your Cloud Storage Gateway is connected to an AD server, this operation fails. In this case, you can create an SMB user on the AD server.
//
// @param request - CreateGatewaySMBUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateGatewaySMBUserResponse
func (client *Client) CreateGatewaySMBUserWithOptions(request *CreateGatewaySMBUserRequest, runtime *dara.RuntimeOptions) (_result *CreateGatewaySMBUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.Password) {
		query["Password"] = request.Password
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.Username) {
		query["Username"] = request.Username
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateGatewaySMBUser"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateGatewaySMBUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds an SMB user to a file gateway.
//
// Description:
//
// When you call this operation, note the following items:
//
// - If your Cloud Storage Gateway is connected to an AD server, this operation fails. In this case, you can create an SMB user on the AD server.
//
// @param request - CreateGatewaySMBUserRequest
//
// @return CreateGatewaySMBUserResponse
func (client *Client) CreateGatewaySMBUser(request *CreateGatewaySMBUserRequest) (_result *CreateGatewaySMBUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateGatewaySMBUserResponse{}
	_body, _err := client.CreateGatewaySMBUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a gateway cluster.
//
// @param request - CreateStorageBundleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateStorageBundleResponse
func (client *Client) CreateStorageBundleWithOptions(request *CreateStorageBundleRequest, runtime *dara.RuntimeOptions) (_result *CreateStorageBundleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BackendBucketRegionId) {
		query["BackendBucketRegionId"] = request.BackendBucketRegionId
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateStorageBundle"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateStorageBundleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a gateway cluster.
//
// @param request - CreateStorageBundleRequest
//
// @return CreateStorageBundleResponse
func (client *Client) CreateStorageBundle(request *CreateStorageBundleRequest) (_result *CreateStorageBundleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateStorageBundleResponse{}
	_body, _err := client.CreateStorageBundleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a specified express synchronization group.
//
// @param request - DeleteExpressSyncRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteExpressSyncResponse
func (client *Client) DeleteExpressSyncWithOptions(request *DeleteExpressSyncRequest, runtime *dara.RuntimeOptions) (_result *DeleteExpressSyncResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ExpressSyncId) {
		query["ExpressSyncId"] = request.ExpressSyncId
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteExpressSync"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteExpressSyncResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a specified express synchronization group.
//
// @param request - DeleteExpressSyncRequest
//
// @return DeleteExpressSyncResponse
func (client *Client) DeleteExpressSync(request *DeleteExpressSyncRequest) (_result *DeleteExpressSyncResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteExpressSyncResponse{}
	_body, _err := client.DeleteExpressSyncWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a pay-as-you-go gateway from its associated cluster.
//
// Description:
//
// ### Operation description
//
// Take note of the following when you invoke this operation:
//
// - You can delete only pay-as-you-go gateways.
//
// - You can delete only gateways that are in the initialization (Initialized), Activated, Running, Unknown, Failed, or Stopped state.
//
// - If you have deleted the instance in the Cloud Storage Gateway console but the instance is still displayed in the Resource Management console, this may be caused by cached information or synchronization delays. Wait a moment for the system to automatically update the status. If the status is not updated after a long time, try refreshing the page or wait for automatic synchronization.
//
//	Warning: Deleting a gateway causes a break in your business and data synchronization. Proceed with caution.
//
// @param request - DeleteGatewayRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteGatewayResponse
func (client *Client) DeleteGatewayWithOptions(request *DeleteGatewayRequest, runtime *dara.RuntimeOptions) (_result *DeleteGatewayResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.ReasonDetail) {
		query["ReasonDetail"] = request.ReasonDetail
	}

	if !dara.IsNil(request.ReasonType) {
		query["ReasonType"] = request.ReasonType
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteGateway"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteGatewayResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a pay-as-you-go gateway from its associated cluster.
//
// Description:
//
// ### Operation description
//
// Take note of the following when you invoke this operation:
//
// - You can delete only pay-as-you-go gateways.
//
// - You can delete only gateways that are in the initialization (Initialized), Activated, Running, Unknown, Failed, or Stopped state.
//
// - If you have deleted the instance in the Cloud Storage Gateway console but the instance is still displayed in the Resource Management console, this may be caused by cached information or synchronization delays. Wait a moment for the system to automatically update the status. If the status is not updated after a long time, try refreshing the page or wait for automatic synchronization.
//
//	Warning: Deleting a gateway causes a break in your business and data synchronization. Proceed with caution.
//
// @param request - DeleteGatewayRequest
//
// @return DeleteGatewayResponse
func (client *Client) DeleteGateway(request *DeleteGatewayRequest) (_result *DeleteGatewayResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteGatewayResponse{}
	_body, _err := client.DeleteGatewayWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a specified block volume of a block gateway.
//
// @param request - DeleteGatewayBlockVolumesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteGatewayBlockVolumesResponse
func (client *Client) DeleteGatewayBlockVolumesWithOptions(request *DeleteGatewayBlockVolumesRequest, runtime *dara.RuntimeOptions) (_result *DeleteGatewayBlockVolumesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.IndexId) {
		query["IndexId"] = request.IndexId
	}

	if !dara.IsNil(request.IsSourceDeletion) {
		query["IsSourceDeletion"] = request.IsSourceDeletion
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteGatewayBlockVolumes"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteGatewayBlockVolumesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a specified block volume of a block gateway.
//
// @param request - DeleteGatewayBlockVolumesRequest
//
// @return DeleteGatewayBlockVolumesResponse
func (client *Client) DeleteGatewayBlockVolumes(request *DeleteGatewayBlockVolumesRequest) (_result *DeleteGatewayBlockVolumesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteGatewayBlockVolumesResponse{}
	_body, _err := client.DeleteGatewayBlockVolumesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a cache disk from a file gateway.
//
// Description:
//
// When you call this operation, take note of the following items:
//
// - This operation is valid only for online gateways.
//
// - You can delete only pay-as-you-go cache disks.
//
// @param request - DeleteGatewayCacheDiskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteGatewayCacheDiskResponse
func (client *Client) DeleteGatewayCacheDiskWithOptions(request *DeleteGatewayCacheDiskRequest, runtime *dara.RuntimeOptions) (_result *DeleteGatewayCacheDiskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CacheId) {
		query["CacheId"] = request.CacheId
	}

	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.LocalFilePath) {
		query["LocalFilePath"] = request.LocalFilePath
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteGatewayCacheDisk"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteGatewayCacheDiskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a cache disk from a file gateway.
//
// Description:
//
// When you call this operation, take note of the following items:
//
// - This operation is valid only for online gateways.
//
// - You can delete only pay-as-you-go cache disks.
//
// @param request - DeleteGatewayCacheDiskRequest
//
// @return DeleteGatewayCacheDiskResponse
func (client *Client) DeleteGatewayCacheDisk(request *DeleteGatewayCacheDiskRequest) (_result *DeleteGatewayCacheDiskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteGatewayCacheDiskResponse{}
	_body, _err := client.DeleteGatewayCacheDiskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes one or more file shares from a file gateway.
//
// Description:
//
// ### Description
//
//	Warning:
//
// - Deleting a file share interrupts services and data synchronization. Use this operation with caution.
//
// - Before you delete a Network File System (NFS) share, unmount it from the client. If you delete the share or the gateway before you unmount it, the mount target cannot be unmounted. Subsequent operations on the mount directory will freeze or become unresponsive.
//
// - Deleting a file share does not stop billing for the gateway. If you no longer need the gateway, call the [DeleteGateway](https://help.aliyun.com/zh/csg/developer-reference/api-sgw-2018-05-11-deletegateway?spm=a2c4g.11186623.help-menu-53923.d_5_1_3_1_3.15947491Vl7Ja9\\&scm=20140722.H_2874297._.OR_help-T_cn~zh-V_1) operation to delete the gateway and avoid further charges.
//
// @param request - DeleteGatewayFileSharesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteGatewayFileSharesResponse
func (client *Client) DeleteGatewayFileSharesWithOptions(request *DeleteGatewayFileSharesRequest, runtime *dara.RuntimeOptions) (_result *DeleteGatewayFileSharesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Force) {
		query["Force"] = request.Force
	}

	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.IndexId) {
		query["IndexId"] = request.IndexId
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteGatewayFileShares"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteGatewayFileSharesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes one or more file shares from a file gateway.
//
// Description:
//
// ### Description
//
//	Warning:
//
// - Deleting a file share interrupts services and data synchronization. Use this operation with caution.
//
// - Before you delete a Network File System (NFS) share, unmount it from the client. If you delete the share or the gateway before you unmount it, the mount target cannot be unmounted. Subsequent operations on the mount directory will freeze or become unresponsive.
//
// - Deleting a file share does not stop billing for the gateway. If you no longer need the gateway, call the [DeleteGateway](https://help.aliyun.com/zh/csg/developer-reference/api-sgw-2018-05-11-deletegateway?spm=a2c4g.11186623.help-menu-53923.d_5_1_3_1_3.15947491Vl7Ja9\\&scm=20140722.H_2874297._.OR_help-T_cn~zh-V_1) operation to delete the gateway and avoid further charges.
//
// @param request - DeleteGatewayFileSharesRequest
//
// @return DeleteGatewayFileSharesResponse
func (client *Client) DeleteGatewayFileShares(request *DeleteGatewayFileSharesRequest) (_result *DeleteGatewayFileSharesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteGatewayFileSharesResponse{}
	_body, _err := client.DeleteGatewayFileSharesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes gateway log monitoring.
//
// Description:
//
// ### Operation description
//
// Take note of the following items when you call this operation:
//
// - If you no longer need the log monitoring feature, you can call this operation to delete the specified log monitoring.
//
// - Make sure that you have created a Cloud Storage Gateway and created gateway log monitoring.
//
//   - You can delete gateway log monitoring only when its status is Enabled or Disabled.
//
//     <props="china">- You can call the [DescribeGatewayLogging](https://www.alibabacloud.com/help/en/csg/developer-reference/api-describegatewaylogging) operation to query the status of gateway log monitoring.<props="intl">- You can call the [DescribeGatewayLogging](https://www.alibabacloud.com/help/zh/csg/developer-reference/api-describegatewaylogging?spm=a2c63.p38356.0.0.19107582L1BU5t) operation to query the status of gateway log monitoring.
//
// @param request - DeleteGatewayLoggingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteGatewayLoggingResponse
func (client *Client) DeleteGatewayLoggingWithOptions(request *DeleteGatewayLoggingRequest, runtime *dara.RuntimeOptions) (_result *DeleteGatewayLoggingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteGatewayLogging"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteGatewayLoggingResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes gateway log monitoring.
//
// Description:
//
// ### Operation description
//
// Take note of the following items when you call this operation:
//
// - If you no longer need the log monitoring feature, you can call this operation to delete the specified log monitoring.
//
// - Make sure that you have created a Cloud Storage Gateway and created gateway log monitoring.
//
//   - You can delete gateway log monitoring only when its status is Enabled or Disabled.
//
//     <props="china">- You can call the [DescribeGatewayLogging](https://www.alibabacloud.com/help/en/csg/developer-reference/api-describegatewaylogging) operation to query the status of gateway log monitoring.<props="intl">- You can call the [DescribeGatewayLogging](https://www.alibabacloud.com/help/zh/csg/developer-reference/api-describegatewaylogging?spm=a2c63.p38356.0.0.19107582L1BU5t) operation to query the status of gateway log monitoring.
//
// @param request - DeleteGatewayLoggingRequest
//
// @return DeleteGatewayLoggingResponse
func (client *Client) DeleteGatewayLogging(request *DeleteGatewayLoggingRequest) (_result *DeleteGatewayLoggingResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteGatewayLoggingResponse{}
	_body, _err := client.DeleteGatewayLoggingWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a specified SMB user from a file gateway.
//
// Description:
//
// When you call this operation, note the following items:
//
// - Make sure that you have created a Cloud Storage Gateway. If you have not created one, you can call the CreateGateway operation to create a Cloud Storage Gateway.
//
// - If your Cloud Storage Gateway is connected to an AD server, this operation will fail. In this case, you can delete the SMB user on the AD server.
//
// @param request - DeleteGatewaySMBUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteGatewaySMBUserResponse
func (client *Client) DeleteGatewaySMBUserWithOptions(request *DeleteGatewaySMBUserRequest, runtime *dara.RuntimeOptions) (_result *DeleteGatewaySMBUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.Username) {
		query["Username"] = request.Username
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteGatewaySMBUser"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteGatewaySMBUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a specified SMB user from a file gateway.
//
// Description:
//
// When you call this operation, note the following items:
//
// - Make sure that you have created a Cloud Storage Gateway. If you have not created one, you can call the CreateGateway operation to create a Cloud Storage Gateway.
//
// - If your Cloud Storage Gateway is connected to an AD server, this operation will fail. In this case, you can delete the SMB user on the AD server.
//
// @param request - DeleteGatewaySMBUserRequest
//
// @return DeleteGatewaySMBUserResponse
func (client *Client) DeleteGatewaySMBUser(request *DeleteGatewaySMBUserRequest) (_result *DeleteGatewaySMBUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteGatewaySMBUserResponse{}
	_body, _err := client.DeleteGatewaySMBUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a specified gateway cluster. If the gateway cluster contains online or offline cloud storage gateways, delete all gateways before deleting the gateway cluster.
//
// @param request - DeleteStorageBundleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteStorageBundleResponse
func (client *Client) DeleteStorageBundleWithOptions(request *DeleteStorageBundleRequest, runtime *dara.RuntimeOptions) (_result *DeleteStorageBundleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.StorageBundleId) {
		query["StorageBundleId"] = request.StorageBundleId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteStorageBundle"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteStorageBundleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a specified gateway cluster. If the gateway cluster contains online or offline cloud storage gateways, delete all gateways before deleting the gateway cluster.
//
// @param request - DeleteStorageBundleRequest
//
// @return DeleteStorageBundleResponse
func (client *Client) DeleteStorageBundle(request *DeleteStorageBundleRequest) (_result *DeleteStorageBundleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteStorageBundleResponse{}
	_body, _err := client.DeleteStorageBundleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// You can call the DeployGateway operation to deploy a pay-as-you-go gateway.
//
// Description:
//
// When you call this operation, note the following:
//
// - This operation supports only pay-as-you-go cloud-based file gateways.
//
// - You can deploy only cloud-based file gateways that are in the Initialized status.
//
// - After the gateway is deployed, you can call the DescribeGateway operation to query the status of the gateway. The gateway is successfully deployed if its status is Running.
//
// @param request - DeployGatewayRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeployGatewayResponse
func (client *Client) DeployGatewayWithOptions(request *DeployGatewayRequest, runtime *dara.RuntimeOptions) (_result *DeployGatewayResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayClass) {
		query["GatewayClass"] = request.GatewayClass
	}

	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeployGateway"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeployGatewayResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// You can call the DeployGateway operation to deploy a pay-as-you-go gateway.
//
// Description:
//
// When you call this operation, note the following:
//
// - This operation supports only pay-as-you-go cloud-based file gateways.
//
// - You can deploy only cloud-based file gateways that are in the Initialized status.
//
// - After the gateway is deployed, you can call the DescribeGateway operation to query the status of the gateway. The gateway is successfully deployed if its status is Running.
//
// @param request - DeployGatewayRequest
//
// @return DeployGatewayResponse
func (client *Client) DeployGateway(request *DeployGatewayRequest) (_result *DeployGatewayResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeployGatewayResponse{}
	_body, _err := client.DeployGatewayWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the account configuration information.
//
// @param request - DescribeAccountConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAccountConfigResponse
func (client *Client) DescribeAccountConfigWithOptions(request *DescribeAccountConfigRequest, runtime *dara.RuntimeOptions) (_result *DescribeAccountConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAccountConfig"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAccountConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the account configuration information.
//
// @param request - DescribeAccountConfigRequest
//
// @return DescribeAccountConfigResponse
func (client *Client) DescribeAccountConfig(request *DescribeAccountConfigRequest) (_result *DescribeAccountConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAccountConfigResponse{}
	_body, _err := client.DescribeAccountConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries for shares that are associated with an express synchronization group or can be added to the group. The returned information includes details such as the gateway name, cluster ID, and share name.
//
// @param request - DescribeExpressSyncSharesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeExpressSyncSharesResponse
func (client *Client) DescribeExpressSyncSharesWithOptions(request *DescribeExpressSyncSharesRequest, runtime *dara.RuntimeOptions) (_result *DescribeExpressSyncSharesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ExpressSyncIds) {
		query["ExpressSyncIds"] = request.ExpressSyncIds
	}

	if !dara.IsNil(request.IsExternal) {
		query["IsExternal"] = request.IsExternal
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeExpressSyncShares"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeExpressSyncSharesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries for shares that are associated with an express synchronization group or can be added to the group. The returned information includes details such as the gateway name, cluster ID, and share name.
//
// @param request - DescribeExpressSyncSharesRequest
//
// @return DescribeExpressSyncSharesResponse
func (client *Client) DescribeExpressSyncShares(request *DescribeExpressSyncSharesRequest) (_result *DescribeExpressSyncSharesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeExpressSyncSharesResponse{}
	_body, _err := client.DescribeExpressSyncSharesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of express synchronization groups, including the express synchronization group name, express synchronization group ID, and bucket name.
//
// @param request - DescribeExpressSyncsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeExpressSyncsResponse
func (client *Client) DescribeExpressSyncsWithOptions(request *DescribeExpressSyncsRequest, runtime *dara.RuntimeOptions) (_result *DescribeExpressSyncsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BucketName) {
		query["BucketName"] = request.BucketName
	}

	if !dara.IsNil(request.BucketPrefix) {
		query["BucketPrefix"] = request.BucketPrefix
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeExpressSyncs"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeExpressSyncsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of express synchronization groups, including the express synchronization group name, express synchronization group ID, and bucket name.
//
// @param request - DescribeExpressSyncsRequest
//
// @return DescribeExpressSyncsResponse
func (client *Client) DescribeExpressSyncs(request *DescribeExpressSyncsRequest) (_result *DescribeExpressSyncsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeExpressSyncsResponse{}
	_body, _err := client.DescribeExpressSyncsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the basic information of a specified gateway, including details such as the gateway status and type.
//
// Description:
//
// ### Operation description
//
// Take note of the following items when you call this operation:
//
// <props="china">- Make sure that you fully understand the billing methods and [pricing](https://www.aliyun.com/price/product?spm=5176.144914.752642.btn2.1fea7d70I6QIr5&aly_as=C81M1m5N#/hcs_sgw/detail) of Cloud Storage Gateway before calling this operation.
//
// <props="intl">- Make sure that you fully understand the billing methods and pricing of Cloud Storage Gateway before calling this operation.
//
// - If you need to purchase a gateway, you can use the purchase URL or renewal URL returned by this operation to purchase or renew the gateway.
//
// @param request - DescribeGatewayRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeGatewayResponse
func (client *Client) DescribeGatewayWithOptions(request *DescribeGatewayRequest, runtime *dara.RuntimeOptions) (_result *DescribeGatewayResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeGateway"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeGatewayResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the basic information of a specified gateway, including details such as the gateway status and type.
//
// Description:
//
// ### Operation description
//
// Take note of the following items when you call this operation:
//
// <props="china">- Make sure that you fully understand the billing methods and [pricing](https://www.aliyun.com/price/product?spm=5176.144914.752642.btn2.1fea7d70I6QIr5&aly_as=C81M1m5N#/hcs_sgw/detail) of Cloud Storage Gateway before calling this operation.
//
// <props="intl">- Make sure that you fully understand the billing methods and pricing of Cloud Storage Gateway before calling this operation.
//
// - If you need to purchase a gateway, you can use the purchase URL or renewal URL returned by this operation to purchase or renew the gateway.
//
// @param request - DescribeGatewayRequest
//
// @return DescribeGatewayResponse
func (client *Client) DescribeGateway(request *DescribeGatewayRequest) (_result *DescribeGatewayResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeGatewayResponse{}
	_body, _err := client.DescribeGatewayWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the AD server information configured on the gateway.
//
// @param request - DescribeGatewayADInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeGatewayADInfoResponse
func (client *Client) DescribeGatewayADInfoWithOptions(request *DescribeGatewayADInfoRequest, runtime *dara.RuntimeOptions) (_result *DescribeGatewayADInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeGatewayADInfo"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeGatewayADInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the AD server information configured on the gateway.
//
// @param request - DescribeGatewayADInfoRequest
//
// @return DescribeGatewayADInfoResponse
func (client *Client) DescribeGatewayADInfo(request *DescribeGatewayADInfoRequest) (_result *DescribeGatewayADInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeGatewayADInfoResponse{}
	_body, _err := client.DescribeGatewayADInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries details about iSCSI gateway volumes, such as operation status, data transfer, address, capacity, port, CHAP, OSS Bucket SSL, LUN ID, and volume status.
//
// Description:
//
// **
//
// @param request - DescribeGatewayBlockVolumesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeGatewayBlockVolumesResponse
func (client *Client) DescribeGatewayBlockVolumesWithOptions(request *DescribeGatewayBlockVolumesRequest, runtime *dara.RuntimeOptions) (_result *DescribeGatewayBlockVolumesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.IndexId) {
		query["IndexId"] = request.IndexId
	}

	if !dara.IsNil(request.Refresh) {
		query["Refresh"] = request.Refresh
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeGatewayBlockVolumes"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeGatewayBlockVolumesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries details about iSCSI gateway volumes, such as operation status, data transfer, address, capacity, port, CHAP, OSS Bucket SSL, LUN ID, and volume status.
//
// Description:
//
// **
//
// @param request - DescribeGatewayBlockVolumesRequest
//
// @return DescribeGatewayBlockVolumesResponse
func (client *Client) DescribeGatewayBlockVolumes(request *DescribeGatewayBlockVolumesRequest) (_result *DescribeGatewayBlockVolumesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeGatewayBlockVolumesResponse{}
	_body, _err := client.DescribeGatewayBlockVolumesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries information about cache disks, such as size and type.
//
// Description:
//
// ### Description
//
// Before you call this operation, note the following:
//
// <props="china">
//
// - Make sure that you understand the billing methods and [prices](https://www.aliyun.com/price/product?spm=5176.144914.752642.btn2.1fea7d70I6QIr5\\&aly_as=C81M1m5N#/hcs_sgw/detail) of Cloud Storage Gateway.
//
// <props="intl">
//
// - Make sure that you understand the billing methods and prices of Cloud Storage Gateway.
//
// - You can use the renewal link that is returned by this operation to renew your gateway.
//
// @param request - DescribeGatewayCachesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeGatewayCachesResponse
func (client *Client) DescribeGatewayCachesWithOptions(request *DescribeGatewayCachesRequest, runtime *dara.RuntimeOptions) (_result *DescribeGatewayCachesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeGatewayCaches"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeGatewayCachesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries information about cache disks, such as size and type.
//
// Description:
//
// ### Description
//
// Before you call this operation, note the following:
//
// <props="china">
//
// - Make sure that you understand the billing methods and [prices](https://www.aliyun.com/price/product?spm=5176.144914.752642.btn2.1fea7d70I6QIr5\\&aly_as=C81M1m5N#/hcs_sgw/detail) of Cloud Storage Gateway.
//
// <props="intl">
//
// - Make sure that you understand the billing methods and prices of Cloud Storage Gateway.
//
// - You can use the renewal link that is returned by this operation to renew your gateway.
//
// @param request - DescribeGatewayCachesRequest
//
// @return DescribeGatewayCachesResponse
func (client *Client) DescribeGatewayCaches(request *DescribeGatewayCachesRequest) (_result *DescribeGatewayCachesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeGatewayCachesResponse{}
	_body, _err := client.DescribeGatewayCachesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the available gateway categories.
//
// @param request - DescribeGatewayCategoriesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeGatewayCategoriesResponse
func (client *Client) DescribeGatewayCategoriesWithOptions(request *DescribeGatewayCategoriesRequest, runtime *dara.RuntimeOptions) (_result *DescribeGatewayCategoriesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayLocation) {
		query["GatewayLocation"] = request.GatewayLocation
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeGatewayCategories"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeGatewayCategoriesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the available gateway categories.
//
// @param request - DescribeGatewayCategoriesRequest
//
// @return DescribeGatewayCategoriesResponse
func (client *Client) DescribeGatewayCategories(request *DescribeGatewayCategoriesRequest) (_result *DescribeGatewayCategoriesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeGatewayCategoriesResponse{}
	_body, _err := client.DescribeGatewayCategoriesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries available gateway editions.
//
// @param request - DescribeGatewayClassesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeGatewayClassesResponse
func (client *Client) DescribeGatewayClassesWithOptions(request *DescribeGatewayClassesRequest, runtime *dara.RuntimeOptions) (_result *DescribeGatewayClassesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeGatewayClasses"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeGatewayClassesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries available gateway editions.
//
// @param request - DescribeGatewayClassesRequest
//
// @return DescribeGatewayClassesResponse
func (client *Client) DescribeGatewayClasses(request *DescribeGatewayClassesRequest) (_result *DescribeGatewayClassesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeGatewayClassesResponse{}
	_body, _err := client.DescribeGatewayClassesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// You can call the DescribeGatewayDNS operation to query the DNS servers that are configured on a gateway.
//
// @param request - DescribeGatewayDNSRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeGatewayDNSResponse
func (client *Client) DescribeGatewayDNSWithOptions(request *DescribeGatewayDNSRequest, runtime *dara.RuntimeOptions) (_result *DescribeGatewayDNSResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeGatewayDNS"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeGatewayDNSResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// You can call the DescribeGatewayDNS operation to query the DNS servers that are configured on a gateway.
//
// @param request - DescribeGatewayDNSRequest
//
// @return DescribeGatewayDNSResponse
func (client *Client) DescribeGatewayDNS(request *DescribeGatewayDNSRequest) (_result *DescribeGatewayDNSResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeGatewayDNSResponse{}
	_body, _err := client.DescribeGatewayDNSWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the configuration information of file shares on a file gateway.
//
// @param request - DescribeGatewayFileSharesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeGatewayFileSharesResponse
func (client *Client) DescribeGatewayFileSharesWithOptions(request *DescribeGatewayFileSharesRequest, runtime *dara.RuntimeOptions) (_result *DescribeGatewayFileSharesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.IndexId) {
		query["IndexId"] = request.IndexId
	}

	if !dara.IsNil(request.Refresh) {
		query["Refresh"] = request.Refresh
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeGatewayFileShares"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeGatewayFileSharesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the configuration information of file shares on a file gateway.
//
// @param request - DescribeGatewayFileSharesRequest
//
// @return DescribeGatewayFileSharesResponse
func (client *Client) DescribeGatewayFileShares(request *DescribeGatewayFileSharesRequest) (_result *DescribeGatewayFileSharesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeGatewayFileSharesResponse{}
	_body, _err := client.DescribeGatewayFileSharesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the status of a single file in a file gateway\\"s file share.
//
// @param request - DescribeGatewayFileStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeGatewayFileStatusResponse
func (client *Client) DescribeGatewayFileStatusWithOptions(request *DescribeGatewayFileStatusRequest, runtime *dara.RuntimeOptions) (_result *DescribeGatewayFileStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FilePath) {
		query["FilePath"] = request.FilePath
	}

	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.IndexId) {
		query["IndexId"] = request.IndexId
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeGatewayFileStatus"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeGatewayFileStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the status of a single file in a file gateway\\"s file share.
//
// @param request - DescribeGatewayFileStatusRequest
//
// @return DescribeGatewayFileStatusResponse
func (client *Client) DescribeGatewayFileStatus(request *DescribeGatewayFileStatusRequest) (_result *DescribeGatewayFileStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeGatewayFileStatusResponse{}
	_body, _err := client.DescribeGatewayFileStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries information about on-premises gateway images, including the names and descriptions of the images.
//
// @param request - DescribeGatewayImagesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeGatewayImagesResponse
func (client *Client) DescribeGatewayImagesWithOptions(request *DescribeGatewayImagesRequest, runtime *dara.RuntimeOptions) (_result *DescribeGatewayImagesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeGatewayImages"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeGatewayImagesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries information about on-premises gateway images, including the names and descriptions of the images.
//
// @param request - DescribeGatewayImagesRequest
//
// @return DescribeGatewayImagesResponse
func (client *Client) DescribeGatewayImages(request *DescribeGatewayImagesRequest) (_result *DescribeGatewayImagesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeGatewayImagesResponse{}
	_body, _err := client.DescribeGatewayImagesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of gateway locations.
//
// @param request - DescribeGatewayLocationsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeGatewayLocationsResponse
func (client *Client) DescribeGatewayLocationsWithOptions(request *DescribeGatewayLocationsRequest, runtime *dara.RuntimeOptions) (_result *DescribeGatewayLocationsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeGatewayLocations"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeGatewayLocationsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of gateway locations.
//
// @param request - DescribeGatewayLocationsRequest
//
// @return DescribeGatewayLocationsResponse
func (client *Client) DescribeGatewayLocations(request *DescribeGatewayLocationsRequest) (_result *DescribeGatewayLocationsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeGatewayLocationsResponse{}
	_body, _err := client.DescribeGatewayLocationsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the logging configurations of a gateway, including the logging status, Simple Log Service (SLS) project name, and Logstore name.
//
// @param request - DescribeGatewayLoggingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeGatewayLoggingResponse
func (client *Client) DescribeGatewayLoggingWithOptions(request *DescribeGatewayLoggingRequest, runtime *dara.RuntimeOptions) (_result *DescribeGatewayLoggingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeGatewayLogging"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeGatewayLoggingResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the logging configurations of a gateway, including the logging status, Simple Log Service (SLS) project name, and Logstore name.
//
// @param request - DescribeGatewayLoggingRequest
//
// @return DescribeGatewayLoggingResponse
func (client *Client) DescribeGatewayLogging(request *DescribeGatewayLoggingRequest) (_result *DescribeGatewayLoggingResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeGatewayLoggingResponse{}
	_body, _err := client.DescribeGatewayLoggingWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the upgradable specifications of an online gateway.
//
// @param request - DescribeGatewayModificationClassesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeGatewayModificationClassesResponse
func (client *Client) DescribeGatewayModificationClassesWithOptions(request *DescribeGatewayModificationClassesRequest, runtime *dara.RuntimeOptions) (_result *DescribeGatewayModificationClassesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeGatewayModificationClasses"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeGatewayModificationClassesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the upgradable specifications of an online gateway.
//
// @param request - DescribeGatewayModificationClassesRequest
//
// @return DescribeGatewayModificationClassesResponse
func (client *Client) DescribeGatewayModificationClasses(request *DescribeGatewayModificationClassesRequest) (_result *DescribeGatewayModificationClassesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeGatewayModificationClassesResponse{}
	_body, _err := client.DescribeGatewayModificationClassesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the NFS clients for a file gateway.
//
// @param request - DescribeGatewayNFSClientsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeGatewayNFSClientsResponse
func (client *Client) DescribeGatewayNFSClientsWithOptions(request *DescribeGatewayNFSClientsRequest, runtime *dara.RuntimeOptions) (_result *DescribeGatewayNFSClientsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeGatewayNFSClients"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeGatewayNFSClientsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the NFS clients for a file gateway.
//
// @param request - DescribeGatewayNFSClientsRequest
//
// @return DescribeGatewayNFSClientsResponse
func (client *Client) DescribeGatewayNFSClients(request *DescribeGatewayNFSClientsRequest) (_result *DescribeGatewayNFSClientsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeGatewayNFSClientsResponse{}
	_body, _err := client.DescribeGatewayNFSClientsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of SMB-mounted clients in a file gateway.
//
// @param request - DescribeGatewaySMBClientsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeGatewaySMBClientsResponse
func (client *Client) DescribeGatewaySMBClientsWithOptions(request *DescribeGatewaySMBClientsRequest, runtime *dara.RuntimeOptions) (_result *DescribeGatewaySMBClientsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeGatewaySMBClients"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeGatewaySMBClientsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of SMB-mounted clients in a file gateway.
//
// @param request - DescribeGatewaySMBClientsRequest
//
// @return DescribeGatewaySMBClientsResponse
func (client *Client) DescribeGatewaySMBClients(request *DescribeGatewaySMBClientsRequest) (_result *DescribeGatewaySMBClientsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeGatewaySMBClientsResponse{}
	_body, _err := client.DescribeGatewaySMBClientsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the SMB security level configuration of a gateway.
//
// @param request - DescribeGatewaySMBSecurityStrategyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeGatewaySMBSecurityStrategyResponse
func (client *Client) DescribeGatewaySMBSecurityStrategyWithOptions(request *DescribeGatewaySMBSecurityStrategyRequest, runtime *dara.RuntimeOptions) (_result *DescribeGatewaySMBSecurityStrategyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeGatewaySMBSecurityStrategy"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeGatewaySMBSecurityStrategyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the SMB security level configuration of a gateway.
//
// @param request - DescribeGatewaySMBSecurityStrategyRequest
//
// @return DescribeGatewaySMBSecurityStrategyResponse
func (client *Client) DescribeGatewaySMBSecurityStrategy(request *DescribeGatewaySMBSecurityStrategyRequest) (_result *DescribeGatewaySMBSecurityStrategyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeGatewaySMBSecurityStrategyResponse{}
	_body, _err := client.DescribeGatewaySMBSecurityStrategyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of SMB usernames on a file gateway.
//
// Description:
//
// When you call this operation, note the following:
//
// - If you have added an Active Directory (AD) server to your Cloud Storage Gateway, this operation returns the list of SMB users on the server.
//
// @param request - DescribeGatewaySMBUsersRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeGatewaySMBUsersResponse
func (client *Client) DescribeGatewaySMBUsersWithOptions(request *DescribeGatewaySMBUsersRequest, runtime *dara.RuntimeOptions) (_result *DescribeGatewaySMBUsersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeGatewaySMBUsers"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeGatewaySMBUsersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of SMB usernames on a file gateway.
//
// Description:
//
// When you call this operation, note the following:
//
// - If you have added an Active Directory (AD) server to your Cloud Storage Gateway, this operation returns the list of SMB users on the server.
//
// @param request - DescribeGatewaySMBUsersRequest
//
// @return DescribeGatewaySMBUsersResponse
func (client *Client) DescribeGatewaySMBUsers(request *DescribeGatewaySMBUsersRequest) (_result *DescribeGatewaySMBUsersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeGatewaySMBUsersResponse{}
	_body, _err := client.DescribeGatewaySMBUsersWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the available gateway types for a specified location.
//
// @param request - DescribeGatewayTypesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeGatewayTypesResponse
func (client *Client) DescribeGatewayTypesWithOptions(request *DescribeGatewayTypesRequest, runtime *dara.RuntimeOptions) (_result *DescribeGatewayTypesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayLocation) {
		query["GatewayLocation"] = request.GatewayLocation
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeGatewayTypes"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeGatewayTypesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the available gateway types for a specified location.
//
// @param request - DescribeGatewayTypesRequest
//
// @return DescribeGatewayTypesResponse
func (client *Client) DescribeGatewayTypes(request *DescribeGatewayTypesRequest) (_result *DescribeGatewayTypesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeGatewayTypesResponse{}
	_body, _err := client.DescribeGatewayTypesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of gateways, including the gateway IDs and gateway names.
//
// @param request - DescribeGatewaysRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeGatewaysResponse
func (client *Client) DescribeGatewaysWithOptions(request *DescribeGatewaysRequest, runtime *dara.RuntimeOptions) (_result *DescribeGatewaysResponse, _err error) {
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

	if !dara.IsNil(request.ResourceRegionId) {
		query["ResourceRegionId"] = request.ResourceRegionId
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.StorageBundleId) {
		query["StorageBundleId"] = request.StorageBundleId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeGateways"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeGatewaysResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of gateways, including the gateway IDs and gateway names.
//
// @param request - DescribeGatewaysRequest
//
// @return DescribeGatewaysResponse
func (client *Client) DescribeGateways(request *DescribeGatewaysRequest) (_result *DescribeGatewaysResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeGatewaysResponse{}
	_body, _err := client.DescribeGatewaysWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// You can call the DescribeRegions operation to query the valid regions for gateways.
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
	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeRegions"),
		Version:     dara.String("2018-05-11"),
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
// You can call the DescribeRegions operation to query the valid regions for gateways.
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
// Queries information about a gateway cluster, including its region, timestamp, name, and description.
//
// @param request - DescribeStorageBundleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeStorageBundleResponse
func (client *Client) DescribeStorageBundleWithOptions(request *DescribeStorageBundleRequest, runtime *dara.RuntimeOptions) (_result *DescribeStorageBundleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.StorageBundleId) {
		query["StorageBundleId"] = request.StorageBundleId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeStorageBundle"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeStorageBundleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries information about a gateway cluster, including its region, timestamp, name, and description.
//
// @param request - DescribeStorageBundleRequest
//
// @return DescribeStorageBundleResponse
func (client *Client) DescribeStorageBundle(request *DescribeStorageBundleRequest) (_result *DescribeStorageBundleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeStorageBundleResponse{}
	_body, _err := client.DescribeStorageBundleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries information about storage bundles, including their names, descriptions, and creation time.
//
// @param request - DescribeStorageBundlesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeStorageBundlesResponse
func (client *Client) DescribeStorageBundlesWithOptions(request *DescribeStorageBundlesRequest, runtime *dara.RuntimeOptions) (_result *DescribeStorageBundlesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BackendBucketRegionId) {
		query["BackendBucketRegionId"] = request.BackendBucketRegionId
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeStorageBundles"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeStorageBundlesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries information about storage bundles, including their names, descriptions, and creation time.
//
// @param request - DescribeStorageBundlesRequest
//
// @return DescribeStorageBundlesResponse
func (client *Client) DescribeStorageBundles(request *DescribeStorageBundlesRequest) (_result *DescribeStorageBundlesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeStorageBundlesResponse{}
	_body, _err := client.DescribeStorageBundlesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a specified task, including the task progress and name.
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
	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.TargetId) {
		query["TargetId"] = request.TargetId
	}

	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeTasks"),
		Version:     dara.String("2018-05-11"),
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
// Queries the details of a specified task, including the task progress and name.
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
// Disables the log monitoring feature for a gateway.
//
// Description:
//
// ### Description
//
// Before you call this operation, note the following:
//
// - You can call this operation to temporarily disable the log monitoring feature for a gateway.
//
// - Make sure that you have created a Cloud Storage Gateway and enabled the log monitoring feature for it. The status of the log monitoring feature must be Enabled.
//
// - You can call the DescribeGatewayLogging operation to query the status of the log monitoring feature for a gateway.
//
// @param request - DisableGatewayLoggingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableGatewayLoggingResponse
func (client *Client) DisableGatewayLoggingWithOptions(request *DisableGatewayLoggingRequest, runtime *dara.RuntimeOptions) (_result *DisableGatewayLoggingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableGatewayLogging"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableGatewayLoggingResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables the log monitoring feature for a gateway.
//
// Description:
//
// ### Description
//
// Before you call this operation, note the following:
//
// - You can call this operation to temporarily disable the log monitoring feature for a gateway.
//
// - Make sure that you have created a Cloud Storage Gateway and enabled the log monitoring feature for it. The status of the log monitoring feature must be Enabled.
//
// - You can call the DescribeGatewayLogging operation to query the status of the log monitoring feature for a gateway.
//
// @param request - DisableGatewayLoggingRequest
//
// @return DisableGatewayLoggingResponse
func (client *Client) DisableGatewayLogging(request *DisableGatewayLoggingRequest) (_result *DisableGatewayLoggingResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableGatewayLoggingResponse{}
	_body, _err := client.DisableGatewayLoggingWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables log monitoring for a gateway.
//
// Description:
//
// ### Description
//
// Before you call this operation, note the following:
//
// - You can call this operation to enable the log monitoring feature for a specified gateway.
//
// - Make sure that a Cloud Storage Gateway is created and that the log monitoring feature for the gateway is in the Disabled state.
//
// - You can call the DescribeGatewayLogging operation to query the status of gateway log monitoring.
//
// @param request - EnableGatewayLoggingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableGatewayLoggingResponse
func (client *Client) EnableGatewayLoggingWithOptions(request *EnableGatewayLoggingRequest, runtime *dara.RuntimeOptions) (_result *EnableGatewayLoggingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableGatewayLogging"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableGatewayLoggingResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables log monitoring for a gateway.
//
// Description:
//
// ### Description
//
// Before you call this operation, note the following:
//
// - You can call this operation to enable the log monitoring feature for a specified gateway.
//
// - Make sure that a Cloud Storage Gateway is created and that the log monitoring feature for the gateway is in the Disabled state.
//
// - You can call the DescribeGatewayLogging operation to query the status of gateway log monitoring.
//
// @param request - EnableGatewayLoggingRequest
//
// @return EnableGatewayLoggingResponse
func (client *Client) EnableGatewayLogging(request *EnableGatewayLoggingRequest) (_result *EnableGatewayLoggingResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableGatewayLoggingResponse{}
	_body, _err := client.EnableGatewayLoggingWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Expands the cache disk of a Cloud Storage Gateway.
//
// Description:
//
// Before you call this operation, note the following:
//
// <props="china">Before you call this operation, make sure that you are familiar with the billing and [pricing](https://www.aliyun.com/price/product?spm=5176.144914.752642.btn2.1fea7d70I6QIr5\\&aly_as=C81M1m5N#/hcs_sgw/detail) of Cloud Storage Gateway. <props="intl">Before you call this operation, make sure that you are familiar with the billing and pricing of Cloud Storage Gateway.
//
// - Make sure that a cache disk is created. You can use the purchase URL returned by this operation to complete the payment and expand the cache disk.
//
// - The maximum cache disk capacity is 4 TB for a Basic gateway, 8 TB for a Medium gateway, and 32 TB for an Enhanced or Performance gateway.
//
// - Cloud Storage Gateway lets you scale out cache disks, but you cannot scale them in.
//
// @param request - ExpandCacheDiskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExpandCacheDiskResponse
func (client *Client) ExpandCacheDiskWithOptions(request *ExpandCacheDiskRequest, runtime *dara.RuntimeOptions) (_result *ExpandCacheDiskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.LocalFilePath) {
		query["LocalFilePath"] = request.LocalFilePath
	}

	if !dara.IsNil(request.NewSizeInGB) {
		query["NewSizeInGB"] = request.NewSizeInGB
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ExpandCacheDisk"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ExpandCacheDiskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Expands the cache disk of a Cloud Storage Gateway.
//
// Description:
//
// Before you call this operation, note the following:
//
// <props="china">Before you call this operation, make sure that you are familiar with the billing and [pricing](https://www.aliyun.com/price/product?spm=5176.144914.752642.btn2.1fea7d70I6QIr5\\&aly_as=C81M1m5N#/hcs_sgw/detail) of Cloud Storage Gateway. <props="intl">Before you call this operation, make sure that you are familiar with the billing and pricing of Cloud Storage Gateway.
//
// - Make sure that a cache disk is created. You can use the purchase URL returned by this operation to complete the payment and expand the cache disk.
//
// - The maximum cache disk capacity is 4 TB for a Basic gateway, 8 TB for a Medium gateway, and 32 TB for an Enhanced or Performance gateway.
//
// - Cloud Storage Gateway lets you scale out cache disks, but you cannot scale them in.
//
// @param request - ExpandCacheDiskRequest
//
// @return ExpandCacheDiskResponse
func (client *Client) ExpandCacheDisk(request *ExpandCacheDiskRequest) (_result *ExpandCacheDiskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ExpandCacheDiskResponse{}
	_body, _err := client.ExpandCacheDiskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Increases the capacity of a share for an on-premises gateway.
//
// Description:
//
// Before you call this operation, take note of the following information:
//
// In the virtual environment where the on-premises gateway is installed, you must first increase the capacity of the cache disk that corresponds to the share.
//
// @param request - ExpandGatewayFileShareRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExpandGatewayFileShareResponse
func (client *Client) ExpandGatewayFileShareWithOptions(request *ExpandGatewayFileShareRequest, runtime *dara.RuntimeOptions) (_result *ExpandGatewayFileShareResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.IndexId) {
		query["IndexId"] = request.IndexId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ExpandGatewayFileShare"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ExpandGatewayFileShareResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Increases the capacity of a share for an on-premises gateway.
//
// Description:
//
// Before you call this operation, take note of the following information:
//
// In the virtual environment where the on-premises gateway is installed, you must first increase the capacity of the cache disk that corresponds to the share.
//
// @param request - ExpandGatewayFileShareRequest
//
// @return ExpandGatewayFileShareResponse
func (client *Client) ExpandGatewayFileShare(request *ExpandGatewayFileShareRequest) (_result *ExpandGatewayFileShareResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ExpandGatewayFileShareResponse{}
	_body, _err := client.ExpandGatewayFileShareWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Expands the public bandwidth of a gateway.
//
// Description:
//
// When you call this operation, note the following:
//
// If the gateway and the target OSS bucket are in different regions, you must call this operation to expand the public bandwidth for cross-region mounting.
//
// @param request - ExpandGatewayNetworkBandwidthRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExpandGatewayNetworkBandwidthResponse
func (client *Client) ExpandGatewayNetworkBandwidthWithOptions(request *ExpandGatewayNetworkBandwidthRequest, runtime *dara.RuntimeOptions) (_result *ExpandGatewayNetworkBandwidthResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.NewNetworkBandwidth) {
		query["NewNetworkBandwidth"] = request.NewNetworkBandwidth
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ExpandGatewayNetworkBandwidth"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ExpandGatewayNetworkBandwidthResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Expands the public bandwidth of a gateway.
//
// Description:
//
// When you call this operation, note the following:
//
// If the gateway and the target OSS bucket are in different regions, you must call this operation to expand the public bandwidth for cross-region mounting.
//
// @param request - ExpandGatewayNetworkBandwidthRequest
//
// @return ExpandGatewayNetworkBandwidthResponse
func (client *Client) ExpandGatewayNetworkBandwidth(request *ExpandGatewayNetworkBandwidthRequest) (_result *ExpandGatewayNetworkBandwidthResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ExpandGatewayNetworkBandwidthResponse{}
	_body, _err := client.ExpandGatewayNetworkBandwidthWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists gateway alert events.
//
// @param request - ListAlertEventsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAlertEventsResponse
func (client *Client) ListAlertEventsWithOptions(request *ListAlertEventsRequest, runtime *dara.RuntimeOptions) (_result *ListAlertEventsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FirstTriggerTimestampEndTime) {
		query["FirstTriggerTimestampEndTime"] = request.FirstTriggerTimestampEndTime
	}

	if !dara.IsNil(request.FirstTriggerTimestampStartTime) {
		query["FirstTriggerTimestampStartTime"] = request.FirstTriggerTimestampStartTime
	}

	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.GatewayRegionId) {
		query["GatewayRegionId"] = request.GatewayRegionId
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.ShareIndexId) {
		query["ShareIndexId"] = request.ShareIndexId
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAlertEvents"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAlertEventsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists gateway alert events.
//
// @param request - ListAlertEventsRequest
//
// @return ListAlertEventsResponse
func (client *Client) ListAlertEvents(request *ListAlertEventsRequest) (_result *ListAlertEventsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAlertEventsResponse{}
	_body, _err := client.ListAlertEventsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the tags attached to one or more gateways.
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

	if !dara.IsNil(request.ResourceRegionId) {
		query["ResourceRegionId"] = request.ResourceRegionId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.Tag) {
		query["Tag"] = request.Tag
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListTagResources"),
		Version:     dara.String("2018-05-11"),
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
// Lists the tags attached to one or more gateways.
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
// Modifies a specified gateway\\"s basic information, including its name and description.
//
// @param request - ModifyGatewayRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyGatewayResponse
func (client *Client) ModifyGatewayWithOptions(request *ModifyGatewayRequest, runtime *dara.RuntimeOptions) (_result *ModifyGatewayResponse, _err error) {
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

	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyGateway"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyGatewayResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies a specified gateway\\"s basic information, including its name and description.
//
// @param request - ModifyGatewayRequest
//
// @return ModifyGatewayResponse
func (client *Client) ModifyGateway(request *ModifyGatewayRequest) (_result *ModifyGatewayResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyGatewayResponse{}
	_body, _err := client.ModifyGatewayWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Upgrades the specifications of an online gateway.
//
// Description:
//
// ### Operation description
//
// When you call this operation, note the following:
//
// <props="china">- Make sure that you fully understand the billing methods and [pricing](https://www.aliyun.com/price/product?spm=5176.144914.752642.btn2.1fea7d70I6QIr5&aly_as=C81M1m5N#/hcs_sgw/detail) of Cloud Storage Gateway before you call this operation.
//
// <props="intl">- Make sure that you fully understand the billing methods of Cloud Storage Gateway before you call this operation.
//
// - If your gateway uses the subscription billing method, you must use the purchase link returned in the response to complete the purchase and upgrade the gateway specifications.
//
// - You can call the DescribeGatewayModificationClasses operation to query the specifications to which a specified online gateway can be upgraded.
//
// - You can only upgrade an online gateway to a supported higher specification. You cannot downgrade an online gateway.
//
// @param request - ModifyGatewayClassRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyGatewayClassResponse
func (client *Client) ModifyGatewayClassWithOptions(request *ModifyGatewayClassRequest, runtime *dara.RuntimeOptions) (_result *ModifyGatewayClassResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayClass) {
		query["GatewayClass"] = request.GatewayClass
	}

	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyGatewayClass"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyGatewayClassResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Upgrades the specifications of an online gateway.
//
// Description:
//
// ### Operation description
//
// When you call this operation, note the following:
//
// <props="china">- Make sure that you fully understand the billing methods and [pricing](https://www.aliyun.com/price/product?spm=5176.144914.752642.btn2.1fea7d70I6QIr5&aly_as=C81M1m5N#/hcs_sgw/detail) of Cloud Storage Gateway before you call this operation.
//
// <props="intl">- Make sure that you fully understand the billing methods of Cloud Storage Gateway before you call this operation.
//
// - If your gateway uses the subscription billing method, you must use the purchase link returned in the response to complete the purchase and upgrade the gateway specifications.
//
// - You can call the DescribeGatewayModificationClasses operation to query the specifications to which a specified online gateway can be upgraded.
//
// - You can only upgrade an online gateway to a supported higher specification. You cannot downgrade an online gateway.
//
// @param request - ModifyGatewayClassRequest
//
// @return ModifyGatewayClassResponse
func (client *Client) ModifyGatewayClass(request *ModifyGatewayClassRequest) (_result *ModifyGatewayClassResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyGatewayClassResponse{}
	_body, _err := client.ModifyGatewayClassWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the watermark for a gateway file share.
//
// @param request - ModifyGatewayFileShareWatermarkRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyGatewayFileShareWatermarkResponse
func (client *Client) ModifyGatewayFileShareWatermarkWithOptions(request *ModifyGatewayFileShareWatermarkRequest, runtime *dara.RuntimeOptions) (_result *ModifyGatewayFileShareWatermarkResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.IndexId) {
		query["IndexId"] = request.IndexId
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.Watermark) {
		query["Watermark"] = request.Watermark
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyGatewayFileShareWatermark"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyGatewayFileShareWatermarkResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the watermark for a gateway file share.
//
// @param request - ModifyGatewayFileShareWatermarkRequest
//
// @return ModifyGatewayFileShareWatermarkResponse
func (client *Client) ModifyGatewayFileShareWatermark(request *ModifyGatewayFileShareWatermarkRequest) (_result *ModifyGatewayFileShareWatermarkResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyGatewayFileShareWatermarkResponse{}
	_body, _err := client.ModifyGatewayFileShareWatermarkWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the basic information of a specified gateway cluster, such as its name and description.
//
// @param request - ModifyStorageBundleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyStorageBundleResponse
func (client *Client) ModifyStorageBundleWithOptions(request *ModifyStorageBundleRequest, runtime *dara.RuntimeOptions) (_result *ModifyStorageBundleResponse, _err error) {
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

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.StorageBundleId) {
		query["StorageBundleId"] = request.StorageBundleId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyStorageBundle"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyStorageBundleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the basic information of a specified gateway cluster, such as its name and description.
//
// @param request - ModifyStorageBundleRequest
//
// @return ModifyStorageBundleResponse
func (client *Client) ModifyStorageBundle(request *ModifyStorageBundleRequest) (_result *ModifyStorageBundleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyStorageBundleResponse{}
	_body, _err := client.ModifyStorageBundleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Activates the gateway service. The service must be activated before you can use the product.
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return OpenSgwServiceResponse
func (client *Client) OpenSgwServiceWithOptions(runtime *dara.RuntimeOptions) (_result *OpenSgwServiceResponse, _err error) {
	req := &openapiutil.OpenApiRequest{}
	params := &openapiutil.Params{
		Action:      dara.String("OpenSgwService"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &OpenSgwServiceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Activates the gateway service. The service must be activated before you can use the product.
//
// @return OpenSgwServiceResponse
func (client *Client) OpenSgwService() (_result *OpenSgwServiceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &OpenSgwServiceResponse{}
	_body, _err := client.OpenSgwServiceWithOptions(runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// You can call the RemoveSharesFromExpressSync operation to delete multiple shares from an express synchronization group.
//
// @param request - RemoveSharesFromExpressSyncRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveSharesFromExpressSyncResponse
func (client *Client) RemoveSharesFromExpressSyncWithOptions(request *RemoveSharesFromExpressSyncRequest, runtime *dara.RuntimeOptions) (_result *RemoveSharesFromExpressSyncResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ExpressSyncId) {
		query["ExpressSyncId"] = request.ExpressSyncId
	}

	if !dara.IsNil(request.GatewayShares) {
		query["GatewayShares"] = request.GatewayShares
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RemoveSharesFromExpressSync"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RemoveSharesFromExpressSyncResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// You can call the RemoveSharesFromExpressSync operation to delete multiple shares from an express synchronization group.
//
// @param request - RemoveSharesFromExpressSyncRequest
//
// @return RemoveSharesFromExpressSyncResponse
func (client *Client) RemoveSharesFromExpressSync(request *RemoveSharesFromExpressSyncRequest) (_result *RemoveSharesFromExpressSyncResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RemoveSharesFromExpressSyncResponse{}
	_body, _err := client.RemoveSharesFromExpressSyncWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Invokes RestartFileShares to restart file sharing on a Cloud Storage Gateway.
//
// Description:
//
// ### Operation description
//
//	Warning: Restarting a file share causes temporary service interruptions. Proceed with caution.
//
// @param request - RestartFileSharesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RestartFileSharesResponse
func (client *Client) RestartFileSharesWithOptions(request *RestartFileSharesRequest, runtime *dara.RuntimeOptions) (_result *RestartFileSharesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.ShareProtocol) {
		query["ShareProtocol"] = request.ShareProtocol
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RestartFileShares"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RestartFileSharesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Invokes RestartFileShares to restart file sharing on a Cloud Storage Gateway.
//
// Description:
//
// ### Operation description
//
//	Warning: Restarting a file share causes temporary service interruptions. Proceed with caution.
//
// @param request - RestartFileSharesRequest
//
// @return RestartFileSharesResponse
func (client *Client) RestartFileShares(request *RestartFileSharesRequest) (_result *RestartFileSharesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RestartFileSharesResponse{}
	_body, _err := client.RestartFileSharesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sets or purges the AD server information for a gateway.
//
// Description:
//
// When you call this operation, note the following:
//
// - If you want to add an AD server, ensure that the AD server information is valid and the gateway can access the AD server using its DNS. You can call the SetGatewayDNS operation to set the DNS for the Cloud Storage Gateway.
//
// - If you add AD server information and information for another AD server already exists, the new information overwrites the existing information.
//
// - To purge the AD server information, set the IsEnabled parameter to false.
//
// @param request - SetGatewayADInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetGatewayADInfoResponse
func (client *Client) SetGatewayADInfoWithOptions(request *SetGatewayADInfoRequest, runtime *dara.RuntimeOptions) (_result *SetGatewayADInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.IsEnabled) {
		query["IsEnabled"] = request.IsEnabled
	}

	if !dara.IsNil(request.Password) {
		query["Password"] = request.Password
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.ServerIp) {
		query["ServerIp"] = request.ServerIp
	}

	if !dara.IsNil(request.Username) {
		query["Username"] = request.Username
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetGatewayADInfo"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetGatewayADInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sets or purges the AD server information for a gateway.
//
// Description:
//
// When you call this operation, note the following:
//
// - If you want to add an AD server, ensure that the AD server information is valid and the gateway can access the AD server using its DNS. You can call the SetGatewayDNS operation to set the DNS for the Cloud Storage Gateway.
//
// - If you add AD server information and information for another AD server already exists, the new information overwrites the existing information.
//
// - To purge the AD server information, set the IsEnabled parameter to false.
//
// @param request - SetGatewayADInfoRequest
//
// @return SetGatewayADInfoResponse
func (client *Client) SetGatewayADInfo(request *SetGatewayADInfoRequest) (_result *SetGatewayADInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetGatewayADInfoResponse{}
	_body, _err := client.SetGatewayADInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds DNS server information to a file gateway.
//
// Description:
//
// Before you call this operation, note the following:
//
// - If the Cloud Storage Gateway has existing DNS server information, it is overwritten by the information that you specify.
//
// - Ensure that the DNS server information that you specify is valid.
//
// @param request - SetGatewayDNSRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetGatewayDNSResponse
func (client *Client) SetGatewayDNSWithOptions(request *SetGatewayDNSRequest, runtime *dara.RuntimeOptions) (_result *SetGatewayDNSResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DnsServer) {
		query["DnsServer"] = request.DnsServer
	}

	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetGatewayDNS"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetGatewayDNSResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds DNS server information to a file gateway.
//
// Description:
//
// Before you call this operation, note the following:
//
// - If the Cloud Storage Gateway has existing DNS server information, it is overwritten by the information that you specify.
//
// - Ensure that the DNS server information that you specify is valid.
//
// @param request - SetGatewayDNSRequest
//
// @return SetGatewayDNSResponse
func (client *Client) SetGatewayDNS(request *SetGatewayDNSRequest) (_result *SetGatewayDNSResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetGatewayDNSResponse{}
	_body, _err := client.SetGatewayDNSWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Configures the SMB security level.
//
// @param request - SetGatewaySMBSecurityStrategyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetGatewaySMBSecurityStrategyResponse
func (client *Client) SetGatewaySMBSecurityStrategyWithOptions(request *SetGatewaySMBSecurityStrategyRequest, runtime *dara.RuntimeOptions) (_result *SetGatewaySMBSecurityStrategyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.SecurityStrategy) {
		query["SecurityStrategy"] = request.SecurityStrategy
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.SmbEncryptStrategy) {
		query["SmbEncryptStrategy"] = request.SmbEncryptStrategy
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetGatewaySMBSecurityStrategy"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetGatewaySMBSecurityStrategyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Configures the SMB security level.
//
// @param request - SetGatewaySMBSecurityStrategyRequest
//
// @return SetGatewaySMBSecurityStrategyResponse
func (client *Client) SetGatewaySMBSecurityStrategy(request *SetGatewaySMBSecurityStrategyRequest) (_result *SetGatewaySMBSecurityStrategyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetGatewaySMBSecurityStrategyResponse{}
	_body, _err := client.SetGatewaySMBSecurityStrategyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates tags and attaches the tags to resources.
//
// Description:
//
// If you have a large number of instances, you can create multiple tags and add these tags to the instances. Then, you can query instances by tag.
//
//   - A tag consists of a key and a value. Each key must be unique in a region within an Alibaba Cloud account. Different keys can be mapped to the same value.
//
//   - If you specify a tag that does not exist, the tag is automatically created and added to the specified gateway.
//
//   - If the key of the tag that you want to add to a gateway is the same as the key of an existing tag that is added to the gateway, the tag that you want to add overwrites the existing tag.
//
//   - You can attach up to 20 tags to each gateway.
//
//   - You can attach tags to up to 50 gateways in an API request.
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

	if !dara.IsNil(request.ResourceRegionId) {
		query["ResourceRegionId"] = request.ResourceRegionId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.Tag) {
		query["Tag"] = request.Tag
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("TagResources"),
		Version:     dara.String("2018-05-11"),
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
// Creates tags and attaches the tags to resources.
//
// Description:
//
// If you have a large number of instances, you can create multiple tags and add these tags to the instances. Then, you can query instances by tag.
//
//   - A tag consists of a key and a value. Each key must be unique in a region within an Alibaba Cloud account. Different keys can be mapped to the same value.
//
//   - If you specify a tag that does not exist, the tag is automatically created and added to the specified gateway.
//
//   - If the key of the tag that you want to add to a gateway is the same as the key of an existing tag that is added to the gateway, the tag that you want to add overwrites the existing tag.
//
//   - You can attach up to 20 tags to each gateway.
//
//   - You can attach tags to up to 50 gateways in an API request.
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
// Actively triggers a file gateway to perform a reverse synchronization on the specified path.
//
// @param request - TriggerGatewayRemoteSyncRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return TriggerGatewayRemoteSyncResponse
func (client *Client) TriggerGatewayRemoteSyncWithOptions(request *TriggerGatewayRemoteSyncRequest, runtime *dara.RuntimeOptions) (_result *TriggerGatewayRemoteSyncResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.IndexId) {
		query["IndexId"] = request.IndexId
	}

	if !dara.IsNil(request.Path) {
		query["Path"] = request.Path
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("TriggerGatewayRemoteSync"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &TriggerGatewayRemoteSyncResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Actively triggers a file gateway to perform a reverse synchronization on the specified path.
//
// @param request - TriggerGatewayRemoteSyncRequest
//
// @return TriggerGatewayRemoteSyncResponse
func (client *Client) TriggerGatewayRemoteSync(request *TriggerGatewayRemoteSyncRequest) (_result *TriggerGatewayRemoteSyncResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &TriggerGatewayRemoteSyncResponse{}
	_body, _err := client.TriggerGatewayRemoteSyncWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Detaches tags from a specified gateway.
//
// Description:
//
// When you call this operation, note the following:
//
// - You can detach a maximum of 20 tags at a time.
//
// - After a tag is detached from an instance, the tag is automatically deleted if it is not attached to any other instances.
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

	if !dara.IsNil(request.ResourceRegionId) {
		query["ResourceRegionId"] = request.ResourceRegionId
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.TagKey) {
		query["TagKey"] = request.TagKey
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UntagResources"),
		Version:     dara.String("2018-05-11"),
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
// Detaches tags from a specified gateway.
//
// Description:
//
// When you call this operation, note the following:
//
// - You can detach a maximum of 20 tags at a time.
//
// - After a tag is detached from an instance, the tag is automatically deleted if it is not attached to any other instances.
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
// Updates the configuration of a block volume on an iSCSI gateway.
//
// Description:
//
// Before you call this operation, note the following:
//
// - You have created and deployed an iSCSI gateway and configured a block volume.
//
// - This operation updates all exposed parameters of the block volume. If you do not want to update a specific parameter, you must specify its initial value in the request. Otherwise, the parameter is reset to its default value.
//
// @param request - UpdateGatewayBlockVolumeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateGatewayBlockVolumeResponse
func (client *Client) UpdateGatewayBlockVolumeWithOptions(request *UpdateGatewayBlockVolumeRequest, runtime *dara.RuntimeOptions) (_result *UpdateGatewayBlockVolumeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ChapEnabled) {
		query["ChapEnabled"] = request.ChapEnabled
	}

	if !dara.IsNil(request.ChapInPassword) {
		query["ChapInPassword"] = request.ChapInPassword
	}

	if !dara.IsNil(request.ChapInUser) {
		query["ChapInUser"] = request.ChapInUser
	}

	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.IndexId) {
		query["IndexId"] = request.IndexId
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.Size) {
		query["Size"] = request.Size
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateGatewayBlockVolume"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateGatewayBlockVolumeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the configuration of a block volume on an iSCSI gateway.
//
// Description:
//
// Before you call this operation, note the following:
//
// - You have created and deployed an iSCSI gateway and configured a block volume.
//
// - This operation updates all exposed parameters of the block volume. If you do not want to update a specific parameter, you must specify its initial value in the request. Otherwise, the parameter is reset to its default value.
//
// @param request - UpdateGatewayBlockVolumeRequest
//
// @return UpdateGatewayBlockVolumeResponse
func (client *Client) UpdateGatewayBlockVolume(request *UpdateGatewayBlockVolumeRequest) (_result *UpdateGatewayBlockVolumeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateGatewayBlockVolumeResponse{}
	_body, _err := client.UpdateGatewayBlockVolumeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// This operation updates the configuration of a file share for a file gateway.
//
// Description:
//
// Before you call this operation, note the following:
//
// - You have created and deployed a file gateway, and configured a file share.
//
// - This operation updates all exposed parameters of the specified file share. If you do not want to change the value of a specific parameter, set it to its current value. Otherwise, it is reset to its default value.
//
// @param request - UpdateGatewayFileShareRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateGatewayFileShareResponse
func (client *Client) UpdateGatewayFileShareWithOptions(request *UpdateGatewayFileShareRequest, runtime *dara.RuntimeOptions) (_result *UpdateGatewayFileShareResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccessBasedEnumeration) {
		query["AccessBasedEnumeration"] = request.AccessBasedEnumeration
	}

	if !dara.IsNil(request.BackendLimit) {
		query["BackendLimit"] = request.BackendLimit
	}

	if !dara.IsNil(request.Browsable) {
		query["Browsable"] = request.Browsable
	}

	if !dara.IsNil(request.BypassCacheRead) {
		query["BypassCacheRead"] = request.BypassCacheRead
	}

	if !dara.IsNil(request.CacheMode) {
		query["CacheMode"] = request.CacheMode
	}

	if !dara.IsNil(request.ClientSideCmk) {
		query["ClientSideCmk"] = request.ClientSideCmk
	}

	if !dara.IsNil(request.ClientSideEncryption) {
		query["ClientSideEncryption"] = request.ClientSideEncryption
	}

	if !dara.IsNil(request.DirectIO) {
		query["DirectIO"] = request.DirectIO
	}

	if !dara.IsNil(request.DownloadLimit) {
		query["DownloadLimit"] = request.DownloadLimit
	}

	if !dara.IsNil(request.FastReclaim) {
		query["FastReclaim"] = request.FastReclaim
	}

	if !dara.IsNil(request.FrontendLimit) {
		query["FrontendLimit"] = request.FrontendLimit
	}

	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.IgnoreDelete) {
		query["IgnoreDelete"] = request.IgnoreDelete
	}

	if !dara.IsNil(request.InPlace) {
		query["InPlace"] = request.InPlace
	}

	if !dara.IsNil(request.IndexId) {
		query["IndexId"] = request.IndexId
	}

	if !dara.IsNil(request.KmsRotatePeriod) {
		query["KmsRotatePeriod"] = request.KmsRotatePeriod
	}

	if !dara.IsNil(request.LagPeriod) {
		query["LagPeriod"] = request.LagPeriod
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.NfsV4Optimization) {
		query["NfsV4Optimization"] = request.NfsV4Optimization
	}

	if !dara.IsNil(request.PollingInterval) {
		query["PollingInterval"] = request.PollingInterval
	}

	if !dara.IsNil(request.ReadOnlyClientList) {
		query["ReadOnlyClientList"] = request.ReadOnlyClientList
	}

	if !dara.IsNil(request.ReadOnlyUserList) {
		query["ReadOnlyUserList"] = request.ReadOnlyUserList
	}

	if !dara.IsNil(request.ReadWriteClientList) {
		query["ReadWriteClientList"] = request.ReadWriteClientList
	}

	if !dara.IsNil(request.ReadWriteUserList) {
		query["ReadWriteUserList"] = request.ReadWriteUserList
	}

	if !dara.IsNil(request.RemoteSync) {
		query["RemoteSync"] = request.RemoteSync
	}

	if !dara.IsNil(request.RemoteSyncDownload) {
		query["RemoteSyncDownload"] = request.RemoteSyncDownload
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.ServerSideAlgorithm) {
		query["ServerSideAlgorithm"] = request.ServerSideAlgorithm
	}

	if !dara.IsNil(request.ServerSideCmk) {
		query["ServerSideCmk"] = request.ServerSideCmk
	}

	if !dara.IsNil(request.ServerSideEncryption) {
		query["ServerSideEncryption"] = request.ServerSideEncryption
	}

	if !dara.IsNil(request.Squash) {
		query["Squash"] = request.Squash
	}

	if !dara.IsNil(request.TransferAcceleration) {
		query["TransferAcceleration"] = request.TransferAcceleration
	}

	if !dara.IsNil(request.WindowsAcl) {
		query["WindowsAcl"] = request.WindowsAcl
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateGatewayFileShare"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateGatewayFileShareResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// This operation updates the configuration of a file share for a file gateway.
//
// Description:
//
// Before you call this operation, note the following:
//
// - You have created and deployed a file gateway, and configured a file share.
//
// - This operation updates all exposed parameters of the specified file share. If you do not want to change the value of a specific parameter, set it to its current value. Otherwise, it is reset to its default value.
//
// @param request - UpdateGatewayFileShareRequest
//
// @return UpdateGatewayFileShareResponse
func (client *Client) UpdateGatewayFileShare(request *UpdateGatewayFileShareRequest) (_result *UpdateGatewayFileShareResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateGatewayFileShareResponse{}
	_body, _err := client.UpdateGatewayFileShareWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a gateway.
//
// Description:
//
// ### [](#)Usage notes
//
// When you call this operation, take note of the following items:
//
//   - You can update a gateway that is only in the Running or Activated state.
//
//   - During the update process, the gateway cannot respond to other requests.
//
// **
//
// **Warning*	- Updating gateways will cause temporary business interruptions. Exercise caution when performing this operation.
//
// @param request - UpgradeGatewayRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpgradeGatewayResponse
func (client *Client) UpgradeGatewayWithOptions(request *UpgradeGatewayRequest, runtime *dara.RuntimeOptions) (_result *UpgradeGatewayResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpgradeGateway"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpgradeGatewayResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a gateway.
//
// Description:
//
// ### [](#)Usage notes
//
// When you call this operation, take note of the following items:
//
//   - You can update a gateway that is only in the Running or Activated state.
//
//   - During the update process, the gateway cannot respond to other requests.
//
// **
//
// **Warning*	- Updating gateways will cause temporary business interruptions. Exercise caution when performing this operation.
//
// @param request - UpgradeGatewayRequest
//
// @return UpgradeGatewayResponse
func (client *Client) UpgradeGateway(request *UpgradeGatewayRequest) (_result *UpgradeGatewayResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpgradeGatewayResponse{}
	_body, _err := client.UpgradeGatewayWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Uploads gateway support information.
//
// Description:
//
// When you call this operation, note the following items:
//
// - You can call this operation only when the gateway is in the Running or Activated state.
//
// @param request - UploadGatewayLogRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UploadGatewayLogResponse
func (client *Client) UploadGatewayLogWithOptions(request *UploadGatewayLogRequest, runtime *dara.RuntimeOptions) (_result *UploadGatewayLogResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UploadGatewayLog"),
		Version:     dara.String("2018-05-11"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UploadGatewayLogResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Uploads gateway support information.
//
// Description:
//
// When you call this operation, note the following items:
//
// - You can call this operation only when the gateway is in the Running or Activated state.
//
// @param request - UploadGatewayLogRequest
//
// @return UploadGatewayLogResponse
func (client *Client) UploadGatewayLog(request *UploadGatewayLogRequest) (_result *UploadGatewayLogResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UploadGatewayLogResponse{}
	_body, _err := client.UploadGatewayLogWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}
