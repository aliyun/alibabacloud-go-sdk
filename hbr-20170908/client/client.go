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
	client.ProductId = dara.String("hbr")
	gatewayClient, _err := gatewayclient.NewClient()
	if _err != nil {
		return _err
	}

	client.Spi = gatewayClient
	client.EndpointRule = dara.String("regional")
	client.EndpointMap = map[string]*string{
		"ap-northeast-2-pop":          dara.String("hbr.aliyuncs.com"),
		"cn-beijing-finance-pop":      dara.String("hbr.aliyuncs.com"),
		"cn-beijing-gov-1":            dara.String("hbr.aliyuncs.com"),
		"cn-beijing-nu16-b01":         dara.String("hbr.aliyuncs.com"),
		"cn-edge-1":                   dara.String("hbr.aliyuncs.com"),
		"cn-fujian":                   dara.String("hbr.aliyuncs.com"),
		"cn-haidian-cm12-c01":         dara.String("hbr.aliyuncs.com"),
		"cn-hangzhou-bj-b01":          dara.String("hbr.aliyuncs.com"),
		"cn-hangzhou-internal-prod-1": dara.String("hbr.aliyuncs.com"),
		"cn-hangzhou-internal-test-1": dara.String("hbr.aliyuncs.com"),
		"cn-hangzhou-internal-test-2": dara.String("hbr.aliyuncs.com"),
		"cn-hangzhou-internal-test-3": dara.String("hbr.aliyuncs.com"),
		"cn-hangzhou-test-306":        dara.String("hbr.aliyuncs.com"),
		"cn-hongkong-finance-pop":     dara.String("hbr.aliyuncs.com"),
		"cn-huhehaote-nebula-1":       dara.String("hbr.aliyuncs.com"),
		"cn-qingdao-nebula":           dara.String("hbr.aliyuncs.com"),
		"cn-shanghai-et15-b01":        dara.String("hbr.aliyuncs.com"),
		"cn-shanghai-et2-b01":         dara.String("hbr.aliyuncs.com"),
		"cn-shanghai-inner":           dara.String("hbr.aliyuncs.com"),
		"cn-shanghai-internal-test-1": dara.String("hbr.aliyuncs.com"),
		"cn-shenzhen-inner":           dara.String("hbr.aliyuncs.com"),
		"cn-shenzhen-st4-d01":         dara.String("hbr.aliyuncs.com"),
		"cn-shenzhen-su18-b01":        dara.String("hbr.aliyuncs.com"),
		"cn-wuhan":                    dara.String("hbr.aliyuncs.com"),
		"cn-yushanfang":               dara.String("hbr.aliyuncs.com"),
		"cn-zhangbei":                 dara.String("hbr.aliyuncs.com"),
		"cn-zhangbei-na61-b01":        dara.String("hbr.aliyuncs.com"),
		"cn-zhangjiakou-na62-a01":     dara.String("hbr.aliyuncs.com"),
		"cn-zhengzhou-nebula-1":       dara.String("hbr.aliyuncs.com"),
		"eu-west-1-oxs":               dara.String("hbr.aliyuncs.com"),
		"rus-west-1-pop":              dara.String("hbr.aliyuncs.com"),
	}
	_err = client.CheckConfig(config)
	if _err != nil {
		return _err
	}
	client.Endpoint, _err = client.GetEndpoint(dara.String("hbr"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// Registers a container cluster.
//
// @param request - AddContainerClusterRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddContainerClusterResponse
func (client *Client) AddContainerClusterWithOptions(request *AddContainerClusterRequest, runtime *dara.RuntimeOptions) (_result *AddContainerClusterResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClusterType) {
		query["ClusterType"] = request.ClusterType
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.Identifier) {
		query["Identifier"] = request.Identifier
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.NetworkType) {
		query["NetworkType"] = request.NetworkType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddContainerCluster"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddContainerClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Registers a container cluster.
//
// @param request - AddContainerClusterRequest
//
// @return AddContainerClusterResponse
func (client *Client) AddContainerCluster(request *AddContainerClusterRequest) (_result *AddContainerClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddContainerClusterResponse{}
	_body, _err := client.AddContainerClusterWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds a cross-account management relationship.
//
// @param request - AddCrossAccountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddCrossAccountResponse
func (client *Client) AddCrossAccountWithOptions(request *AddCrossAccountRequest, runtime *dara.RuntimeOptions) (_result *AddCrossAccountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Alias) {
		query["Alias"] = request.Alias
	}

	if !dara.IsNil(request.CrossAccountRoleName) {
		query["CrossAccountRoleName"] = request.CrossAccountRoleName
	}

	if !dara.IsNil(request.CrossAccountType) {
		query["CrossAccountType"] = request.CrossAccountType
	}

	if !dara.IsNil(request.CrossAccountUserId) {
		query["CrossAccountUserId"] = request.CrossAccountUserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddCrossAccount"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddCrossAccountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds a cross-account management relationship.
//
// @param request - AddCrossAccountRequest
//
// @return AddCrossAccountResponse
func (client *Client) AddCrossAccount(request *AddCrossAccountRequest) (_result *AddCrossAccountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddCrossAccountResponse{}
	_body, _err := client.AddCrossAccountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a data source.
//
// Description:
//
// - For the on-premises NAS backup feature, the supported data source type is on-premises NAS (COMMON_NAS).
//
// - For the CPFS backup feature, the supported data source types are Cloud Parallel File Storage (CPFS), CPFS for AI (BMCPFS), and other large-scale file systems (COMMON_FILE_SYSTEM).
//
// - For the archiving feature, the supported data source types are on-premises NAS (COMMON_NAS), HDFS (HDFS), and S3 (S3).
//
// @param request - AddDataSourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddDataSourceResponse
func (client *Client) AddDataSourceWithOptions(request *AddDataSourceRequest, runtime *dara.RuntimeOptions) (_result *AddDataSourceResponse, _err error) {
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

	if !dara.IsNil(request.ConnectionInfo) {
		query["ConnectionInfo"] = request.ConnectionInfo
	}

	if !dara.IsNil(request.Credential) {
		query["Credential"] = request.Credential
	}

	if !dara.IsNil(request.DataSourceName) {
		query["DataSourceName"] = request.DataSourceName
	}

	if !dara.IsNil(request.DataSourceType) {
		query["DataSourceType"] = request.DataSourceType
	}

	if !dara.IsNil(request.Exclude) {
		query["Exclude"] = request.Exclude
	}

	if !dara.IsNil(request.Include) {
		query["Include"] = request.Include
	}

	if !dara.IsNil(request.IndexLevel) {
		query["IndexLevel"] = request.IndexLevel
	}

	if !dara.IsNil(request.Options) {
		query["Options"] = request.Options
	}

	if !dara.IsNil(request.Path) {
		query["Path"] = request.Path
	}

	if !dara.IsNil(request.Schedule) {
		query["Schedule"] = request.Schedule
	}

	if !dara.IsNil(request.SpeedLimit) {
		query["SpeedLimit"] = request.SpeedLimit
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddDataSource"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddDataSourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a data source.
//
// Description:
//
// - For the on-premises NAS backup feature, the supported data source type is on-premises NAS (COMMON_NAS).
//
// - For the CPFS backup feature, the supported data source types are Cloud Parallel File Storage (CPFS), CPFS for AI (BMCPFS), and other large-scale file systems (COMMON_FILE_SYSTEM).
//
// - For the archiving feature, the supported data source types are on-premises NAS (COMMON_NAS), HDFS (HDFS), and S3 (S3).
//
// @param request - AddDataSourceRequest
//
// @return AddDataSourceResponse
func (client *Client) AddDataSource(request *AddDataSourceRequest) (_result *AddDataSourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddDataSourceResponse{}
	_body, _err := client.AddDataSourceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Browses the backup file list.
//
// @param request - BrowseFilesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return BrowseFilesResponse
func (client *Client) BrowseFilesWithOptions(request *BrowseFilesRequest, runtime *dara.RuntimeOptions) (_result *BrowseFilesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AbsolutePath) {
		query["AbsolutePath"] = request.AbsolutePath
	}

	if !dara.IsNil(request.ClientId) {
		query["ClientId"] = request.ClientId
	}

	if !dara.IsNil(request.Edition) {
		query["Edition"] = request.Edition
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

	if !dara.IsNil(request.Path) {
		query["Path"] = request.Path
	}

	if !dara.IsNil(request.RestoreId) {
		query["RestoreId"] = request.RestoreId
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.SnapshotHash) {
		query["SnapshotHash"] = request.SnapshotHash
	}

	if !dara.IsNil(request.StorageClass) {
		query["StorageClass"] = request.StorageClass
	}

	if !dara.IsNil(request.Token) {
		query["Token"] = request.Token
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("BrowseFiles"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &BrowseFilesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Browses the backup file list.
//
// @param request - BrowseFilesRequest
//
// @return BrowseFilesResponse
func (client *Client) BrowseFiles(request *BrowseFilesRequest) (_result *BrowseFilesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &BrowseFilesResponse{}
	_body, _err := client.BrowseFilesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Cancels a backup job.
//
// @param request - CancelBackupJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CancelBackupJobResponse
func (client *Client) CancelBackupJobWithOptions(request *CancelBackupJobRequest, runtime *dara.RuntimeOptions) (_result *CancelBackupJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Edition) {
		query["Edition"] = request.Edition
	}

	if !dara.IsNil(request.JobId) {
		query["JobId"] = request.JobId
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CancelBackupJob"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CancelBackupJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Cancels a backup job.
//
// @param request - CancelBackupJobRequest
//
// @return CancelBackupJobResponse
func (client *Client) CancelBackupJob(request *CancelBackupJobRequest) (_result *CancelBackupJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CancelBackupJobResponse{}
	_body, _err := client.CancelBackupJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Cancels a restore job.
//
// @param request - CancelRestoreJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CancelRestoreJobResponse
func (client *Client) CancelRestoreJobWithOptions(request *CancelRestoreJobRequest, runtime *dara.RuntimeOptions) (_result *CancelRestoreJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Edition) {
		query["Edition"] = request.Edition
	}

	if !dara.IsNil(request.RestoreId) {
		query["RestoreId"] = request.RestoreId
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CancelRestoreJob"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CancelRestoreJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Cancels a restore job.
//
// @param request - CancelRestoreJobRequest
//
// @return CancelRestoreJobResponse
func (client *Client) CancelRestoreJob(request *CancelRestoreJobRequest) (_result *CancelRestoreJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CancelRestoreJobResponse{}
	_body, _err := client.CancelRestoreJobWithOptions(request, runtime)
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
// - In Cloud Backup, you can use resource groups to conveniently manage resources such as backup vaults, backup clients, and SAP HANA instances.
//
// - A resource is a cloud service entity that you create in Alibaba Cloud, such as an ECS instance, a backup vault, or an SAP HANA instance.
//
// - A resource group is a mechanism for grouping and managing resources within an Alibaba Cloud account. Resource groups help you resolve the complexities of grouping resources for multiple projects or applications and managing user authorizations within a single cloud account.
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
	body := map[string]interface{}{}
	if !dara.IsNil(request.NewResourceGroupId) {
		body["NewResourceGroupId"] = request.NewResourceGroupId
	}

	if !dara.IsNil(request.ResourceId) {
		body["ResourceId"] = request.ResourceId
	}

	if !dara.IsNil(request.ResourceType) {
		body["ResourceType"] = request.ResourceType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ChangeResourceGroup"),
		Version:     dara.String("2017-09-08"),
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
// - In Cloud Backup, you can use resource groups to conveniently manage resources such as backup vaults, backup clients, and SAP HANA instances.
//
// - A resource is a cloud service entity that you create in Alibaba Cloud, such as an ECS instance, a backup vault, or an SAP HANA instance.
//
// - A resource group is a mechanism for grouping and managing resources within an Alibaba Cloud account. Resource groups help you resolve the complexities of grouping resources for multiple projects or applications and managing user authorizations within a single cloud account.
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
// Checks whether the user has permissions to access the current resource or page.
//
// @param request - CheckRoleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckRoleResponse
func (client *Client) CheckRoleWithOptions(request *CheckRoleRequest, runtime *dara.RuntimeOptions) (_result *CheckRoleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CheckRoleType) {
		query["CheckRoleType"] = request.CheckRoleType
	}

	if !dara.IsNil(request.CrossAccountRoleName) {
		query["CrossAccountRoleName"] = request.CrossAccountRoleName
	}

	if !dara.IsNil(request.CrossAccountUserId) {
		query["CrossAccountUserId"] = request.CrossAccountUserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CheckRole"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckRoleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Checks whether the user has permissions to access the current resource or page.
//
// @param request - CheckRoleRequest
//
// @return CheckRoleResponse
func (client *Client) CheckRole(request *CheckRoleRequest) (_result *CheckRoleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CheckRoleResponse{}
	_body, _err := client.CheckRoleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a manual backup job.
//
// @param tmpReq - CreateBackupJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateBackupJobResponse
func (client *Client) CreateBackupJobWithOptions(tmpReq *CreateBackupJobRequest, runtime *dara.RuntimeOptions) (_result *CreateBackupJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateBackupJobShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Detail) {
		request.DetailShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Detail, dara.String("Detail"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.BackupType) {
		query["BackupType"] = request.BackupType
	}

	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.ContainerClusterId) {
		query["ContainerClusterId"] = request.ContainerClusterId
	}

	if !dara.IsNil(request.ContainerResources) {
		query["ContainerResources"] = request.ContainerResources
	}

	if !dara.IsNil(request.CrossAccountRoleName) {
		query["CrossAccountRoleName"] = request.CrossAccountRoleName
	}

	if !dara.IsNil(request.CrossAccountType) {
		query["CrossAccountType"] = request.CrossAccountType
	}

	if !dara.IsNil(request.CrossAccountUserId) {
		query["CrossAccountUserId"] = request.CrossAccountUserId
	}

	if !dara.IsNil(request.DetailShrink) {
		query["Detail"] = request.DetailShrink
	}

	if !dara.IsNil(request.Exclude) {
		query["Exclude"] = request.Exclude
	}

	if !dara.IsNil(request.Include) {
		query["Include"] = request.Include
	}

	if !dara.IsNil(request.InitiatedByAck) {
		query["InitiatedByAck"] = request.InitiatedByAck
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.JobName) {
		query["JobName"] = request.JobName
	}

	if !dara.IsNil(request.Options) {
		query["Options"] = request.Options
	}

	if !dara.IsNil(request.Retention) {
		query["Retention"] = request.Retention
	}

	if !dara.IsNil(request.SourceType) {
		query["SourceType"] = request.SourceType
	}

	if !dara.IsNil(request.SpeedLimit) {
		query["SpeedLimit"] = request.SpeedLimit
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateBackupJob"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateBackupJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a manual backup job.
//
// @param request - CreateBackupJobRequest
//
// @return CreateBackupJobResponse
func (client *Client) CreateBackupJob(request *CreateBackupJobRequest) (_result *CreateBackupJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateBackupJobResponse{}
	_body, _err := client.CreateBackupJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a backup plan.
//
// Description:
//
//	Notice:
//
// - To use features such as ECS File Backup Essential Edition, cloud disk backup, container backup, Tablestore backup free trial, archiving, or data synchronization, call this operation.
//
// - To use the 30-day free trial of NAS backup or OSS backup, call the CreateTrialBackupPlan operation.
//
// - To use standard capabilities of ECS File Backup Standard Edition, local file backup, ECS full-copy backup, NAS backup, OSS backup, or CPFS backup, call the CreatePolicyV2 and CreatePolicyBindings operations.
//
// - A backup plan associates a data source with a backup policy and other information required for backup. After a backup plan is executed, a backup job is generated to record the backup progress and result. If the backup job succeeds, a backup snapshot is generated. You can use the backup snapshot to create a restore job.
//
// - A backup plan supports only one data source.
//
// - A backup plan supports only a single backup cycle policy with a fixed interval.
//
// - A backup plan can back up data to only one vault.
//
// @param tmpReq - CreateBackupPlanRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateBackupPlanResponse
func (client *Client) CreateBackupPlanWithOptions(tmpReq *CreateBackupPlanRequest, runtime *dara.RuntimeOptions) (_result *CreateBackupPlanResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateBackupPlanShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.DestDataSourceDetail) {
		request.DestDataSourceDetailShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DestDataSourceDetail, dara.String("DestDataSourceDetail"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Detail) {
		request.DetailShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Detail, dara.String("Detail"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.OtsDetail) {
		request.OtsDetailShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.OtsDetail, dara.String("OtsDetail"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.BackupType) {
		query["BackupType"] = request.BackupType
	}

	if !dara.IsNil(request.Bucket) {
		query["Bucket"] = request.Bucket
	}

	if !dara.IsNil(request.ChangeListPath) {
		query["ChangeListPath"] = request.ChangeListPath
	}

	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.CreateTime) {
		query["CreateTime"] = request.CreateTime
	}

	if !dara.IsNil(request.CrossAccountRoleName) {
		query["CrossAccountRoleName"] = request.CrossAccountRoleName
	}

	if !dara.IsNil(request.CrossAccountType) {
		query["CrossAccountType"] = request.CrossAccountType
	}

	if !dara.IsNil(request.CrossAccountUserId) {
		query["CrossAccountUserId"] = request.CrossAccountUserId
	}

	if !dara.IsNil(request.DestDataSourceDetailShrink) {
		query["DestDataSourceDetail"] = request.DestDataSourceDetailShrink
	}

	if !dara.IsNil(request.DestDataSourceId) {
		query["DestDataSourceId"] = request.DestDataSourceId
	}

	if !dara.IsNil(request.DestSourceType) {
		query["DestSourceType"] = request.DestSourceType
	}

	if !dara.IsNil(request.DetailShrink) {
		query["Detail"] = request.DetailShrink
	}

	if !dara.IsNil(request.Disabled) {
		query["Disabled"] = request.Disabled
	}

	if !dara.IsNil(request.Edition) {
		query["Edition"] = request.Edition
	}

	if !dara.IsNil(request.FileSystemId) {
		query["FileSystemId"] = request.FileSystemId
	}

	if !dara.IsNil(request.KeepLatestSnapshots) {
		query["KeepLatestSnapshots"] = request.KeepLatestSnapshots
	}

	if !dara.IsNil(request.PlanName) {
		query["PlanName"] = request.PlanName
	}

	if !dara.IsNil(request.Prefix) {
		query["Prefix"] = request.Prefix
	}

	if !dara.IsNil(request.Retention) {
		query["Retention"] = request.Retention
	}

	if !dara.IsNil(request.Schedule) {
		query["Schedule"] = request.Schedule
	}

	if !dara.IsNil(request.SourceType) {
		query["SourceType"] = request.SourceType
	}

	if !dara.IsNil(request.UdmRegionId) {
		query["UdmRegionId"] = request.UdmRegionId
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DataSourceId) {
		body["DataSourceId"] = request.DataSourceId
	}

	if !dara.IsNil(request.Exclude) {
		body["Exclude"] = request.Exclude
	}

	if !dara.IsNil(request.Include) {
		body["Include"] = request.Include
	}

	if !dara.IsNil(request.InstanceId) {
		body["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.InstanceName) {
		body["InstanceName"] = request.InstanceName
	}

	if !dara.IsNil(request.Options) {
		body["Options"] = request.Options
	}

	if !dara.IsNil(request.OtsDetailShrink) {
		body["OtsDetail"] = request.OtsDetailShrink
	}

	if !dara.IsNil(request.Path) {
		body["Path"] = request.Path
	}

	if !dara.IsNil(request.Rule) {
		body["Rule"] = request.Rule
	}

	if !dara.IsNil(request.SpeedLimit) {
		body["SpeedLimit"] = request.SpeedLimit
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateBackupPlan"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateBackupPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a backup plan.
//
// Description:
//
//	Notice:
//
// - To use features such as ECS File Backup Essential Edition, cloud disk backup, container backup, Tablestore backup free trial, archiving, or data synchronization, call this operation.
//
// - To use the 30-day free trial of NAS backup or OSS backup, call the CreateTrialBackupPlan operation.
//
// - To use standard capabilities of ECS File Backup Standard Edition, local file backup, ECS full-copy backup, NAS backup, OSS backup, or CPFS backup, call the CreatePolicyV2 and CreatePolicyBindings operations.
//
// - A backup plan associates a data source with a backup policy and other information required for backup. After a backup plan is executed, a backup job is generated to record the backup progress and result. If the backup job succeeds, a backup snapshot is generated. You can use the backup snapshot to create a restore job.
//
// - A backup plan supports only one data source.
//
// - A backup plan supports only a single backup cycle policy with a fixed interval.
//
// - A backup plan can back up data to only one vault.
//
// @param request - CreateBackupPlanRequest
//
// @return CreateBackupPlanResponse
func (client *Client) CreateBackupPlan(request *CreateBackupPlanRequest) (_result *CreateBackupPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateBackupPlanResponse{}
	_body, _err := client.CreateBackupPlanWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Installs one or more Cloud Backup clients on a specified instance.
//
// Description:
//
// Before calling this operation, make sure that you fully understand the Billable methods and pricing of Cloud Backup. For more information, see [Billable methods and billable items](https://help.aliyun.com/document_detail/89062.html).
//
// @param request - CreateClientsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateClientsResponse
func (client *Client) CreateClientsWithOptions(request *CreateClientsRequest, runtime *dara.RuntimeOptions) (_result *CreateClientsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AlertSetting) {
		query["AlertSetting"] = request.AlertSetting
	}

	if !dara.IsNil(request.ClientInfo) {
		query["ClientInfo"] = request.ClientInfo
	}

	if !dara.IsNil(request.CrossAccountRoleName) {
		query["CrossAccountRoleName"] = request.CrossAccountRoleName
	}

	if !dara.IsNil(request.CrossAccountType) {
		query["CrossAccountType"] = request.CrossAccountType
	}

	if !dara.IsNil(request.CrossAccountUserId) {
		query["CrossAccountUserId"] = request.CrossAccountUserId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.UseHttps) {
		query["UseHttps"] = request.UseHttps
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateClients"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateClientsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Installs one or more Cloud Backup clients on a specified instance.
//
// Description:
//
// Before calling this operation, make sure that you fully understand the Billable methods and pricing of Cloud Backup. For more information, see [Billable methods and billable items](https://help.aliyun.com/document_detail/89062.html).
//
// @param request - CreateClientsRequest
//
// @return CreateClientsResponse
func (client *Client) CreateClients(request *CreateClientsRequest) (_result *CreateClientsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateClientsResponse{}
	_body, _err := client.CreateClientsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an SAP HANA backup plan.
//
// Description:
//
// - A backup plan associates a data source with a backup policy and other information required for backups. After a backup plan is executed, a backup job is generated to record the backup progress and results. If the backup job succeeds, a backup snapshot is generated. You can use the backup snapshot to create a restore job.
//
// - A backup plan supports only one data source.
//
// - A backup plan supports only a single backup cycle policy with a fixed time interval.
//
// - A backup plan can back up data to only one backup vault.
//
// @param request - CreateHanaBackupPlanRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateHanaBackupPlanResponse
func (client *Client) CreateHanaBackupPlanWithOptions(request *CreateHanaBackupPlanRequest, runtime *dara.RuntimeOptions) (_result *CreateHanaBackupPlanResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BackupPrefix) {
		query["BackupPrefix"] = request.BackupPrefix
	}

	if !dara.IsNil(request.BackupType) {
		query["BackupType"] = request.BackupType
	}

	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.DatabaseName) {
		query["DatabaseName"] = request.DatabaseName
	}

	if !dara.IsNil(request.PlanName) {
		query["PlanName"] = request.PlanName
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.Schedule) {
		query["Schedule"] = request.Schedule
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateHanaBackupPlan"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateHanaBackupPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an SAP HANA backup plan.
//
// Description:
//
// - A backup plan associates a data source with a backup policy and other information required for backups. After a backup plan is executed, a backup job is generated to record the backup progress and results. If the backup job succeeds, a backup snapshot is generated. You can use the backup snapshot to create a restore job.
//
// - A backup plan supports only one data source.
//
// - A backup plan supports only a single backup cycle policy with a fixed time interval.
//
// - A backup plan can back up data to only one backup vault.
//
// @param request - CreateHanaBackupPlanRequest
//
// @return CreateHanaBackupPlanResponse
func (client *Client) CreateHanaBackupPlan(request *CreateHanaBackupPlanRequest) (_result *CreateHanaBackupPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateHanaBackupPlanResponse{}
	_body, _err := client.CreateHanaBackupPlanWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Registers an SAP HANA instance.
//
// Description:
//
// Registering an SAP HANA instance requires configuring the SAP HANA connection information. After the instance is registered, Cloud Backup installs a backup client on the nodes of the SAP HANA instance.
//
// @param request - CreateHanaInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateHanaInstanceResponse
func (client *Client) CreateHanaInstanceWithOptions(request *CreateHanaInstanceRequest, runtime *dara.RuntimeOptions) (_result *CreateHanaInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AlertSetting) {
		query["AlertSetting"] = request.AlertSetting
	}

	if !dara.IsNil(request.CrossAccountRoleName) {
		query["CrossAccountRoleName"] = request.CrossAccountRoleName
	}

	if !dara.IsNil(request.CrossAccountType) {
		query["CrossAccountType"] = request.CrossAccountType
	}

	if !dara.IsNil(request.CrossAccountUserId) {
		query["CrossAccountUserId"] = request.CrossAccountUserId
	}

	if !dara.IsNil(request.EcsInstanceId) {
		query["EcsInstanceId"] = request.EcsInstanceId
	}

	if !dara.IsNil(request.HanaName) {
		query["HanaName"] = request.HanaName
	}

	if !dara.IsNil(request.Host) {
		query["Host"] = request.Host
	}

	if !dara.IsNil(request.InstanceNumber) {
		query["InstanceNumber"] = request.InstanceNumber
	}

	if !dara.IsNil(request.Password) {
		query["Password"] = request.Password
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.Sid) {
		query["Sid"] = request.Sid
	}

	if !dara.IsNil(request.UseSsl) {
		query["UseSsl"] = request.UseSsl
	}

	if !dara.IsNil(request.UserName) {
		query["UserName"] = request.UserName
	}

	if !dara.IsNil(request.ValidateCertificate) {
		query["ValidateCertificate"] = request.ValidateCertificate
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateHanaInstance"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateHanaInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Registers an SAP HANA instance.
//
// Description:
//
// Registering an SAP HANA instance requires configuring the SAP HANA connection information. After the instance is registered, Cloud Backup installs a backup client on the nodes of the SAP HANA instance.
//
// @param request - CreateHanaInstanceRequest
//
// @return CreateHanaInstanceResponse
func (client *Client) CreateHanaInstance(request *CreateHanaInstanceRequest) (_result *CreateHanaInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateHanaInstanceResponse{}
	_body, _err := client.CreateHanaInstanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a restore job for an SAP HANA database.
//
// Description:
//
// Calls CreateHanaRestore to restore a specified database to a specified state. Proceed with caution. For more information, see [Restore SAP HANA](https://help.aliyun.com/document_detail/101178.html).
//
// @param request - CreateHanaRestoreRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateHanaRestoreResponse
func (client *Client) CreateHanaRestoreWithOptions(request *CreateHanaRestoreRequest, runtime *dara.RuntimeOptions) (_result *CreateHanaRestoreResponse, _err error) {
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

	if !dara.IsNil(request.BackupPrefix) {
		query["BackupPrefix"] = request.BackupPrefix
	}

	if !dara.IsNil(request.CheckAccess) {
		query["CheckAccess"] = request.CheckAccess
	}

	if !dara.IsNil(request.ClearLog) {
		query["ClearLog"] = request.ClearLog
	}

	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.DatabaseName) {
		query["DatabaseName"] = request.DatabaseName
	}

	if !dara.IsNil(request.LogPosition) {
		query["LogPosition"] = request.LogPosition
	}

	if !dara.IsNil(request.MasterClientId) {
		query["MasterClientId"] = request.MasterClientId
	}

	if !dara.IsNil(request.Mode) {
		query["Mode"] = request.Mode
	}

	if !dara.IsNil(request.RecoveryPointInTime) {
		query["RecoveryPointInTime"] = request.RecoveryPointInTime
	}

	if !dara.IsNil(request.SidAdmin) {
		query["SidAdmin"] = request.SidAdmin
	}

	if !dara.IsNil(request.Source) {
		query["Source"] = request.Source
	}

	if !dara.IsNil(request.SourceClusterId) {
		query["SourceClusterId"] = request.SourceClusterId
	}

	if !dara.IsNil(request.SystemCopy) {
		query["SystemCopy"] = request.SystemCopy
	}

	if !dara.IsNil(request.UseCatalog) {
		query["UseCatalog"] = request.UseCatalog
	}

	if !dara.IsNil(request.UseDelta) {
		query["UseDelta"] = request.UseDelta
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	if !dara.IsNil(request.VolumeId) {
		query["VolumeId"] = request.VolumeId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateHanaRestore"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateHanaRestoreResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a restore job for an SAP HANA database.
//
// Description:
//
// Calls CreateHanaRestore to restore a specified database to a specified state. Proceed with caution. For more information, see [Restore SAP HANA](https://help.aliyun.com/document_detail/101178.html).
//
// @param request - CreateHanaRestoreRequest
//
// @return CreateHanaRestoreResponse
func (client *Client) CreateHanaRestore(request *CreateHanaRestoreRequest) (_result *CreateHanaRestoreResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateHanaRestoreResponse{}
	_body, _err := client.CreateHanaRestoreWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Binds one or more data sources to a policy.
//
// Description:
//
// - Each call supports binding only data sources of the same type to the same policy.
//
// - An ECS instance can be bound to only one policy.
//
// @param tmpReq - CreatePolicyBindingsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreatePolicyBindingsResponse
func (client *Client) CreatePolicyBindingsWithOptions(tmpReq *CreatePolicyBindingsRequest, runtime *dara.RuntimeOptions) (_result *CreatePolicyBindingsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreatePolicyBindingsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.PolicyBindingList) {
		request.PolicyBindingListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.PolicyBindingList, dara.String("PolicyBindingList"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.PolicyBindingListShrink) {
		query["PolicyBindingList"] = request.PolicyBindingListShrink
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.PolicyId) {
		body["PolicyId"] = request.PolicyId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreatePolicyBindings"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreatePolicyBindingsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Binds one or more data sources to a policy.
//
// Description:
//
// - Each call supports binding only data sources of the same type to the same policy.
//
// - An ECS instance can be bound to only one policy.
//
// @param request - CreatePolicyBindingsRequest
//
// @return CreatePolicyBindingsResponse
func (client *Client) CreatePolicyBindings(request *CreatePolicyBindingsRequest) (_result *CreatePolicyBindingsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreatePolicyBindingsResponse{}
	_body, _err := client.CreatePolicyBindingsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a policy.
//
// Description:
//
// A backup policy records the information required for backups. After a backup policy is executed, a backup job is generated to record the backup progress and results. If the backup job succeeds, a backup snapshot is generated. You can use the backup snapshot to create a restore job.
//
// - A backup policy supports multiple data sources, including NAS backup, OSS backup, ECS instance backup, ECS File Backup Standard Edition, local file backup, Tablestore backup, and CPFS backup.
//
// - A backup policy supports only a single backup cycle policy with a fixed interval.
//
// - A backup policy can back up data to only one backup vault.
//
// @param tmpReq - CreatePolicyV2Request
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreatePolicyV2Response
func (client *Client) CreatePolicyV2WithOptions(tmpReq *CreatePolicyV2Request, runtime *dara.RuntimeOptions) (_result *CreatePolicyV2Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreatePolicyV2ShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Rules) {
		request.RulesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Rules, dara.String("Rules"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.PolicyDescription) {
		body["PolicyDescription"] = request.PolicyDescription
	}

	if !dara.IsNil(request.PolicyName) {
		body["PolicyName"] = request.PolicyName
	}

	if !dara.IsNil(request.PolicyType) {
		body["PolicyType"] = request.PolicyType
	}

	if !dara.IsNil(request.RulesShrink) {
		body["Rules"] = request.RulesShrink
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreatePolicyV2"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreatePolicyV2Response{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a policy.
//
// Description:
//
// A backup policy records the information required for backups. After a backup policy is executed, a backup job is generated to record the backup progress and results. If the backup job succeeds, a backup snapshot is generated. You can use the backup snapshot to create a restore job.
//
// - A backup policy supports multiple data sources, including NAS backup, OSS backup, ECS instance backup, ECS File Backup Standard Edition, local file backup, Tablestore backup, and CPFS backup.
//
// - A backup policy supports only a single backup cycle policy with a fixed interval.
//
// - A backup policy can back up data to only one backup vault.
//
// @param request - CreatePolicyV2Request
//
// @return CreatePolicyV2Response
func (client *Client) CreatePolicyV2(request *CreatePolicyV2Request) (_result *CreatePolicyV2Response, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreatePolicyV2Response{}
	_body, _err := client.CreatePolicyV2WithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// *[Deprecated]*	- Creates a replication target vault and configures cross-region replication. This API operation does not support cross-account replication and is deprecated. Use CreateVault and CreateVaultReplication to access full capabilities.
//
// Description:
//
// After the backup vault is created, its status is INITIALIZING, and an initialization task is automatically initiated. After the task succeeds, the vault status changes to CREATED.
//
// Call this operation in the region where the replication target vault is located (VaultRegionId).
//
// @param request - CreateReplicationVaultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateReplicationVaultResponse
func (client *Client) CreateReplicationVaultWithOptions(request *CreateReplicationVaultRequest, runtime *dara.RuntimeOptions) (_result *CreateReplicationVaultResponse, _err error) {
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

	if !dara.IsNil(request.EncryptType) {
		query["EncryptType"] = request.EncryptType
	}

	if !dara.IsNil(request.KmsKeyId) {
		query["KmsKeyId"] = request.KmsKeyId
	}

	if !dara.IsNil(request.RedundancyType) {
		query["RedundancyType"] = request.RedundancyType
	}

	if !dara.IsNil(request.ReplicationSourceRegionId) {
		query["ReplicationSourceRegionId"] = request.ReplicationSourceRegionId
	}

	if !dara.IsNil(request.ReplicationSourceVaultId) {
		query["ReplicationSourceVaultId"] = request.ReplicationSourceVaultId
	}

	if !dara.IsNil(request.VaultName) {
		query["VaultName"] = request.VaultName
	}

	if !dara.IsNil(request.VaultRegionId) {
		query["VaultRegionId"] = request.VaultRegionId
	}

	if !dara.IsNil(request.VaultStorageClass) {
		query["VaultStorageClass"] = request.VaultStorageClass
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateReplicationVault"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateReplicationVaultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// *[Deprecated]*	- Creates a replication target vault and configures cross-region replication. This API operation does not support cross-account replication and is deprecated. Use CreateVault and CreateVaultReplication to access full capabilities.
//
// Description:
//
// After the backup vault is created, its status is INITIALIZING, and an initialization task is automatically initiated. After the task succeeds, the vault status changes to CREATED.
//
// Call this operation in the region where the replication target vault is located (VaultRegionId).
//
// @param request - CreateReplicationVaultRequest
//
// @return CreateReplicationVaultResponse
func (client *Client) CreateReplicationVault(request *CreateReplicationVaultRequest) (_result *CreateReplicationVaultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateReplicationVaultResponse{}
	_body, _err := client.CreateReplicationVaultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a restore job.
//
// Description:
//
// - Creates a restore job based on the selected snapshot and restore destination.
//
// - The data source type must match the data source type of the restore destination.
//
// @param tmpReq - CreateRestoreJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateRestoreJobResponse
func (client *Client) CreateRestoreJobWithOptions(tmpReq *CreateRestoreJobRequest, runtime *dara.RuntimeOptions) (_result *CreateRestoreJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateRestoreJobShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.FailbackDetail) {
		request.FailbackDetailShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.FailbackDetail, dara.String("FailbackDetail"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.OtsDetail) {
		request.OtsDetailShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.OtsDetail, dara.String("OtsDetail"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.UdmDetail) {
		request.UdmDetailShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UdmDetail, dara.String("UdmDetail"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CrossAccountRoleName) {
		query["CrossAccountRoleName"] = request.CrossAccountRoleName
	}

	if !dara.IsNil(request.CrossAccountType) {
		query["CrossAccountType"] = request.CrossAccountType
	}

	if !dara.IsNil(request.CrossAccountUserId) {
		query["CrossAccountUserId"] = request.CrossAccountUserId
	}

	if !dara.IsNil(request.Edition) {
		query["Edition"] = request.Edition
	}

	if !dara.IsNil(request.FailbackDetailShrink) {
		query["FailbackDetail"] = request.FailbackDetailShrink
	}

	if !dara.IsNil(request.InitiatedByAck) {
		query["InitiatedByAck"] = request.InitiatedByAck
	}

	if !dara.IsNil(request.Options) {
		query["Options"] = request.Options
	}

	if !dara.IsNil(request.RestoreType) {
		query["RestoreType"] = request.RestoreType
	}

	if !dara.IsNil(request.SnapshotHash) {
		query["SnapshotHash"] = request.SnapshotHash
	}

	if !dara.IsNil(request.SnapshotId) {
		query["SnapshotId"] = request.SnapshotId
	}

	if !dara.IsNil(request.SourceType) {
		query["SourceType"] = request.SourceType
	}

	if !dara.IsNil(request.TargetBucket) {
		query["TargetBucket"] = request.TargetBucket
	}

	if !dara.IsNil(request.TargetContainer) {
		query["TargetContainer"] = request.TargetContainer
	}

	if !dara.IsNil(request.TargetContainerClusterId) {
		query["TargetContainerClusterId"] = request.TargetContainerClusterId
	}

	if !dara.IsNil(request.TargetCreateTime) {
		query["TargetCreateTime"] = request.TargetCreateTime
	}

	if !dara.IsNil(request.TargetFileSystemId) {
		query["TargetFileSystemId"] = request.TargetFileSystemId
	}

	if !dara.IsNil(request.TargetInstanceName) {
		query["TargetInstanceName"] = request.TargetInstanceName
	}

	if !dara.IsNil(request.TargetPrefix) {
		query["TargetPrefix"] = request.TargetPrefix
	}

	if !dara.IsNil(request.TargetTableName) {
		query["TargetTableName"] = request.TargetTableName
	}

	if !dara.IsNil(request.TargetTime) {
		query["TargetTime"] = request.TargetTime
	}

	if !dara.IsNil(request.UdmDetailShrink) {
		query["UdmDetail"] = request.UdmDetailShrink
	}

	if !dara.IsNil(request.UdmRegionId) {
		query["UdmRegionId"] = request.UdmRegionId
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Exclude) {
		body["Exclude"] = request.Exclude
	}

	if !dara.IsNil(request.Include) {
		body["Include"] = request.Include
	}

	if !dara.IsNil(request.OtsDetailShrink) {
		body["OtsDetail"] = request.OtsDetailShrink
	}

	if !dara.IsNil(request.TargetInstanceId) {
		body["TargetInstanceId"] = request.TargetInstanceId
	}

	if !dara.IsNil(request.TargetPath) {
		body["TargetPath"] = request.TargetPath
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateRestoreJob"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateRestoreJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a restore job.
//
// Description:
//
// - Creates a restore job based on the selected snapshot and restore destination.
//
// - The data source type must match the data source type of the restore destination.
//
// @param request - CreateRestoreJobRequest
//
// @return CreateRestoreJobResponse
func (client *Client) CreateRestoreJob(request *CreateRestoreJobRequest) (_result *CreateRestoreJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateRestoreJobResponse{}
	_body, _err := client.CreateRestoreJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Generates the parameters and signature required for a file upload URL.
//
// Description:
//
// 1. You can use the return values of this operation to upload files directly to the Object Storage Service (OSS) bucket of the service by using a form.
//
// 2. For more information about how to upload files to OSS by using a form, refer to the OSS documentation.
//
// 3. The service periodically purges files uploaded to OSS.
//
// @param request - CreateTempFileUploadUrlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateTempFileUploadUrlResponse
func (client *Client) CreateTempFileUploadUrlWithOptions(request *CreateTempFileUploadUrlRequest, runtime *dara.RuntimeOptions) (_result *CreateTempFileUploadUrlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FileName) {
		query["FileName"] = request.FileName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateTempFileUploadUrl"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateTempFileUploadUrlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Generates the parameters and signature required for a file upload URL.
//
// Description:
//
// 1. You can use the return values of this operation to upload files directly to the Object Storage Service (OSS) bucket of the service by using a form.
//
// 2. For more information about how to upload files to OSS by using a form, refer to the OSS documentation.
//
// 3. The service periodically purges files uploaded to OSS.
//
// @param request - CreateTempFileUploadUrlRequest
//
// @return CreateTempFileUploadUrlResponse
func (client *Client) CreateTempFileUploadUrl(request *CreateTempFileUploadUrlRequest) (_result *CreateTempFileUploadUrlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateTempFileUploadUrlResponse{}
	_body, _err := client.CreateTempFileUploadUrlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a backup vault.
//
// Description:
//
// - Each Alibaba Cloud account can create up to 100 backup vaults.
//
// - After a backup vault is created, its status is INITIALIZING, and an initialization task is automatically initiated. After the task succeeds, the status of the backup vault changes to CREATED. Only then can the vault be used for backup jobs.
//
//	Notice: Before you call this operation, make sure that you fully understand the billing methods and <props="china">[pricing](https://www.aliyun.com/price/detail/hbr?)<props="intl">[pricing](https://www.alibabacloud.com/zh/product/hybrid-backup-recovery/pricing?) of Cloud Backup.</notice>
//
// @param request - CreateVaultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateVaultResponse
func (client *Client) CreateVaultWithOptions(request *CreateVaultRequest, runtime *dara.RuntimeOptions) (_result *CreateVaultResponse, _err error) {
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

	if !dara.IsNil(request.EncryptType) {
		query["EncryptType"] = request.EncryptType
	}

	if !dara.IsNil(request.KmsKeyId) {
		query["KmsKeyId"] = request.KmsKeyId
	}

	if !dara.IsNil(request.Replication) {
		query["Replication"] = request.Replication
	}

	if !dara.IsNil(request.VaultName) {
		query["VaultName"] = request.VaultName
	}

	if !dara.IsNil(request.VaultRegionId) {
		query["VaultRegionId"] = request.VaultRegionId
	}

	if !dara.IsNil(request.VaultStorageClass) {
		query["VaultStorageClass"] = request.VaultStorageClass
	}

	if !dara.IsNil(request.VaultType) {
		query["VaultType"] = request.VaultType
	}

	if !dara.IsNil(request.WormEnabled) {
		query["WormEnabled"] = request.WormEnabled
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateVault"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateVaultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a backup vault.
//
// Description:
//
// - Each Alibaba Cloud account can create up to 100 backup vaults.
//
// - After a backup vault is created, its status is INITIALIZING, and an initialization task is automatically initiated. After the task succeeds, the status of the backup vault changes to CREATED. Only then can the vault be used for backup jobs.
//
//	Notice: Before you call this operation, make sure that you fully understand the billing methods and <props="china">[pricing](https://www.aliyun.com/price/detail/hbr?)<props="intl">[pricing](https://www.alibabacloud.com/zh/product/hybrid-backup-recovery/pricing?) of Cloud Backup.</notice>
//
// @param request - CreateVaultRequest
//
// @return CreateVaultResponse
func (client *Client) CreateVault(request *CreateVaultRequest) (_result *CreateVaultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateVaultResponse{}
	_body, _err := client.CreateVaultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Configures backup vault replication.
//
// Description:
//
// Call this operation in the region where the replication target vault is located.
//
// Make sure that you fully understand the billing methods and pricing of Cloud Backup before you call this operation.
//
// @param request - CreateVaultReplicationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateVaultReplicationResponse
func (client *Client) CreateVaultReplicationWithOptions(request *CreateVaultReplicationRequest, runtime *dara.RuntimeOptions) (_result *CreateVaultReplicationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ReplicationSourceRegionId) {
		query["ReplicationSourceRegionId"] = request.ReplicationSourceRegionId
	}

	if !dara.IsNil(request.ReplicationSourceVaultId) {
		query["ReplicationSourceVaultId"] = request.ReplicationSourceVaultId
	}

	if !dara.IsNil(request.ReplicationTargetVaultId) {
		query["ReplicationTargetVaultId"] = request.ReplicationTargetVaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateVaultReplication"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateVaultReplicationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Configures backup vault replication.
//
// Description:
//
// Call this operation in the region where the replication target vault is located.
//
// Make sure that you fully understand the billing methods and pricing of Cloud Backup before you call this operation.
//
// @param request - CreateVaultReplicationRequest
//
// @return CreateVaultReplicationResponse
func (client *Client) CreateVaultReplication(request *CreateVaultReplicationRequest) (_result *CreateVaultReplicationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateVaultReplicationResponse{}
	_body, _err := client.CreateVaultReplicationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Deprecated: OpenAPI DeleteAirEcsInstance is deprecated
//
// Summary:
//
// Removes a restore-only ECS instance from ECS Backup Essential Edition.
//
// @param tmpReq - DeleteAirEcsInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteAirEcsInstanceResponse
func (client *Client) DeleteAirEcsInstanceWithOptions(tmpReq *DeleteAirEcsInstanceRequest, runtime *dara.RuntimeOptions) (_result *DeleteAirEcsInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DeleteAirEcsInstanceShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.UninstallClientSourceTypes) {
		request.UninstallClientSourceTypesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UninstallClientSourceTypes, dara.String("UninstallClientSourceTypes"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.EcsInstanceId) {
		query["EcsInstanceId"] = request.EcsInstanceId
	}

	if !dara.IsNil(request.UninstallClientSourceTypesShrink) {
		query["UninstallClientSourceTypes"] = request.UninstallClientSourceTypesShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteAirEcsInstance"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteAirEcsInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Deprecated: OpenAPI DeleteAirEcsInstance is deprecated
//
// Summary:
//
// Removes a restore-only ECS instance from ECS Backup Essential Edition.
//
// @param request - DeleteAirEcsInstanceRequest
//
// @return DeleteAirEcsInstanceResponse
// Deprecated
func (client *Client) DeleteAirEcsInstance(request *DeleteAirEcsInstanceRequest) (_result *DeleteAirEcsInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteAirEcsInstanceResponse{}
	_body, _err := client.DeleteAirEcsInstanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a backup client.
//
// Description:
//
// - You cannot delete an active client that has received a heartbeat within the past hour. Use UninstallBackupClients to uninstall the client and change its state to inactive.
//
// - This operation cascade deletes resources associated with the client, including:
//
//   - Backup plans
//
//   - Backup jobs
//
//   - Snapshots
//
// @param request - DeleteBackupClientRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteBackupClientResponse
func (client *Client) DeleteBackupClientWithOptions(request *DeleteBackupClientRequest, runtime *dara.RuntimeOptions) (_result *DeleteBackupClientResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientId) {
		query["ClientId"] = request.ClientId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteBackupClient"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteBackupClientResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a backup client.
//
// Description:
//
// - You cannot delete an active client that has received a heartbeat within the past hour. Use UninstallBackupClients to uninstall the client and change its state to inactive.
//
// - This operation cascade deletes resources associated with the client, including:
//
//   - Backup plans
//
//   - Backup jobs
//
//   - Snapshots
//
// @param request - DeleteBackupClientRequest
//
// @return DeleteBackupClientResponse
func (client *Client) DeleteBackupClient(request *DeleteBackupClientRequest) (_result *DeleteBackupClientResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteBackupClientResponse{}
	_body, _err := client.DeleteBackupClientWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes the resources associated with a backup client.
//
// Description:
//
// Deletes only the resources associated with a backup client, including backup plans, backup jobs, and snapshots, without deleting the backup client itself.
//
// @param tmpReq - DeleteBackupClientResourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteBackupClientResourceResponse
func (client *Client) DeleteBackupClientResourceWithOptions(tmpReq *DeleteBackupClientResourceRequest, runtime *dara.RuntimeOptions) (_result *DeleteBackupClientResourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DeleteBackupClientResourceShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ClientIds) {
		request.ClientIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ClientIds, dara.String("ClientIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientIdsShrink) {
		query["ClientIds"] = request.ClientIdsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteBackupClientResource"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteBackupClientResourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes the resources associated with a backup client.
//
// Description:
//
// Deletes only the resources associated with a backup client, including backup plans, backup jobs, and snapshots, without deleting the backup client itself.
//
// @param request - DeleteBackupClientResourceRequest
//
// @return DeleteBackupClientResourceResponse
func (client *Client) DeleteBackupClientResource(request *DeleteBackupClientResourceRequest) (_result *DeleteBackupClientResourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteBackupClientResourceResponse{}
	_body, _err := client.DeleteBackupClientResourceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a backup plan.
//
// Description:
//
// - Deleting a backup plan performs a cascade delete on the associated backup jobs.
//
// - Deleting a backup plan does not delete existing snapshot files.
//
// @param request - DeleteBackupPlanRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteBackupPlanResponse
func (client *Client) DeleteBackupPlanWithOptions(request *DeleteBackupPlanRequest, runtime *dara.RuntimeOptions) (_result *DeleteBackupPlanResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Edition) {
		query["Edition"] = request.Edition
	}

	if !dara.IsNil(request.PlanId) {
		query["PlanId"] = request.PlanId
	}

	if !dara.IsNil(request.RequireNoRunningJobs) {
		query["RequireNoRunningJobs"] = request.RequireNoRunningJobs
	}

	if !dara.IsNil(request.SourceType) {
		query["SourceType"] = request.SourceType
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteBackupPlan"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteBackupPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a backup plan.
//
// Description:
//
// - Deleting a backup plan performs a cascade delete on the associated backup jobs.
//
// - Deleting a backup plan does not delete existing snapshot files.
//
// @param request - DeleteBackupPlanRequest
//
// @return DeleteBackupPlanResponse
func (client *Client) DeleteBackupPlan(request *DeleteBackupPlanRequest) (_result *DeleteBackupPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteBackupPlanResponse{}
	_body, _err := client.DeleteBackupPlanWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a client.
//
// @param request - DeleteClientRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteClientResponse
func (client *Client) DeleteClientWithOptions(request *DeleteClientRequest, runtime *dara.RuntimeOptions) (_result *DeleteClientResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientId) {
		query["ClientId"] = request.ClientId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteClient"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteClientResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a client.
//
// @param request - DeleteClientRequest
//
// @return DeleteClientResponse
func (client *Client) DeleteClient(request *DeleteClientRequest) (_result *DeleteClientResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteClientResponse{}
	_body, _err := client.DeleteClientWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Unregisters a container cluster record in Cloud Backup container backup. After the cluster is unregistered, backups under this container cluster cannot be restored.
//
// @param request - DeleteContainerClusterRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteContainerClusterResponse
func (client *Client) DeleteContainerClusterWithOptions(request *DeleteContainerClusterRequest, runtime *dara.RuntimeOptions) (_result *DeleteContainerClusterResponse, _err error) {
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

	if !dara.IsNil(request.Force) {
		query["Force"] = request.Force
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteContainerCluster"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteContainerClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Unregisters a container cluster record in Cloud Backup container backup. After the cluster is unregistered, backups under this container cluster cannot be restored.
//
// @param request - DeleteContainerClusterRequest
//
// @return DeleteContainerClusterResponse
func (client *Client) DeleteContainerCluster(request *DeleteContainerClusterRequest) (_result *DeleteContainerClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteContainerClusterResponse{}
	_body, _err := client.DeleteContainerClusterWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a cross-account management relationship.
//
// @param request - DeleteCrossAccountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteCrossAccountResponse
func (client *Client) DeleteCrossAccountWithOptions(request *DeleteCrossAccountRequest, runtime *dara.RuntimeOptions) (_result *DeleteCrossAccountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CrossAccountRoleName) {
		query["CrossAccountRoleName"] = request.CrossAccountRoleName
	}

	if !dara.IsNil(request.CrossAccountType) {
		query["CrossAccountType"] = request.CrossAccountType
	}

	if !dara.IsNil(request.CrossAccountUserId) {
		query["CrossAccountUserId"] = request.CrossAccountUserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteCrossAccount"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteCrossAccountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a cross-account management relationship.
//
// @param request - DeleteCrossAccountRequest
//
// @return DeleteCrossAccountResponse
func (client *Client) DeleteCrossAccount(request *DeleteCrossAccountRequest) (_result *DeleteCrossAccountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteCrossAccountResponse{}
	_body, _err := client.DeleteCrossAccountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an SAP HANA backup plan.
//
// Description:
//
// 备份计划关联了数据源与备份策略以及其他备份所需的信息。备份计划执行后会产生备份任务，记载备份进度与备份结果。如果备份任务成功，会产生一个备份快照。可以使用备份快照创建恢复任务。 一个备份计划仅支持一种数据源。 一个备份计划仅支持单个固定时间间隔的备份周期策略。 一个备份计划仅能向一个备份仓库进行备份。
//
// @param request - DeleteHanaBackupPlanRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteHanaBackupPlanResponse
func (client *Client) DeleteHanaBackupPlanWithOptions(request *DeleteHanaBackupPlanRequest, runtime *dara.RuntimeOptions) (_result *DeleteHanaBackupPlanResponse, _err error) {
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

	if !dara.IsNil(request.PlanId) {
		query["PlanId"] = request.PlanId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteHanaBackupPlan"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteHanaBackupPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an SAP HANA backup plan.
//
// Description:
//
// 备份计划关联了数据源与备份策略以及其他备份所需的信息。备份计划执行后会产生备份任务，记载备份进度与备份结果。如果备份任务成功，会产生一个备份快照。可以使用备份快照创建恢复任务。 一个备份计划仅支持一种数据源。 一个备份计划仅支持单个固定时间间隔的备份周期策略。 一个备份计划仅能向一个备份仓库进行备份。
//
// @param request - DeleteHanaBackupPlanRequest
//
// @return DeleteHanaBackupPlanResponse
func (client *Client) DeleteHanaBackupPlan(request *DeleteHanaBackupPlanRequest) (_result *DeleteHanaBackupPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteHanaBackupPlanResponse{}
	_body, _err := client.DeleteHanaBackupPlanWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an SAP HANA instance.
//
// Description:
//
// Deleting an instance deletes existing backup data and causes running backup and restore jobs to fail. Before you delete an instance, make sure that you no longer need the backup data of the instance and that no backup or restore jobs are running on the instance. In addition, you must enter the SID to confirm the deletion. The SID must match the HANA instance, start with a letter, and be exactly 3 characters in length. For more information, see [How to find SID](https://answers.sap.com/questions/555192/how-to-find-sid-user-and-instance-number-of-hana-d.html?).
//
// @param request - DeleteHanaInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteHanaInstanceResponse
func (client *Client) DeleteHanaInstanceWithOptions(request *DeleteHanaInstanceRequest, runtime *dara.RuntimeOptions) (_result *DeleteHanaInstanceResponse, _err error) {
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

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.Sid) {
		query["Sid"] = request.Sid
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteHanaInstance"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteHanaInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an SAP HANA instance.
//
// Description:
//
// Deleting an instance deletes existing backup data and causes running backup and restore jobs to fail. Before you delete an instance, make sure that you no longer need the backup data of the instance and that no backup or restore jobs are running on the instance. In addition, you must enter the SID to confirm the deletion. The SID must match the HANA instance, start with a letter, and be exactly 3 characters in length. For more information, see [How to find SID](https://answers.sap.com/questions/555192/how-to-find-sid-user-and-instance-number-of-hana-d.html?).
//
// @param request - DeleteHanaInstanceRequest
//
// @return DeleteHanaInstanceResponse
func (client *Client) DeleteHanaInstance(request *DeleteHanaInstanceRequest) (_result *DeleteHanaInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteHanaInstanceResponse{}
	_body, _err := client.DeleteHanaInstanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Dissociates a data source from a policy. After the dissociation, the policy can no longer protect the data source. Proceed with caution.
//
// @param tmpReq - DeletePolicyBindingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeletePolicyBindingResponse
func (client *Client) DeletePolicyBindingWithOptions(tmpReq *DeletePolicyBindingRequest, runtime *dara.RuntimeOptions) (_result *DeletePolicyBindingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DeletePolicyBindingShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.DataSourceIds) {
		request.DataSourceIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DataSourceIds, dara.String("DataSourceIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.SourceType) {
		query["SourceType"] = request.SourceType
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DataSourceIdsShrink) {
		body["DataSourceIds"] = request.DataSourceIdsShrink
	}

	if !dara.IsNil(request.PolicyId) {
		body["PolicyId"] = request.PolicyId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeletePolicyBinding"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeletePolicyBindingResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Dissociates a data source from a policy. After the dissociation, the policy can no longer protect the data source. Proceed with caution.
//
// @param request - DeletePolicyBindingRequest
//
// @return DeletePolicyBindingResponse
func (client *Client) DeletePolicyBinding(request *DeletePolicyBindingRequest) (_result *DeletePolicyBindingResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeletePolicyBindingResponse{}
	_body, _err := client.DeletePolicyBindingWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a policy.
//
// Description:
//
// Deletes a policy and disassociates it from all data sources bound to the policy. Proceed with caution.
//
// @param request - DeletePolicyV2Request
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeletePolicyV2Response
func (client *Client) DeletePolicyV2WithOptions(request *DeletePolicyV2Request, runtime *dara.RuntimeOptions) (_result *DeletePolicyV2Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.PolicyId) {
		body["PolicyId"] = request.PolicyId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeletePolicyV2"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeletePolicyV2Response{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a policy.
//
// Description:
//
// Deletes a policy and disassociates it from all data sources bound to the policy. Proceed with caution.
//
// @param request - DeletePolicyV2Request
//
// @return DeletePolicyV2Response
func (client *Client) DeletePolicyV2(request *DeletePolicyV2Request) (_result *DeletePolicyV2Response, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeletePolicyV2Response{}
	_body, _err := client.DeletePolicyV2WithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a backup snapshot.
//
// @param request - DeleteSnapshotRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteSnapshotResponse
func (client *Client) DeleteSnapshotWithOptions(request *DeleteSnapshotRequest, runtime *dara.RuntimeOptions) (_result *DeleteSnapshotResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientId) {
		query["ClientId"] = request.ClientId
	}

	if !dara.IsNil(request.Force) {
		query["Force"] = request.Force
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.SnapshotId) {
		query["SnapshotId"] = request.SnapshotId
	}

	if !dara.IsNil(request.SourceType) {
		query["SourceType"] = request.SourceType
	}

	if !dara.IsNil(request.Token) {
		query["Token"] = request.Token
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteSnapshot"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteSnapshotResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a backup snapshot.
//
// @param request - DeleteSnapshotRequest
//
// @return DeleteSnapshotResponse
func (client *Client) DeleteSnapshot(request *DeleteSnapshotRequest) (_result *DeleteSnapshotResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteSnapshotResponse{}
	_body, _err := client.DeleteSnapshotWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Cancels a protected disk.
//
// @param request - DeleteUdmDiskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteUdmDiskResponse
func (client *Client) DeleteUdmDiskWithOptions(request *DeleteUdmDiskRequest, runtime *dara.RuntimeOptions) (_result *DeleteUdmDiskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DiskId) {
		query["DiskId"] = request.DiskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteUdmDisk"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteUdmDiskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Cancels a protected disk.
//
// @param request - DeleteUdmDiskRequest
//
// @return DeleteUdmDiskResponse
func (client *Client) DeleteUdmDisk(request *DeleteUdmDiskRequest) (_result *DeleteUdmDiskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteUdmDiskResponse{}
	_body, _err := client.DeleteUdmDiskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Cancels protection for an ECS instance backup.
//
// @param request - DeleteUdmEcsInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteUdmEcsInstanceResponse
func (client *Client) DeleteUdmEcsInstanceWithOptions(request *DeleteUdmEcsInstanceRequest, runtime *dara.RuntimeOptions) (_result *DeleteUdmEcsInstanceResponse, _err error) {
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteUdmEcsInstance"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteUdmEcsInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Cancels protection for an ECS instance backup.
//
// @param request - DeleteUdmEcsInstanceRequest
//
// @return DeleteUdmEcsInstanceResponse
func (client *Client) DeleteUdmEcsInstance(request *DeleteUdmEcsInstanceRequest) (_result *DeleteUdmEcsInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteUdmEcsInstanceResponse{}
	_body, _err := client.DeleteUdmEcsInstanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a backup vault.
//
// Description:
//
// - You cannot delete a vault that was created within the last 2 hours and is in the INITIALIZING state.
//
// - Resources associated with the backup vault are also deleted, including legacy file clients, backup plans, backup jobs, snapshots, and restore jobs.
//
// @param request - DeleteVaultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteVaultResponse
func (client *Client) DeleteVaultWithOptions(request *DeleteVaultRequest, runtime *dara.RuntimeOptions) (_result *DeleteVaultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.Token) {
		query["Token"] = request.Token
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteVault"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteVaultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a backup vault.
//
// Description:
//
// - You cannot delete a vault that was created within the last 2 hours and is in the INITIALIZING state.
//
// - Resources associated with the backup vault are also deleted, including legacy file clients, backup plans, backup jobs, snapshots, and restore jobs.
//
// @param request - DeleteVaultRequest
//
// @return DeleteVaultResponse
func (client *Client) DeleteVault(request *DeleteVaultRequest) (_result *DeleteVaultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteVaultResponse{}
	_body, _err := client.DeleteVaultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Stops backup vault replication.
//
// Description:
//
// Call this operation in the region where the replication target vault is located.
//
// @param request - DeleteVaultReplicationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteVaultReplicationResponse
func (client *Client) DeleteVaultReplicationWithOptions(request *DeleteVaultReplicationRequest, runtime *dara.RuntimeOptions) (_result *DeleteVaultReplicationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ReplicationSourceRegionId) {
		query["ReplicationSourceRegionId"] = request.ReplicationSourceRegionId
	}

	if !dara.IsNil(request.ReplicationSourceVaultId) {
		query["ReplicationSourceVaultId"] = request.ReplicationSourceVaultId
	}

	if !dara.IsNil(request.ReplicationTargetVaultId) {
		query["ReplicationTargetVaultId"] = request.ReplicationTargetVaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteVaultReplication"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteVaultReplicationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Stops backup vault replication.
//
// Description:
//
// Call this operation in the region where the replication target vault is located.
//
// @param request - DeleteVaultReplicationRequest
//
// @return DeleteVaultReplicationResponse
func (client *Client) DeleteVaultReplication(request *DeleteVaultReplicationRequest) (_result *DeleteVaultReplicationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteVaultReplicationResponse{}
	_body, _err := client.DeleteVaultReplicationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of one or more backup clients that meet the specified conditions.
//
// @param tmpReq - DescribeBackupClientsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeBackupClientsResponse
func (client *Client) DescribeBackupClientsWithOptions(tmpReq *DescribeBackupClientsRequest, runtime *dara.RuntimeOptions) (_result *DescribeBackupClientsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DescribeBackupClientsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ClientIds) {
		request.ClientIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ClientIds, dara.String("ClientIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.InstanceIds) {
		request.InstanceIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.InstanceIds, dara.String("InstanceIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientType) {
		query["ClientType"] = request.ClientType
	}

	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.CrossAccountRoleName) {
		query["CrossAccountRoleName"] = request.CrossAccountRoleName
	}

	if !dara.IsNil(request.CrossAccountType) {
		query["CrossAccountType"] = request.CrossAccountType
	}

	if !dara.IsNil(request.CrossAccountUserId) {
		query["CrossAccountUserId"] = request.CrossAccountUserId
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

	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientIdsShrink) {
		body["ClientIds"] = request.ClientIdsShrink
	}

	if !dara.IsNil(request.InstanceIdsShrink) {
		body["InstanceIds"] = request.InstanceIdsShrink
	}

	if !dara.IsNil(request.Tag) {
		body["Tag"] = request.Tag
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeBackupClients"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeBackupClientsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of one or more backup clients that meet the specified conditions.
//
// @param request - DescribeBackupClientsRequest
//
// @return DescribeBackupClientsResponse
func (client *Client) DescribeBackupClients(request *DescribeBackupClientsRequest) (_result *DescribeBackupClientsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeBackupClientsResponse{}
	_body, _err := client.DescribeBackupClientsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries one or more backup jobs that meet the specified conditions.
//
// @param request - DescribeBackupJobs2Request
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeBackupJobs2Response
func (client *Client) DescribeBackupJobs2WithOptions(request *DescribeBackupJobs2Request, runtime *dara.RuntimeOptions) (_result *DescribeBackupJobs2Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Edition) {
		query["Edition"] = request.Edition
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

	if !dara.IsNil(request.SortDirection) {
		query["SortDirection"] = request.SortDirection
	}

	if !dara.IsNil(request.SourceType) {
		query["SourceType"] = request.SourceType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeBackupJobs2"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeBackupJobs2Response{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries one or more backup jobs that meet the specified conditions.
//
// @param request - DescribeBackupJobs2Request
//
// @return DescribeBackupJobs2Response
func (client *Client) DescribeBackupJobs2(request *DescribeBackupJobs2Request) (_result *DescribeBackupJobs2Response, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeBackupJobs2Response{}
	_body, _err := client.DescribeBackupJobs2WithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries one or more backup plans that meet the specified conditions.
//
// @param request - DescribeBackupPlansRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeBackupPlansResponse
func (client *Client) DescribeBackupPlansWithOptions(request *DescribeBackupPlansRequest, runtime *dara.RuntimeOptions) (_result *DescribeBackupPlansResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Edition) {
		query["Edition"] = request.Edition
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

	if !dara.IsNil(request.SourceType) {
		query["SourceType"] = request.SourceType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeBackupPlans"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeBackupPlansResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries one or more backup plans that meet the specified conditions.
//
// @param request - DescribeBackupPlansRequest
//
// @return DescribeBackupPlansResponse
func (client *Client) DescribeBackupPlans(request *DescribeBackupPlansRequest) (_result *DescribeBackupPlansResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeBackupPlansResponse{}
	_body, _err := client.DescribeBackupPlansWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries one or more Cloud Backup clients that meet the specified conditions.
//
// Description:
//
// This operation is applicable only to SAP HANA backup. For Cloud Backup clients of other data sources, call the DescribeBackupClients operation.
//
// @param request - DescribeClientsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeClientsResponse
func (client *Client) DescribeClientsWithOptions(request *DescribeClientsRequest, runtime *dara.RuntimeOptions) (_result *DescribeClientsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientId) {
		query["ClientId"] = request.ClientId
	}

	if !dara.IsNil(request.ClientType) {
		query["ClientType"] = request.ClientType
	}

	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.SourceType) {
		query["SourceType"] = request.SourceType
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeClients"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeClientsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries one or more Cloud Backup clients that meet the specified conditions.
//
// Description:
//
// This operation is applicable only to SAP HANA backup. For Cloud Backup clients of other data sources, call the DescribeBackupClients operation.
//
// @param request - DescribeClientsRequest
//
// @return DescribeClientsResponse
func (client *Client) DescribeClients(request *DescribeClientsRequest) (_result *DescribeClientsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeClientsResponse{}
	_body, _err := client.DescribeClientsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries one or more container clusters that meet the specified conditions.
//
// Description:
//
// Used only for integration with Container Service for Kubernetes (ACK).
//
// @param request - DescribeContainerClusterRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeContainerClusterResponse
func (client *Client) DescribeContainerClusterWithOptions(request *DescribeContainerClusterRequest, runtime *dara.RuntimeOptions) (_result *DescribeContainerClusterResponse, _err error) {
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

	if !dara.IsNil(request.Identifier) {
		query["Identifier"] = request.Identifier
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
		Action:      dara.String("DescribeContainerCluster"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeContainerClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries one or more container clusters that meet the specified conditions.
//
// Description:
//
// Used only for integration with Container Service for Kubernetes (ACK).
//
// @param request - DescribeContainerClusterRequest
//
// @return DescribeContainerClusterResponse
func (client *Client) DescribeContainerCluster(request *DescribeContainerClusterRequest) (_result *DescribeContainerClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeContainerClusterResponse{}
	_body, _err := client.DescribeContainerClusterWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the resources in a container cluster.
//
// @param request - DescribeContainerResourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeContainerResourceResponse
func (client *Client) DescribeContainerResourceWithOptions(request *DescribeContainerResourceRequest, runtime *dara.RuntimeOptions) (_result *DescribeContainerResourceResponse, _err error) {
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

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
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
		Action:      dara.String("DescribeContainerResource"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeContainerResourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the resources in a container cluster.
//
// @param request - DescribeContainerResourceRequest
//
// @return DescribeContainerResourceResponse
func (client *Client) DescribeContainerResource(request *DescribeContainerResourceRequest) (_result *DescribeContainerResourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeContainerResourceResponse{}
	_body, _err := client.DescribeContainerResourceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries cross-account management relationships.
//
// @param request - DescribeCrossAccountsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCrossAccountsResponse
func (client *Client) DescribeCrossAccountsWithOptions(request *DescribeCrossAccountsRequest, runtime *dara.RuntimeOptions) (_result *DescribeCrossAccountsResponse, _err error) {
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCrossAccounts"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCrossAccountsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries cross-account management relationships.
//
// @param request - DescribeCrossAccountsRequest
//
// @return DescribeCrossAccountsResponse
func (client *Client) DescribeCrossAccounts(request *DescribeCrossAccountsRequest) (_result *DescribeCrossAccountsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCrossAccountsResponse{}
	_body, _err := client.DescribeCrossAccountsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of data sources.
//
// @param request - DescribeDataSourcesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDataSourcesResponse
func (client *Client) DescribeDataSourcesWithOptions(request *DescribeDataSourcesRequest, runtime *dara.RuntimeOptions) (_result *DescribeDataSourcesResponse, _err error) {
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

	if !dara.IsNil(request.DataSourceId) {
		query["DataSourceId"] = request.DataSourceId
	}

	if !dara.IsNil(request.DataSourceName) {
		query["DataSourceName"] = request.DataSourceName
	}

	if !dara.IsNil(request.DataSourceType) {
		query["DataSourceType"] = request.DataSourceType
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
		Action:      dara.String("DescribeDataSources"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDataSourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of data sources.
//
// @param request - DescribeDataSourcesRequest
//
// @return DescribeDataSourcesResponse
func (client *Client) DescribeDataSources(request *DescribeDataSourcesRequest) (_result *DescribeDataSourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDataSourcesResponse{}
	_body, _err := client.DescribeDataSourcesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the free trial activation status and expiration time of a specified feature. Currently, only free trial information for Tablestore backup is supported.
//
// @param request - DescribeFeatureTrialInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeFeatureTrialInfoResponse
func (client *Client) DescribeFeatureTrialInfoWithOptions(request *DescribeFeatureTrialInfoRequest, runtime *dara.RuntimeOptions) (_result *DescribeFeatureTrialInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FeatureType) {
		query["FeatureType"] = request.FeatureType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeFeatureTrialInfo"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeFeatureTrialInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the free trial activation status and expiration time of a specified feature. Currently, only free trial information for Tablestore backup is supported.
//
// @param request - DescribeFeatureTrialInfoRequest
//
// @return DescribeFeatureTrialInfoResponse
func (client *Client) DescribeFeatureTrialInfo(request *DescribeFeatureTrialInfoRequest) (_result *DescribeFeatureTrialInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeFeatureTrialInfoResponse{}
	_body, _err := client.DescribeFeatureTrialInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries for one or more SAP HANA backup plans that match specified criteria.
//
// @param request - DescribeHanaBackupPlansRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeHanaBackupPlansResponse
func (client *Client) DescribeHanaBackupPlansWithOptions(request *DescribeHanaBackupPlansRequest, runtime *dara.RuntimeOptions) (_result *DescribeHanaBackupPlansResponse, _err error) {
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

	if !dara.IsNil(request.DatabaseName) {
		query["DatabaseName"] = request.DatabaseName
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeHanaBackupPlans"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeHanaBackupPlansResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries for one or more SAP HANA backup plans that match specified criteria.
//
// @param request - DescribeHanaBackupPlansRequest
//
// @return DescribeHanaBackupPlansResponse
func (client *Client) DescribeHanaBackupPlans(request *DescribeHanaBackupPlansRequest) (_result *DescribeHanaBackupPlansResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeHanaBackupPlansResponse{}
	_body, _err := client.DescribeHanaBackupPlansWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the backup parameters of an SAP HANA database.
//
// Description:
//
// To query the backup retention period of a database, call DescribeHanaRetentionSetting.
//
// @param request - DescribeHanaBackupSettingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeHanaBackupSettingResponse
func (client *Client) DescribeHanaBackupSettingWithOptions(request *DescribeHanaBackupSettingRequest, runtime *dara.RuntimeOptions) (_result *DescribeHanaBackupSettingResponse, _err error) {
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

	if !dara.IsNil(request.DatabaseName) {
		query["DatabaseName"] = request.DatabaseName
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeHanaBackupSetting"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeHanaBackupSettingResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the backup parameters of an SAP HANA database.
//
// Description:
//
// To query the backup retention period of a database, call DescribeHanaRetentionSetting.
//
// @param request - DescribeHanaBackupSettingRequest
//
// @return DescribeHanaBackupSettingResponse
func (client *Client) DescribeHanaBackupSetting(request *DescribeHanaBackupSettingRequest) (_result *DescribeHanaBackupSettingResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeHanaBackupSettingResponse{}
	_body, _err := client.DescribeHanaBackupSettingWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries one or more SAP HANA backups that meet the specified conditions.
//
// Description:
//
// After you call DescribeHanaBackupsAsync to query SAP HANA backups that meet the specified conditions, call the DescribeTask operation to query the final result.
//
// @param request - DescribeHanaBackupsAsyncRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeHanaBackupsAsyncResponse
func (client *Client) DescribeHanaBackupsAsyncWithOptions(request *DescribeHanaBackupsAsyncRequest, runtime *dara.RuntimeOptions) (_result *DescribeHanaBackupsAsyncResponse, _err error) {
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

	if !dara.IsNil(request.DatabaseName) {
		query["DatabaseName"] = request.DatabaseName
	}

	if !dara.IsNil(request.IncludeDifferential) {
		query["IncludeDifferential"] = request.IncludeDifferential
	}

	if !dara.IsNil(request.IncludeIncremental) {
		query["IncludeIncremental"] = request.IncludeIncremental
	}

	if !dara.IsNil(request.IncludeLog) {
		query["IncludeLog"] = request.IncludeLog
	}

	if !dara.IsNil(request.LogPosition) {
		query["LogPosition"] = request.LogPosition
	}

	if !dara.IsNil(request.Mode) {
		query["Mode"] = request.Mode
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RecoveryPointInTime) {
		query["RecoveryPointInTime"] = request.RecoveryPointInTime
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.Source) {
		query["Source"] = request.Source
	}

	if !dara.IsNil(request.SourceClusterId) {
		query["SourceClusterId"] = request.SourceClusterId
	}

	if !dara.IsNil(request.SystemCopy) {
		query["SystemCopy"] = request.SystemCopy
	}

	if !dara.IsNil(request.UseBackint) {
		query["UseBackint"] = request.UseBackint
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	if !dara.IsNil(request.VolumeId) {
		query["VolumeId"] = request.VolumeId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeHanaBackupsAsync"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeHanaBackupsAsyncResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries one or more SAP HANA backups that meet the specified conditions.
//
// Description:
//
// After you call DescribeHanaBackupsAsync to query SAP HANA backups that meet the specified conditions, call the DescribeTask operation to query the final result.
//
// @param request - DescribeHanaBackupsAsyncRequest
//
// @return DescribeHanaBackupsAsyncResponse
func (client *Client) DescribeHanaBackupsAsync(request *DescribeHanaBackupsAsyncRequest) (_result *DescribeHanaBackupsAsyncResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeHanaBackupsAsyncResponse{}
	_body, _err := client.DescribeHanaBackupsAsyncWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries SAP HANA database information.
//
// Description:
//
// After you register an SAP HANA instance and install a backup client, you can call this operation to query SAP HANA database information. To start or stop a database, call the StartHanaDatabaseAsync or StopHanaDatabaseAsync operation.
//
// @param request - DescribeHanaDatabasesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeHanaDatabasesResponse
func (client *Client) DescribeHanaDatabasesWithOptions(request *DescribeHanaDatabasesRequest, runtime *dara.RuntimeOptions) (_result *DescribeHanaDatabasesResponse, _err error) {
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

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeHanaDatabases"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeHanaDatabasesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries SAP HANA database information.
//
// Description:
//
// After you register an SAP HANA instance and install a backup client, you can call this operation to query SAP HANA database information. To start or stop a database, call the StartHanaDatabaseAsync or StopHanaDatabaseAsync operation.
//
// @param request - DescribeHanaDatabasesRequest
//
// @return DescribeHanaDatabasesResponse
func (client *Client) DescribeHanaDatabases(request *DescribeHanaDatabasesRequest) (_result *DescribeHanaDatabasesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeHanaDatabasesResponse{}
	_body, _err := client.DescribeHanaDatabasesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries one or more SAP HANA instances that meet the specified conditions.
//
// @param request - DescribeHanaInstancesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeHanaInstancesResponse
func (client *Client) DescribeHanaInstancesWithOptions(request *DescribeHanaInstancesRequest, runtime *dara.RuntimeOptions) (_result *DescribeHanaInstancesResponse, _err error) {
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

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Tag) {
		body["Tag"] = request.Tag
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeHanaInstances"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeHanaInstancesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries one or more SAP HANA instances that meet the specified conditions.
//
// @param request - DescribeHanaInstancesRequest
//
// @return DescribeHanaInstancesResponse
func (client *Client) DescribeHanaInstances(request *DescribeHanaInstancesRequest) (_result *DescribeHanaInstancesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeHanaInstancesResponse{}
	_body, _err := client.DescribeHanaInstancesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries SAP HANA restore jobs that meet the specified conditions.
//
// @param request - DescribeHanaRestoresRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeHanaRestoresResponse
func (client *Client) DescribeHanaRestoresWithOptions(request *DescribeHanaRestoresRequest, runtime *dara.RuntimeOptions) (_result *DescribeHanaRestoresResponse, _err error) {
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

	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.DatabaseName) {
		query["DatabaseName"] = request.DatabaseName
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.RestoreId) {
		query["RestoreId"] = request.RestoreId
	}

	if !dara.IsNil(request.RestoreStatus) {
		query["RestoreStatus"] = request.RestoreStatus
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeHanaRestores"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeHanaRestoresResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries SAP HANA restore jobs that meet the specified conditions.
//
// @param request - DescribeHanaRestoresRequest
//
// @return DescribeHanaRestoresResponse
func (client *Client) DescribeHanaRestores(request *DescribeHanaRestoresRequest) (_result *DescribeHanaRestoresResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeHanaRestoresResponse{}
	_body, _err := client.DescribeHanaRestoresWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the retention period of a database.
//
// Description:
//
// - To query the backup parameters of a database, call DescribeHanaBackupSetting.
//
// - After the backup retention period of SAP HANA expires, Cloud Backup automatically clears expired BACKINT backups, catalog records related to file backups, and data. The cleared data cannot be recovered. Configure the backup retention period based on your business requirements.
//
// @param request - DescribeHanaRetentionSettingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeHanaRetentionSettingResponse
func (client *Client) DescribeHanaRetentionSettingWithOptions(request *DescribeHanaRetentionSettingRequest, runtime *dara.RuntimeOptions) (_result *DescribeHanaRetentionSettingResponse, _err error) {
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

	if !dara.IsNil(request.DatabaseName) {
		query["DatabaseName"] = request.DatabaseName
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeHanaRetentionSetting"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeHanaRetentionSettingResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the retention period of a database.
//
// Description:
//
// - To query the backup parameters of a database, call DescribeHanaBackupSetting.
//
// - After the backup retention period of SAP HANA expires, Cloud Backup automatically clears expired BACKINT backups, catalog records related to file backups, and data. The cleared data cannot be recovered. Configure the backup retention period based on your business requirements.
//
// @param request - DescribeHanaRetentionSettingRequest
//
// @return DescribeHanaRetentionSettingResponse
func (client *Client) DescribeHanaRetentionSetting(request *DescribeHanaRetentionSettingRequest) (_result *DescribeHanaRetentionSettingResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeHanaRetentionSettingResponse{}
	_body, _err := client.DescribeHanaRetentionSettingWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details about Tablestore instances that are backed up.
//
// @param request - DescribeOtsTableSnapshotsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeOtsTableSnapshotsResponse
func (client *Client) DescribeOtsTableSnapshotsWithOptions(request *DescribeOtsTableSnapshotsRequest, runtime *dara.RuntimeOptions) (_result *DescribeOtsTableSnapshotsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CrossAccountRoleName) {
		query["CrossAccountRoleName"] = request.CrossAccountRoleName
	}

	if !dara.IsNil(request.CrossAccountType) {
		query["CrossAccountType"] = request.CrossAccountType
	}

	if !dara.IsNil(request.CrossAccountUserId) {
		query["CrossAccountUserId"] = request.CrossAccountUserId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.EndTime) {
		body["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Limit) {
		body["Limit"] = request.Limit
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.OtsInstances) {
		bodyFlat["OtsInstances"] = request.OtsInstances
	}

	if !dara.IsNil(request.SnapshotIds) {
		bodyFlat["SnapshotIds"] = request.SnapshotIds
	}

	if !dara.IsNil(request.StartTime) {
		body["StartTime"] = request.StartTime
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeOtsTableSnapshots"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeOtsTableSnapshotsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details about Tablestore instances that are backed up.
//
// @param request - DescribeOtsTableSnapshotsRequest
//
// @return DescribeOtsTableSnapshotsResponse
func (client *Client) DescribeOtsTableSnapshots(request *DescribeOtsTableSnapshotsRequest) (_result *DescribeOtsTableSnapshotsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeOtsTableSnapshotsResponse{}
	_body, _err := client.DescribeOtsTableSnapshotsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries one or more policies.
//
// @param tmpReq - DescribePoliciesV2Request
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribePoliciesV2Response
func (client *Client) DescribePoliciesV2WithOptions(tmpReq *DescribePoliciesV2Request, runtime *dara.RuntimeOptions) (_result *DescribePoliciesV2Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DescribePoliciesV2ShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Accounts) {
		request.AccountsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Accounts, dara.String("Accounts"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AccountScope) {
		body["AccountScope"] = request.AccountScope
	}

	if !dara.IsNil(request.AccountsShrink) {
		body["Accounts"] = request.AccountsShrink
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PolicyId) {
		body["PolicyId"] = request.PolicyId
	}

	if !dara.IsNil(request.RuleScope) {
		body["RuleScope"] = request.RuleScope
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribePoliciesV2"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribePoliciesV2Response{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries one or more policies.
//
// @param request - DescribePoliciesV2Request
//
// @return DescribePoliciesV2Response
func (client *Client) DescribePoliciesV2(request *DescribePoliciesV2Request) (_result *DescribePoliciesV2Response, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribePoliciesV2Response{}
	_body, _err := client.DescribePoliciesV2WithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries one or more data sources bound to a policy, or queries one or more policies bound to a data source.
//
// @param tmpReq - DescribePolicyBindingsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribePolicyBindingsResponse
func (client *Client) DescribePolicyBindingsWithOptions(tmpReq *DescribePolicyBindingsRequest, runtime *dara.RuntimeOptions) (_result *DescribePolicyBindingsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DescribePolicyBindingsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.DataSourceIds) {
		request.DataSourceIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DataSourceIds, dara.String("DataSourceIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.Filters) {
		query["Filters"] = request.Filters
	}

	if !dara.IsNil(request.SourceType) {
		query["SourceType"] = request.SourceType
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DataSourceIdsShrink) {
		body["DataSourceIds"] = request.DataSourceIdsShrink
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PolicyId) {
		body["PolicyId"] = request.PolicyId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribePolicyBindings"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribePolicyBindingsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries one or more data sources bound to a policy, or queries one or more policies bound to a data source.
//
// @param request - DescribePolicyBindingsRequest
//
// @return DescribePolicyBindingsResponse
func (client *Client) DescribePolicyBindings(request *DescribePolicyBindingsRequest) (_result *DescribePolicyBindingsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribePolicyBindingsResponse{}
	_body, _err := client.DescribePolicyBindingsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the tables of recoverable Tablestore instances.
//
// @param request - DescribeRecoverableOtsInstancesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeRecoverableOtsInstancesResponse
func (client *Client) DescribeRecoverableOtsInstancesWithOptions(request *DescribeRecoverableOtsInstancesRequest, runtime *dara.RuntimeOptions) (_result *DescribeRecoverableOtsInstancesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CrossAccountRoleName) {
		query["CrossAccountRoleName"] = request.CrossAccountRoleName
	}

	if !dara.IsNil(request.CrossAccountType) {
		query["CrossAccountType"] = request.CrossAccountType
	}

	if !dara.IsNil(request.CrossAccountUserId) {
		query["CrossAccountUserId"] = request.CrossAccountUserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeRecoverableOtsInstances"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeRecoverableOtsInstancesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the tables of recoverable Tablestore instances.
//
// @param request - DescribeRecoverableOtsInstancesRequest
//
// @return DescribeRecoverableOtsInstancesResponse
func (client *Client) DescribeRecoverableOtsInstances(request *DescribeRecoverableOtsInstancesRequest) (_result *DescribeRecoverableOtsInstancesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeRecoverableOtsInstancesResponse{}
	_body, _err := client.DescribeRecoverableOtsInstancesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the available regions.
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeRegionsResponse
func (client *Client) DescribeRegionsWithOptions(runtime *dara.RuntimeOptions) (_result *DescribeRegionsResponse, _err error) {
	req := &openapiutil.OpenApiRequest{}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeRegions"),
		Version:     dara.String("2017-09-08"),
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
// Queries the available regions.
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
// Queries one or more restore jobs that match the specified conditions.
//
// @param request - DescribeRestoreJobs2Request
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeRestoreJobs2Response
func (client *Client) DescribeRestoreJobs2WithOptions(request *DescribeRestoreJobs2Request, runtime *dara.RuntimeOptions) (_result *DescribeRestoreJobs2Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Edition) {
		query["Edition"] = request.Edition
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

	if !dara.IsNil(request.RestoreType) {
		query["RestoreType"] = request.RestoreType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeRestoreJobs2"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeRestoreJobs2Response{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries one or more restore jobs that match the specified conditions.
//
// @param request - DescribeRestoreJobs2Request
//
// @return DescribeRestoreJobs2Response
func (client *Client) DescribeRestoreJobs2(request *DescribeRestoreJobs2Request) (_result *DescribeRestoreJobs2Response, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeRestoreJobs2Response{}
	_body, _err := client.DescribeRestoreJobs2WithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries an asynchronous job.
//
// @param request - DescribeTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeTaskResponse
func (client *Client) DescribeTaskWithOptions(request *DescribeTaskRequest, runtime *dara.RuntimeOptions) (_result *DescribeTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	if !dara.IsNil(request.Token) {
		query["Token"] = request.Token
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeTask"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries an asynchronous job.
//
// @param request - DescribeTaskRequest
//
// @return DescribeTaskResponse
func (client *Client) DescribeTask(request *DescribeTaskRequest) (_result *DescribeTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeTaskResponse{}
	_body, _err := client.DescribeTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries instance backup snapshots.
//
// @param tmpReq - DescribeUdmSnapshotsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeUdmSnapshotsResponse
func (client *Client) DescribeUdmSnapshotsWithOptions(tmpReq *DescribeUdmSnapshotsRequest, runtime *dara.RuntimeOptions) (_result *DescribeUdmSnapshotsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DescribeUdmSnapshotsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.SnapshotIds) {
		request.SnapshotIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SnapshotIds, dara.String("SnapshotIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DiskId) {
		query["DiskId"] = request.DiskId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.JobId) {
		query["JobId"] = request.JobId
	}

	if !dara.IsNil(request.SourceType) {
		query["SourceType"] = request.SourceType
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.UdmRegionId) {
		query["UdmRegionId"] = request.UdmRegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.SnapshotIdsShrink) {
		body["SnapshotIds"] = request.SnapshotIdsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeUdmSnapshots"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeUdmSnapshotsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries instance backup snapshots.
//
// @param request - DescribeUdmSnapshotsRequest
//
// @return DescribeUdmSnapshotsResponse
func (client *Client) DescribeUdmSnapshots(request *DescribeUdmSnapshotsRequest) (_result *DescribeUdmSnapshotsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeUdmSnapshotsResponse{}
	_body, _err := client.DescribeUdmSnapshotsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the regions available for cross-region replication of a backup vault.
//
// @param request - DescribeVaultReplicationRegionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeVaultReplicationRegionsResponse
func (client *Client) DescribeVaultReplicationRegionsWithOptions(request *DescribeVaultReplicationRegionsRequest, runtime *dara.RuntimeOptions) (_result *DescribeVaultReplicationRegionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Token) {
		query["Token"] = request.Token
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeVaultReplicationRegions"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeVaultReplicationRegionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the regions available for cross-region replication of a backup vault.
//
// @param request - DescribeVaultReplicationRegionsRequest
//
// @return DescribeVaultReplicationRegionsResponse
func (client *Client) DescribeVaultReplicationRegions(request *DescribeVaultReplicationRegionsRequest) (_result *DescribeVaultReplicationRegionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeVaultReplicationRegionsResponse{}
	_body, _err := client.DescribeVaultReplicationRegionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of one or more backup vaults that meet specific conditions.
//
// @param request - DescribeVaultsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeVaultsResponse
func (client *Client) DescribeVaultsWithOptions(request *DescribeVaultsRequest, runtime *dara.RuntimeOptions) (_result *DescribeVaultsResponse, _err error) {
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

	if !dara.IsNil(request.Replication) {
		query["Replication"] = request.Replication
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	if !dara.IsNil(request.VaultName) {
		query["VaultName"] = request.VaultName
	}

	if !dara.IsNil(request.VaultOwnerId) {
		query["VaultOwnerId"] = request.VaultOwnerId
	}

	if !dara.IsNil(request.VaultRegionId) {
		query["VaultRegionId"] = request.VaultRegionId
	}

	if !dara.IsNil(request.VaultType) {
		query["VaultType"] = request.VaultType
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Tag) {
		body["Tag"] = request.Tag
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeVaults"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeVaultsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of one or more backup vaults that meet specific conditions.
//
// @param request - DescribeVaultsRequest
//
// @return DescribeVaultsResponse
func (client *Client) DescribeVaults(request *DescribeVaultsRequest) (_result *DescribeVaultsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeVaultsResponse{}
	_body, _err := client.DescribeVaultsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Deprecated: OpenAPI DetachNasFileSystem is deprecated
//
// Summary:
//
// Deletes an internal mount target of an Apsara File Storage NAS file system created by Cloud Backup.
//
// Description:
//
// - A successful response indicates that the internal mount point has been deleted.
//
// - After you create a backup plan for an Alibaba Cloud NAS file system, Cloud Backup automatically creates an internal mount point for the file system. You must call this operation to delete the mount point. In the NAS file system, the **Status*	- of this mount point is displayed as **This mount point is created by an internal Alibaba Cloud service and cannot be managed at this time. Service name: Cloud Backup**.
//
// @param request - DetachNasFileSystemRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DetachNasFileSystemResponse
func (client *Client) DetachNasFileSystemWithOptions(request *DetachNasFileSystemRequest, runtime *dara.RuntimeOptions) (_result *DetachNasFileSystemResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CreateTime) {
		query["CreateTime"] = request.CreateTime
	}

	if !dara.IsNil(request.CrossAccountRoleName) {
		query["CrossAccountRoleName"] = request.CrossAccountRoleName
	}

	if !dara.IsNil(request.CrossAccountType) {
		query["CrossAccountType"] = request.CrossAccountType
	}

	if !dara.IsNil(request.CrossAccountUserId) {
		query["CrossAccountUserId"] = request.CrossAccountUserId
	}

	if !dara.IsNil(request.FileSystemId) {
		query["FileSystemId"] = request.FileSystemId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DetachNasFileSystem"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DetachNasFileSystemResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Deprecated: OpenAPI DetachNasFileSystem is deprecated
//
// Summary:
//
// Deletes an internal mount target of an Apsara File Storage NAS file system created by Cloud Backup.
//
// Description:
//
// - A successful response indicates that the internal mount point has been deleted.
//
// - After you create a backup plan for an Alibaba Cloud NAS file system, Cloud Backup automatically creates an internal mount point for the file system. You must call this operation to delete the mount point. In the NAS file system, the **Status*	- of this mount point is displayed as **This mount point is created by an internal Alibaba Cloud service and cannot be managed at this time. Service name: Cloud Backup**.
//
// @param request - DetachNasFileSystemRequest
//
// @return DetachNasFileSystemResponse
// Deprecated
func (client *Client) DetachNasFileSystem(request *DetachNasFileSystemRequest) (_result *DetachNasFileSystemResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DetachNasFileSystemResponse{}
	_body, _err := client.DetachNasFileSystemWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables a backup plan.
//
// Description:
//
// If the call is successful, the backup plan is disabled. The value of the Disabled parameter is then returned as true in the response of the DescribeBackupPlans operation.
//
// @param request - DisableBackupPlanRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableBackupPlanResponse
func (client *Client) DisableBackupPlanWithOptions(request *DisableBackupPlanRequest, runtime *dara.RuntimeOptions) (_result *DisableBackupPlanResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Edition) {
		query["Edition"] = request.Edition
	}

	if !dara.IsNil(request.PlanId) {
		query["PlanId"] = request.PlanId
	}

	if !dara.IsNil(request.SourceType) {
		query["SourceType"] = request.SourceType
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableBackupPlan"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableBackupPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables a backup plan.
//
// Description:
//
// If the call is successful, the backup plan is disabled. The value of the Disabled parameter is then returned as true in the response of the DescribeBackupPlans operation.
//
// @param request - DisableBackupPlanRequest
//
// @return DisableBackupPlanResponse
func (client *Client) DisableBackupPlan(request *DisableBackupPlanRequest) (_result *DisableBackupPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableBackupPlanResponse{}
	_body, _err := client.DisableBackupPlanWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables an SAP HANA backup plan.
//
// Description:
//
// To enable the backup plan again, call the EnableHanaBackupPlan operation.
//
// @param request - DisableHanaBackupPlanRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableHanaBackupPlanResponse
func (client *Client) DisableHanaBackupPlanWithOptions(request *DisableHanaBackupPlanRequest, runtime *dara.RuntimeOptions) (_result *DisableHanaBackupPlanResponse, _err error) {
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

	if !dara.IsNil(request.PlanId) {
		query["PlanId"] = request.PlanId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableHanaBackupPlan"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableHanaBackupPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables an SAP HANA backup plan.
//
// Description:
//
// To enable the backup plan again, call the EnableHanaBackupPlan operation.
//
// @param request - DisableHanaBackupPlanRequest
//
// @return DisableHanaBackupPlanResponse
func (client *Client) DisableHanaBackupPlan(request *DisableHanaBackupPlanRequest) (_result *DisableHanaBackupPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableHanaBackupPlanResponse{}
	_body, _err := client.DisableHanaBackupPlanWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Resumes a backup plan.
//
// Description:
//
// If the call is successful, the backup plan is enabled. The plan then executes backups according to its policy. In the response of the DescribeBackupPlans operation, the value of the Disabled parameter is false.
//
// @param request - EnableBackupPlanRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableBackupPlanResponse
func (client *Client) EnableBackupPlanWithOptions(request *EnableBackupPlanRequest, runtime *dara.RuntimeOptions) (_result *EnableBackupPlanResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Edition) {
		query["Edition"] = request.Edition
	}

	if !dara.IsNil(request.PlanId) {
		query["PlanId"] = request.PlanId
	}

	if !dara.IsNil(request.SourceType) {
		query["SourceType"] = request.SourceType
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableBackupPlan"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableBackupPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Resumes a backup plan.
//
// Description:
//
// If the call is successful, the backup plan is enabled. The plan then executes backups according to its policy. In the response of the DescribeBackupPlans operation, the value of the Disabled parameter is false.
//
// @param request - EnableBackupPlanRequest
//
// @return EnableBackupPlanResponse
func (client *Client) EnableBackupPlan(request *EnableBackupPlanRequest) (_result *EnableBackupPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableBackupPlanResponse{}
	_body, _err := client.EnableBackupPlanWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Starts the specified SAP HANA backup plan.
//
// Description:
//
// To pause a backup plan, call DisableHanaBackupPlan.
//
// @param request - EnableHanaBackupPlanRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableHanaBackupPlanResponse
func (client *Client) EnableHanaBackupPlanWithOptions(request *EnableHanaBackupPlanRequest, runtime *dara.RuntimeOptions) (_result *EnableHanaBackupPlanResponse, _err error) {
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

	if !dara.IsNil(request.PlanId) {
		query["PlanId"] = request.PlanId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableHanaBackupPlan"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableHanaBackupPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Starts the specified SAP HANA backup plan.
//
// Description:
//
// To pause a backup plan, call DisableHanaBackupPlan.
//
// @param request - EnableHanaBackupPlanRequest
//
// @return EnableHanaBackupPlanResponse
func (client *Client) EnableHanaBackupPlan(request *EnableHanaBackupPlanRequest) (_result *EnableHanaBackupPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableHanaBackupPlanResponse{}
	_body, _err := client.EnableHanaBackupPlanWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Executes a backup plan.
//
// @param request - ExecuteBackupPlanRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExecuteBackupPlanResponse
func (client *Client) ExecuteBackupPlanWithOptions(request *ExecuteBackupPlanRequest, runtime *dara.RuntimeOptions) (_result *ExecuteBackupPlanResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Edition) {
		query["Edition"] = request.Edition
	}

	if !dara.IsNil(request.PlanId) {
		query["PlanId"] = request.PlanId
	}

	if !dara.IsNil(request.RuleId) {
		query["RuleId"] = request.RuleId
	}

	if !dara.IsNil(request.SourceType) {
		query["SourceType"] = request.SourceType
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ExecuteBackupPlan"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ExecuteBackupPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Executes a backup plan.
//
// @param request - ExecuteBackupPlanRequest
//
// @return ExecuteBackupPlanResponse
func (client *Client) ExecuteBackupPlan(request *ExecuteBackupPlanRequest) (_result *ExecuteBackupPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ExecuteBackupPlanResponse{}
	_body, _err := client.ExecuteBackupPlanWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Executes a policy for one or all associated data sources.
//
// @param request - ExecutePolicyV2Request
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExecutePolicyV2Response
func (client *Client) ExecutePolicyV2WithOptions(request *ExecutePolicyV2Request, runtime *dara.RuntimeOptions) (_result *ExecutePolicyV2Response, _err error) {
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

	if !dara.IsNil(request.RuleId) {
		query["RuleId"] = request.RuleId
	}

	if !dara.IsNil(request.SourceType) {
		query["SourceType"] = request.SourceType
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DataSourceId) {
		body["DataSourceId"] = request.DataSourceId
	}

	if !dara.IsNil(request.PolicyId) {
		body["PolicyId"] = request.PolicyId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ExecutePolicyV2"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ExecutePolicyV2Response{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Executes a policy for one or all associated data sources.
//
// @param request - ExecutePolicyV2Request
//
// @return ExecutePolicyV2Response
func (client *Client) ExecutePolicyV2(request *ExecutePolicyV2Request) (_result *ExecutePolicyV2Response, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ExecutePolicyV2Response{}
	_body, _err := client.ExecutePolicyV2WithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Generates a RAM policy.
//
// @param request - GenerateRamPolicyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GenerateRamPolicyResponse
func (client *Client) GenerateRamPolicyWithOptions(request *GenerateRamPolicyRequest, runtime *dara.RuntimeOptions) (_result *GenerateRamPolicyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ActionType) {
		query["ActionType"] = request.ActionType
	}

	if !dara.IsNil(request.RequireBasePolicy) {
		query["RequireBasePolicy"] = request.RequireBasePolicy
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GenerateRamPolicy"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GenerateRamPolicyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Generates a RAM policy.
//
// @param request - GenerateRamPolicyRequest
//
// @return GenerateRamPolicyResponse
func (client *Client) GenerateRamPolicy(request *GenerateRamPolicyRequest) (_result *GenerateRamPolicyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GenerateRamPolicyResponse{}
	_body, _err := client.GenerateRamPolicyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves statistics for Backup Essential Edition.
//
// @param request - GetBasicStatisticsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetBasicStatisticsResponse
func (client *Client) GetBasicStatisticsWithOptions(request *GetBasicStatisticsRequest, runtime *dara.RuntimeOptions) (_result *GetBasicStatisticsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.SourceType) {
		query["SourceType"] = request.SourceType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetBasicStatistics"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetBasicStatisticsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves statistics for Backup Essential Edition.
//
// @param request - GetBasicStatisticsRequest
//
// @return GetBasicStatisticsResponse
func (client *Client) GetBasicStatistics(request *GetBasicStatisticsRequest) (_result *GetBasicStatisticsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetBasicStatisticsResponse{}
	_body, _err := client.GetBasicStatisticsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the download link for a backup point error file that records backup failure information.
//
// @param request - GetSnapshotErrorFileDownloadLinkRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSnapshotErrorFileDownloadLinkResponse
func (client *Client) GetSnapshotErrorFileDownloadLinkWithOptions(request *GetSnapshotErrorFileDownloadLinkRequest, runtime *dara.RuntimeOptions) (_result *GetSnapshotErrorFileDownloadLinkResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientId) {
		query["ClientId"] = request.ClientId
	}

	if !dara.IsNil(request.ErrorFile) {
		query["ErrorFile"] = request.ErrorFile
	}

	if !dara.IsNil(request.Token) {
		query["Token"] = request.Token
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSnapshotErrorFileDownloadLink"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSnapshotErrorFileDownloadLinkResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the download link for a backup point error file that records backup failure information.
//
// @param request - GetSnapshotErrorFileDownloadLinkRequest
//
// @return GetSnapshotErrorFileDownloadLinkResponse
func (client *Client) GetSnapshotErrorFileDownloadLink(request *GetSnapshotErrorFileDownloadLinkRequest) (_result *GetSnapshotErrorFileDownloadLinkResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSnapshotErrorFileDownloadLinkResponse{}
	_body, _err := client.GetSnapshotErrorFileDownloadLinkWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the download links for files such as task reports.
//
// @param request - GetTempFileDownloadLinkRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTempFileDownloadLinkResponse
func (client *Client) GetTempFileDownloadLinkWithOptions(request *GetTempFileDownloadLinkRequest, runtime *dara.RuntimeOptions) (_result *GetTempFileDownloadLinkResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.TempFileKey) {
		query["TempFileKey"] = request.TempFileKey
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTempFileDownloadLink"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTempFileDownloadLinkResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the download links for files such as task reports.
//
// @param request - GetTempFileDownloadLinkRequest
//
// @return GetTempFileDownloadLinkResponse
func (client *Client) GetTempFileDownloadLink(request *GetTempFileDownloadLinkRequest) (_result *GetTempFileDownloadLinkResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetTempFileDownloadLinkResponse{}
	_body, _err := client.GetTempFileDownloadLinkWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the free trial information of a specified OSS bucket or NAS file system.
//
// @param request - GetTrialInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTrialInfoResponse
func (client *Client) GetTrialInfoWithOptions(request *GetTrialInfoRequest, runtime *dara.RuntimeOptions) (_result *GetTrialInfoResponse, _err error) {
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

	if !dara.IsNil(request.CreateTime) {
		query["CreateTime"] = request.CreateTime
	}

	if !dara.IsNil(request.FileSystemId) {
		query["FileSystemId"] = request.FileSystemId
	}

	if !dara.IsNil(request.SourceType) {
		query["SourceType"] = request.SourceType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTrialInfo"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTrialInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the free trial information of a specified OSS bucket or NAS file system.
//
// @param request - GetTrialInfoRequest
//
// @return GetTrialInfoResponse
func (client *Client) GetTrialInfo(request *GetTrialInfoRequest) (_result *GetTrialInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetTrialInfoResponse{}
	_body, _err := client.GetTrialInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Installs the backup client on one or more ECS instances.
//
// Description:
//
// - This operation creates a background asynchronous task that calls Cloud Assistant to install the backup client on ECS instances.
//
// - You can obtain the task result by calling [DescribeTask](https://help.aliyun.com/document_detail/431265.html).
//
// - The task timeout period is 15 minutes. Query the task result for the first time 60 seconds after the task is created, and then query the result every 30 seconds.
//
// @param tmpReq - InstallBackupClientsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return InstallBackupClientsResponse
func (client *Client) InstallBackupClientsWithOptions(tmpReq *InstallBackupClientsRequest, runtime *dara.RuntimeOptions) (_result *InstallBackupClientsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &InstallBackupClientsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.InstanceIds) {
		request.InstanceIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.InstanceIds, dara.String("InstanceIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CrossAccountRoleName) {
		query["CrossAccountRoleName"] = request.CrossAccountRoleName
	}

	if !dara.IsNil(request.CrossAccountType) {
		query["CrossAccountType"] = request.CrossAccountType
	}

	if !dara.IsNil(request.CrossAccountUserId) {
		query["CrossAccountUserId"] = request.CrossAccountUserId
	}

	if !dara.IsNil(request.InstanceIdsShrink) {
		query["InstanceIds"] = request.InstanceIdsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("InstallBackupClients"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &InstallBackupClientsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Installs the backup client on one or more ECS instances.
//
// Description:
//
// - This operation creates a background asynchronous task that calls Cloud Assistant to install the backup client on ECS instances.
//
// - You can obtain the task result by calling [DescribeTask](https://help.aliyun.com/document_detail/431265.html).
//
// - The task timeout period is 15 minutes. Query the task result for the first time 60 seconds after the task is created, and then query the result every 30 seconds.
//
// @param request - InstallBackupClientsRequest
//
// @return InstallBackupClientsResponse
func (client *Client) InstallBackupClients(request *InstallBackupClientsRequest) (_result *InstallBackupClientsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &InstallBackupClientsResponse{}
	_body, _err := client.InstallBackupClientsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of protected resources.
//
// @param request - ListProtectedResourcesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListProtectedResourcesResponse
func (client *Client) ListProtectedResourcesWithOptions(request *ListProtectedResourcesRequest, runtime *dara.RuntimeOptions) (_result *ListProtectedResourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CreatedByProduct) {
		query["CreatedByProduct"] = request.CreatedByProduct
	}

	if !dara.IsNil(request.HasSnapshot) {
		query["HasSnapshot"] = request.HasSnapshot
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.ResourceId) {
		query["ResourceId"] = request.ResourceId
	}

	if !dara.IsNil(request.Skip) {
		query["Skip"] = request.Skip
	}

	if !dara.IsNil(request.SourceType) {
		query["SourceType"] = request.SourceType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListProtectedResources"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListProtectedResourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of protected resources.
//
// @param request - ListProtectedResourcesRequest
//
// @return ListProtectedResourcesResponse
func (client *Client) ListProtectedResources(request *ListProtectedResourcesRequest) (_result *ListProtectedResourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListProtectedResourcesResponse{}
	_body, _err := client.ListProtectedResourcesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries backup points.
//
// @param request - ListSnapshotsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSnapshotsResponse
func (client *Client) ListSnapshotsWithOptions(request *ListSnapshotsRequest, runtime *dara.RuntimeOptions) (_result *ListSnapshotsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CompleteTimeEnd) {
		query["CompleteTimeEnd"] = request.CompleteTimeEnd
	}

	if !dara.IsNil(request.CompleteTimeStart) {
		query["CompleteTimeStart"] = request.CompleteTimeStart
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PlanId) {
		query["PlanId"] = request.PlanId
	}

	if !dara.IsNil(request.ProtectedResourceId) {
		query["ProtectedResourceId"] = request.ProtectedResourceId
	}

	if !dara.IsNil(request.Skip) {
		query["Skip"] = request.Skip
	}

	if !dara.IsNil(request.SourceType) {
		query["SourceType"] = request.SourceType
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListSnapshots"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSnapshotsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries backup points.
//
// @param request - ListSnapshotsRequest
//
// @return ListSnapshotsResponse
func (client *Client) ListSnapshots(request *ListSnapshotsRequest) (_result *ListSnapshotsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListSnapshotsResponse{}
	_body, _err := client.ListSnapshotsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Activates Cloud Backup.
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return OpenHbrServiceResponse
func (client *Client) OpenHbrServiceWithOptions(runtime *dara.RuntimeOptions) (_result *OpenHbrServiceResponse, _err error) {
	req := &openapiutil.OpenApiRequest{}
	params := &openapiutil.Params{
		Action:      dara.String("OpenHbrService"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &OpenHbrServiceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Activates Cloud Backup.
//
// @return OpenHbrServiceResponse
func (client *Client) OpenHbrService() (_result *OpenHbrServiceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &OpenHbrServiceResponse{}
	_body, _err := client.OpenHbrServiceWithOptions(runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a data source.
//
// Description:
//
//	Warning: Deleting a data source may result in data loss or make the data unqueryable. Make sure that all backup data and backup plans associated with the data source are completely cleaned up before you delete the data source.
//
// @param request - RemoveDataSourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveDataSourceResponse
func (client *Client) RemoveDataSourceWithOptions(request *RemoveDataSourceRequest, runtime *dara.RuntimeOptions) (_result *RemoveDataSourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DataSourceId) {
		query["DataSourceId"] = request.DataSourceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RemoveDataSource"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RemoveDataSourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a data source.
//
// Description:
//
//	Warning: Deleting a data source may result in data loss or make the data unqueryable. Make sure that all backup data and backup plans associated with the data source are completely cleaned up before you delete the data source.
//
// @param request - RemoveDataSourceRequest
//
// @return RemoveDataSourceResponse
func (client *Client) RemoveDataSource(request *RemoveDataSourceRequest) (_result *RemoveDataSourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RemoveDataSourceResponse{}
	_body, _err := client.RemoveDataSourceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves one or more historical backup snapshots that meet the specified conditions.
//
// @param tmpReq - SearchHistoricalSnapshotsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SearchHistoricalSnapshotsResponse
func (client *Client) SearchHistoricalSnapshotsWithOptions(tmpReq *SearchHistoricalSnapshotsRequest, runtime *dara.RuntimeOptions) (_result *SearchHistoricalSnapshotsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SearchHistoricalSnapshotsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Query) {
		request.QueryShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Query, dara.String("Query"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.Edition) {
		query["Edition"] = request.Edition
	}

	if !dara.IsNil(request.Limit) {
		query["Limit"] = request.Limit
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Order) {
		query["Order"] = request.Order
	}

	if !dara.IsNil(request.QueryShrink) {
		query["Query"] = request.QueryShrink
	}

	if !dara.IsNil(request.SortBy) {
		query["SortBy"] = request.SortBy
	}

	if !dara.IsNil(request.SourceType) {
		query["SourceType"] = request.SourceType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SearchHistoricalSnapshots"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SearchHistoricalSnapshotsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves one or more historical backup snapshots that meet the specified conditions.
//
// @param request - SearchHistoricalSnapshotsRequest
//
// @return SearchHistoricalSnapshotsResponse
func (client *Client) SearchHistoricalSnapshots(request *SearchHistoricalSnapshotsRequest) (_result *SearchHistoricalSnapshotsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SearchHistoricalSnapshotsResponse{}
	_body, _err := client.SearchHistoricalSnapshotsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Starts the database.
//
// Description:
//
// To stop the database, call StopHanaDatabaseAsync.
//
// @param request - StartHanaDatabaseAsyncRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StartHanaDatabaseAsyncResponse
func (client *Client) StartHanaDatabaseAsyncWithOptions(request *StartHanaDatabaseAsyncRequest, runtime *dara.RuntimeOptions) (_result *StartHanaDatabaseAsyncResponse, _err error) {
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

	if !dara.IsNil(request.DatabaseName) {
		query["DatabaseName"] = request.DatabaseName
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StartHanaDatabaseAsync"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &StartHanaDatabaseAsyncResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Starts the database.
//
// Description:
//
// To stop the database, call StopHanaDatabaseAsync.
//
// @param request - StartHanaDatabaseAsyncRequest
//
// @return StartHanaDatabaseAsyncResponse
func (client *Client) StartHanaDatabaseAsync(request *StartHanaDatabaseAsyncRequest) (_result *StartHanaDatabaseAsyncResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &StartHanaDatabaseAsyncResponse{}
	_body, _err := client.StartHanaDatabaseAsyncWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Stops an SAP HANA database.
//
// Description:
//
// To start the database, call StartHanaDatabaseAsync.
//
// @param request - StopHanaDatabaseAsyncRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StopHanaDatabaseAsyncResponse
func (client *Client) StopHanaDatabaseAsyncWithOptions(request *StopHanaDatabaseAsyncRequest, runtime *dara.RuntimeOptions) (_result *StopHanaDatabaseAsyncResponse, _err error) {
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

	if !dara.IsNil(request.DatabaseName) {
		query["DatabaseName"] = request.DatabaseName
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StopHanaDatabaseAsync"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &StopHanaDatabaseAsyncResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Stops an SAP HANA database.
//
// Description:
//
// To start the database, call StartHanaDatabaseAsync.
//
// @param request - StopHanaDatabaseAsyncRequest
//
// @return StopHanaDatabaseAsyncResponse
func (client *Client) StopHanaDatabaseAsync(request *StopHanaDatabaseAsyncRequest) (_result *StopHanaDatabaseAsyncResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &StopHanaDatabaseAsyncResponse{}
	_body, _err := client.StopHanaDatabaseAsyncWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Uninstalls the backup client from one or more ECS instances.
//
// Description:
//
// - This operation creates a background asynchronous task that calls Cloud Assistant to uninstall the backup client from the ECS instances.
//
// - You can call the DescribeTask operation to query the task result.
//
// - The task timeout period is 15 minutes. Wait 30 seconds after the task is created before you query the result for the first time, and then query the result every 30 seconds.
//
// @param tmpReq - UninstallBackupClientsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UninstallBackupClientsResponse
func (client *Client) UninstallBackupClientsWithOptions(tmpReq *UninstallBackupClientsRequest, runtime *dara.RuntimeOptions) (_result *UninstallBackupClientsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UninstallBackupClientsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ClientIds) {
		request.ClientIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ClientIds, dara.String("ClientIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.InstanceIds) {
		request.InstanceIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.InstanceIds, dara.String("InstanceIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientIdsShrink) {
		query["ClientIds"] = request.ClientIdsShrink
	}

	if !dara.IsNil(request.CrossAccountRoleName) {
		query["CrossAccountRoleName"] = request.CrossAccountRoleName
	}

	if !dara.IsNil(request.CrossAccountType) {
		query["CrossAccountType"] = request.CrossAccountType
	}

	if !dara.IsNil(request.CrossAccountUserId) {
		query["CrossAccountUserId"] = request.CrossAccountUserId
	}

	if !dara.IsNil(request.InstanceIdsShrink) {
		query["InstanceIds"] = request.InstanceIdsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UninstallBackupClients"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UninstallBackupClientsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Uninstalls the backup client from one or more ECS instances.
//
// Description:
//
// - This operation creates a background asynchronous task that calls Cloud Assistant to uninstall the backup client from the ECS instances.
//
// - You can call the DescribeTask operation to query the task result.
//
// - The task timeout period is 15 minutes. Wait 30 seconds after the task is created before you query the result for the first time, and then query the result every 30 seconds.
//
// @param request - UninstallBackupClientsRequest
//
// @return UninstallBackupClientsResponse
func (client *Client) UninstallBackupClients(request *UninstallBackupClientsRequest) (_result *UninstallBackupClientsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UninstallBackupClientsResponse{}
	_body, _err := client.UninstallBackupClientsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Uninstalls an HBR backup client.
//
// Description:
//
// Uninstalls a specified HBR backup client. To reinstall the client, call the CreateClients operation.
//
// @param request - UninstallClientRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UninstallClientResponse
func (client *Client) UninstallClientWithOptions(request *UninstallClientRequest, runtime *dara.RuntimeOptions) (_result *UninstallClientResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientId) {
		query["ClientId"] = request.ClientId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UninstallClient"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UninstallClientResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Uninstalls an HBR backup client.
//
// Description:
//
// Uninstalls a specified HBR backup client. To reinstall the client, call the CreateClients operation.
//
// @param request - UninstallClientRequest
//
// @return UninstallClientResponse
func (client *Client) UninstallClient(request *UninstallClientRequest) (_result *UninstallClientResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UninstallClientResponse{}
	_body, _err := client.UninstallClientWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a backup plan.
//
// @param tmpReq - UpdateBackupPlanRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateBackupPlanResponse
func (client *Client) UpdateBackupPlanWithOptions(tmpReq *UpdateBackupPlanRequest, runtime *dara.RuntimeOptions) (_result *UpdateBackupPlanResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateBackupPlanShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Detail) {
		request.DetailShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Detail, dara.String("Detail"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.OtsDetail) {
		request.OtsDetailShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.OtsDetail, dara.String("OtsDetail"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.ChangeListPath) {
		query["ChangeListPath"] = request.ChangeListPath
	}

	if !dara.IsNil(request.DetailShrink) {
		query["Detail"] = request.DetailShrink
	}

	if !dara.IsNil(request.Edition) {
		query["Edition"] = request.Edition
	}

	if !dara.IsNil(request.KeepLatestSnapshots) {
		query["KeepLatestSnapshots"] = request.KeepLatestSnapshots
	}

	if !dara.IsNil(request.Path) {
		query["Path"] = request.Path
	}

	if !dara.IsNil(request.PlanId) {
		query["PlanId"] = request.PlanId
	}

	if !dara.IsNil(request.PlanName) {
		query["PlanName"] = request.PlanName
	}

	if !dara.IsNil(request.Prefix) {
		query["Prefix"] = request.Prefix
	}

	if !dara.IsNil(request.Retention) {
		query["Retention"] = request.Retention
	}

	if !dara.IsNil(request.Schedule) {
		query["Schedule"] = request.Schedule
	}

	if !dara.IsNil(request.SourceType) {
		query["SourceType"] = request.SourceType
	}

	if !dara.IsNil(request.SpeedLimit) {
		query["SpeedLimit"] = request.SpeedLimit
	}

	if !dara.IsNil(request.UpdatePaths) {
		query["UpdatePaths"] = request.UpdatePaths
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Exclude) {
		body["Exclude"] = request.Exclude
	}

	if !dara.IsNil(request.Include) {
		body["Include"] = request.Include
	}

	if !dara.IsNil(request.Options) {
		body["Options"] = request.Options
	}

	if !dara.IsNil(request.OtsDetailShrink) {
		body["OtsDetail"] = request.OtsDetailShrink
	}

	if !dara.IsNil(request.Rule) {
		body["Rule"] = request.Rule
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateBackupPlan"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateBackupPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a backup plan.
//
// @param request - UpdateBackupPlanRequest
//
// @return UpdateBackupPlanResponse
func (client *Client) UpdateBackupPlan(request *UpdateBackupPlanRequest) (_result *UpdateBackupPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateBackupPlanResponse{}
	_body, _err := client.UpdateBackupPlanWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the configuration of a backup client.
//
// Description:
//
// Applies to both legacy and new clients.
//
// @param request - UpdateClientSettingsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateClientSettingsResponse
func (client *Client) UpdateClientSettingsWithOptions(request *UpdateClientSettingsRequest, runtime *dara.RuntimeOptions) (_result *UpdateClientSettingsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AlertOnPartialComplete) {
		query["AlertOnPartialComplete"] = request.AlertOnPartialComplete
	}

	if !dara.IsNil(request.ClientId) {
		query["ClientId"] = request.ClientId
	}

	if !dara.IsNil(request.DataNetworkType) {
		query["DataNetworkType"] = request.DataNetworkType
	}

	if !dara.IsNil(request.DataProxySetting) {
		query["DataProxySetting"] = request.DataProxySetting
	}

	if !dara.IsNil(request.MaxCpuCore) {
		query["MaxCpuCore"] = request.MaxCpuCore
	}

	if !dara.IsNil(request.MaxMemory) {
		query["MaxMemory"] = request.MaxMemory
	}

	if !dara.IsNil(request.MaxWorker) {
		query["MaxWorker"] = request.MaxWorker
	}

	if !dara.IsNil(request.ProxyHost) {
		query["ProxyHost"] = request.ProxyHost
	}

	if !dara.IsNil(request.ProxyPassword) {
		query["ProxyPassword"] = request.ProxyPassword
	}

	if !dara.IsNil(request.ProxyPort) {
		query["ProxyPort"] = request.ProxyPort
	}

	if !dara.IsNil(request.ProxyUser) {
		query["ProxyUser"] = request.ProxyUser
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.UseHttps) {
		query["UseHttps"] = request.UseHttps
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateClientSettings"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateClientSettingsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the configuration of a backup client.
//
// Description:
//
// Applies to both legacy and new clients.
//
// @param request - UpdateClientSettingsRequest
//
// @return UpdateClientSettingsResponse
func (client *Client) UpdateClientSettings(request *UpdateClientSettingsRequest) (_result *UpdateClientSettingsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateClientSettingsResponse{}
	_body, _err := client.UpdateClientSettingsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Update container cluster information, including the container cluster name, network type, etc.
//
// @param request - UpdateContainerClusterRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateContainerClusterResponse
func (client *Client) UpdateContainerClusterWithOptions(request *UpdateContainerClusterRequest, runtime *dara.RuntimeOptions) (_result *UpdateContainerClusterResponse, _err error) {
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

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.NetworkType) {
		query["NetworkType"] = request.NetworkType
	}

	if !dara.IsNil(request.RenewToken) {
		query["RenewToken"] = request.RenewToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateContainerCluster"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateContainerClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Update container cluster information, including the container cluster name, network type, etc.
//
// @param request - UpdateContainerClusterRequest
//
// @return UpdateContainerClusterResponse
func (client *Client) UpdateContainerCluster(request *UpdateContainerClusterRequest) (_result *UpdateContainerClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateContainerClusterResponse{}
	_body, _err := client.UpdateContainerClusterWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the data source configuration.
//
// @param request - UpdateDataSourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDataSourceResponse
func (client *Client) UpdateDataSourceWithOptions(request *UpdateDataSourceRequest, runtime *dara.RuntimeOptions) (_result *UpdateDataSourceResponse, _err error) {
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

	if !dara.IsNil(request.ConnectionInfo) {
		query["ConnectionInfo"] = request.ConnectionInfo
	}

	if !dara.IsNil(request.Credential) {
		query["Credential"] = request.Credential
	}

	if !dara.IsNil(request.DataSourceId) {
		query["DataSourceId"] = request.DataSourceId
	}

	if !dara.IsNil(request.DataSourceName) {
		query["DataSourceName"] = request.DataSourceName
	}

	if !dara.IsNil(request.Exclude) {
		query["Exclude"] = request.Exclude
	}

	if !dara.IsNil(request.Include) {
		query["Include"] = request.Include
	}

	if !dara.IsNil(request.IndexLevel) {
		query["IndexLevel"] = request.IndexLevel
	}

	if !dara.IsNil(request.Options) {
		query["Options"] = request.Options
	}

	if !dara.IsNil(request.Path) {
		query["Path"] = request.Path
	}

	if !dara.IsNil(request.Schedule) {
		query["Schedule"] = request.Schedule
	}

	if !dara.IsNil(request.SpeedLimit) {
		query["SpeedLimit"] = request.SpeedLimit
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDataSource"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDataSourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the data source configuration.
//
// @param request - UpdateDataSourceRequest
//
// @return UpdateDataSourceResponse
func (client *Client) UpdateDataSource(request *UpdateDataSourceRequest) (_result *UpdateDataSourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateDataSourceResponse{}
	_body, _err := client.UpdateDataSourceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates an SAP HANA backup plan.
//
// Description:
//
// - A backup plan associates a data source with a backup policy and other information required for backups. After a backup plan is executed, a backup job is generated to record the backup progress and results. If the backup job succeeds, a backup snapshot is generated. You can use the backup snapshot to create a restore job.
//
// - A backup plan supports only one data source.
//
// - A backup plan supports only a single backup cycle policy with a fixed interval.
//
// - A backup plan can back up data to only one backup vault.
//
// @param request - UpdateHanaBackupPlanRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateHanaBackupPlanResponse
func (client *Client) UpdateHanaBackupPlanWithOptions(request *UpdateHanaBackupPlanRequest, runtime *dara.RuntimeOptions) (_result *UpdateHanaBackupPlanResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BackupPrefix) {
		query["BackupPrefix"] = request.BackupPrefix
	}

	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.PlanId) {
		query["PlanId"] = request.PlanId
	}

	if !dara.IsNil(request.PlanName) {
		query["PlanName"] = request.PlanName
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.Schedule) {
		query["Schedule"] = request.Schedule
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateHanaBackupPlan"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateHanaBackupPlanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates an SAP HANA backup plan.
//
// Description:
//
// - A backup plan associates a data source with a backup policy and other information required for backups. After a backup plan is executed, a backup job is generated to record the backup progress and results. If the backup job succeeds, a backup snapshot is generated. You can use the backup snapshot to create a restore job.
//
// - A backup plan supports only one data source.
//
// - A backup plan supports only a single backup cycle policy with a fixed interval.
//
// - A backup plan can back up data to only one backup vault.
//
// @param request - UpdateHanaBackupPlanRequest
//
// @return UpdateHanaBackupPlanResponse
func (client *Client) UpdateHanaBackupPlan(request *UpdateHanaBackupPlanRequest) (_result *UpdateHanaBackupPlanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateHanaBackupPlanResponse{}
	_body, _err := client.UpdateHanaBackupPlanWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the backup parameters of an SAP HANA database.
//
// Description:
//
// To update the retention period for database backups, call UpdateHanaRetentionSetting.
//
// @param request - UpdateHanaBackupSettingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateHanaBackupSettingResponse
func (client *Client) UpdateHanaBackupSettingWithOptions(request *UpdateHanaBackupSettingRequest, runtime *dara.RuntimeOptions) (_result *UpdateHanaBackupSettingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CatalogBackupParameterFile) {
		query["CatalogBackupParameterFile"] = request.CatalogBackupParameterFile
	}

	if !dara.IsNil(request.CatalogBackupUsingBackint) {
		query["CatalogBackupUsingBackint"] = request.CatalogBackupUsingBackint
	}

	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.DataBackupParameterFile) {
		query["DataBackupParameterFile"] = request.DataBackupParameterFile
	}

	if !dara.IsNil(request.DatabaseName) {
		query["DatabaseName"] = request.DatabaseName
	}

	if !dara.IsNil(request.EnableAutoLogBackup) {
		query["EnableAutoLogBackup"] = request.EnableAutoLogBackup
	}

	if !dara.IsNil(request.LogBackupParameterFile) {
		query["LogBackupParameterFile"] = request.LogBackupParameterFile
	}

	if !dara.IsNil(request.LogBackupTimeout) {
		query["LogBackupTimeout"] = request.LogBackupTimeout
	}

	if !dara.IsNil(request.LogBackupUsingBackint) {
		query["LogBackupUsingBackint"] = request.LogBackupUsingBackint
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateHanaBackupSetting"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateHanaBackupSettingResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the backup parameters of an SAP HANA database.
//
// Description:
//
// To update the retention period for database backups, call UpdateHanaRetentionSetting.
//
// @param request - UpdateHanaBackupSettingRequest
//
// @return UpdateHanaBackupSettingResponse
func (client *Client) UpdateHanaBackupSetting(request *UpdateHanaBackupSettingRequest) (_result *UpdateHanaBackupSettingResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateHanaBackupSettingResponse{}
	_body, _err := client.UpdateHanaBackupSettingWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates an SAP HANA instance.
//
// @param request - UpdateHanaInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateHanaInstanceResponse
func (client *Client) UpdateHanaInstanceWithOptions(request *UpdateHanaInstanceRequest, runtime *dara.RuntimeOptions) (_result *UpdateHanaInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AlertSetting) {
		query["AlertSetting"] = request.AlertSetting
	}

	if !dara.IsNil(request.ClusterId) {
		query["ClusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.HanaName) {
		query["HanaName"] = request.HanaName
	}

	if !dara.IsNil(request.Host) {
		query["Host"] = request.Host
	}

	if !dara.IsNil(request.InstanceNumber) {
		query["InstanceNumber"] = request.InstanceNumber
	}

	if !dara.IsNil(request.Password) {
		query["Password"] = request.Password
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.UseSsl) {
		query["UseSsl"] = request.UseSsl
	}

	if !dara.IsNil(request.UserName) {
		query["UserName"] = request.UserName
	}

	if !dara.IsNil(request.ValidateCertificate) {
		query["ValidateCertificate"] = request.ValidateCertificate
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateHanaInstance"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateHanaInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates an SAP HANA instance.
//
// @param request - UpdateHanaInstanceRequest
//
// @return UpdateHanaInstanceResponse
func (client *Client) UpdateHanaInstance(request *UpdateHanaInstanceRequest) (_result *UpdateHanaInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateHanaInstanceResponse{}
	_body, _err := client.UpdateHanaInstanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the backup retention period of an SAP HANA database.
//
// Description:
//
// - To update the backup parameters of a database, call UpdateHanaBackupSetting.
//
// - After the backup retention period of SAP HANA expires, Cloud Backup automatically clears expired BACKINT backups, catalog records related to file backups, and data. The cleared data cannot be recovered. Carefully configure the backup retention period based on your business requirements.
//
// @param request - UpdateHanaRetentionSettingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateHanaRetentionSettingResponse
func (client *Client) UpdateHanaRetentionSettingWithOptions(request *UpdateHanaRetentionSettingRequest, runtime *dara.RuntimeOptions) (_result *UpdateHanaRetentionSettingResponse, _err error) {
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

	if !dara.IsNil(request.DatabaseName) {
		query["DatabaseName"] = request.DatabaseName
	}

	if !dara.IsNil(request.Disabled) {
		query["Disabled"] = request.Disabled
	}

	if !dara.IsNil(request.RetentionDays) {
		query["RetentionDays"] = request.RetentionDays
	}

	if !dara.IsNil(request.Schedule) {
		query["Schedule"] = request.Schedule
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateHanaRetentionSetting"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateHanaRetentionSettingResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the backup retention period of an SAP HANA database.
//
// Description:
//
// - To update the backup parameters of a database, call UpdateHanaBackupSetting.
//
// - After the backup retention period of SAP HANA expires, Cloud Backup automatically clears expired BACKINT backups, catalog records related to file backups, and data. The cleared data cannot be recovered. Carefully configure the backup retention period based on your business requirements.
//
// @param request - UpdateHanaRetentionSettingRequest
//
// @return UpdateHanaRetentionSettingResponse
func (client *Client) UpdateHanaRetentionSetting(request *UpdateHanaRetentionSettingRequest) (_result *UpdateHanaRetentionSettingResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateHanaRetentionSettingResponse{}
	_body, _err := client.UpdateHanaRetentionSettingWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the association between a policy and a data source.
//
// @param tmpReq - UpdatePolicyBindingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdatePolicyBindingResponse
func (client *Client) UpdatePolicyBindingWithOptions(tmpReq *UpdatePolicyBindingRequest, runtime *dara.RuntimeOptions) (_result *UpdatePolicyBindingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdatePolicyBindingShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.AdvancedOptions) {
		request.AdvancedOptionsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.AdvancedOptions, dara.String("AdvancedOptions"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AdvancedOptionsShrink) {
		query["AdvancedOptions"] = request.AdvancedOptionsShrink
	}

	if !dara.IsNil(request.Disabled) {
		query["Disabled"] = request.Disabled
	}

	if !dara.IsNil(request.Exclude) {
		query["Exclude"] = request.Exclude
	}

	if !dara.IsNil(request.Include) {
		query["Include"] = request.Include
	}

	if !dara.IsNil(request.PolicyBindingDescription) {
		query["PolicyBindingDescription"] = request.PolicyBindingDescription
	}

	if !dara.IsNil(request.Source) {
		query["Source"] = request.Source
	}

	if !dara.IsNil(request.SourceType) {
		query["SourceType"] = request.SourceType
	}

	if !dara.IsNil(request.SpeedLimit) {
		query["SpeedLimit"] = request.SpeedLimit
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DataSourceId) {
		body["DataSourceId"] = request.DataSourceId
	}

	if !dara.IsNil(request.PolicyId) {
		body["PolicyId"] = request.PolicyId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdatePolicyBinding"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdatePolicyBindingResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the association between a policy and a data source.
//
// @param request - UpdatePolicyBindingRequest
//
// @return UpdatePolicyBindingResponse
func (client *Client) UpdatePolicyBinding(request *UpdatePolicyBindingRequest) (_result *UpdatePolicyBindingResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdatePolicyBindingResponse{}
	_body, _err := client.UpdatePolicyBindingWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies a policy.
//
// Description:
//
// Modifications to a policy take effect on all associated data sources. Proceed with caution.
//
// @param tmpReq - UpdatePolicyV2Request
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdatePolicyV2Response
func (client *Client) UpdatePolicyV2WithOptions(tmpReq *UpdatePolicyV2Request, runtime *dara.RuntimeOptions) (_result *UpdatePolicyV2Response, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdatePolicyV2ShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Rules) {
		request.RulesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Rules, dara.String("Rules"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.PolicyDescription) {
		body["PolicyDescription"] = request.PolicyDescription
	}

	if !dara.IsNil(request.PolicyId) {
		body["PolicyId"] = request.PolicyId
	}

	if !dara.IsNil(request.PolicyName) {
		body["PolicyName"] = request.PolicyName
	}

	if !dara.IsNil(request.RulesShrink) {
		body["Rules"] = request.RulesShrink
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdatePolicyV2"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdatePolicyV2Response{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies a policy.
//
// Description:
//
// Modifications to a policy take effect on all associated data sources. Proceed with caution.
//
// @param request - UpdatePolicyV2Request
//
// @return UpdatePolicyV2Response
func (client *Client) UpdatePolicyV2(request *UpdatePolicyV2Request) (_result *UpdatePolicyV2Response, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdatePolicyV2Response{}
	_body, _err := client.UpdatePolicyV2WithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the expiration time of a backup point.
//
// @param request - UpdateSnapshotExpireTimeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateSnapshotExpireTimeResponse
func (client *Client) UpdateSnapshotExpireTimeWithOptions(request *UpdateSnapshotExpireTimeRequest, runtime *dara.RuntimeOptions) (_result *UpdateSnapshotExpireTimeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ExpireTime) {
		query["ExpireTime"] = request.ExpireTime
	}

	if !dara.IsNil(request.SnapshotId) {
		query["SnapshotId"] = request.SnapshotId
	}

	if !dara.IsNil(request.SourceType) {
		query["SourceType"] = request.SourceType
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateSnapshotExpireTime"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateSnapshotExpireTimeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the expiration time of a backup point.
//
// @param request - UpdateSnapshotExpireTimeRequest
//
// @return UpdateSnapshotExpireTimeResponse
func (client *Client) UpdateSnapshotExpireTime(request *UpdateSnapshotExpireTimeRequest) (_result *UpdateSnapshotExpireTimeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateSnapshotExpireTimeResponse{}
	_body, _err := client.UpdateSnapshotExpireTimeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the configurations of a backup vault.
//
// @param request - UpdateVaultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateVaultResponse
func (client *Client) UpdateVaultWithOptions(request *UpdateVaultRequest, runtime *dara.RuntimeOptions) (_result *UpdateVaultResponse, _err error) {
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

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	if !dara.IsNil(request.VaultName) {
		query["VaultName"] = request.VaultName
	}

	if !dara.IsNil(request.WormEnabled) {
		query["WormEnabled"] = request.WormEnabled
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateVault"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateVaultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the configurations of a backup vault.
//
// @param request - UpdateVaultRequest
//
// @return UpdateVaultResponse
func (client *Client) UpdateVault(request *UpdateVaultRequest) (_result *UpdateVaultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateVaultResponse{}
	_body, _err := client.UpdateVaultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Upgrades the backup client for one or more ECS instances.
//
// Description:
//
// - This operation creates a background asynchronous task that calls Cloud Assistant to upgrade the backup client on the ECS instances.
//
// - You can call the DescribeTask operation to obtain the task result.
//
// - The task timeout period is 15 minutes.
//
// @param tmpReq - UpgradeBackupClientsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpgradeBackupClientsResponse
func (client *Client) UpgradeBackupClientsWithOptions(tmpReq *UpgradeBackupClientsRequest, runtime *dara.RuntimeOptions) (_result *UpgradeBackupClientsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpgradeBackupClientsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ClientIds) {
		request.ClientIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ClientIds, dara.String("ClientIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.InstanceIds) {
		request.InstanceIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.InstanceIds, dara.String("InstanceIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientIdsShrink) {
		query["ClientIds"] = request.ClientIdsShrink
	}

	if !dara.IsNil(request.CrossAccountRoleName) {
		query["CrossAccountRoleName"] = request.CrossAccountRoleName
	}

	if !dara.IsNil(request.CrossAccountType) {
		query["CrossAccountType"] = request.CrossAccountType
	}

	if !dara.IsNil(request.CrossAccountUserId) {
		query["CrossAccountUserId"] = request.CrossAccountUserId
	}

	if !dara.IsNil(request.InstanceIdsShrink) {
		query["InstanceIds"] = request.InstanceIdsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpgradeBackupClients"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpgradeBackupClientsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Upgrades the backup client for one or more ECS instances.
//
// Description:
//
// - This operation creates a background asynchronous task that calls Cloud Assistant to upgrade the backup client on the ECS instances.
//
// - You can call the DescribeTask operation to obtain the task result.
//
// - The task timeout period is 15 minutes.
//
// @param request - UpgradeBackupClientsRequest
//
// @return UpgradeBackupClientsResponse
func (client *Client) UpgradeBackupClients(request *UpgradeBackupClientsRequest) (_result *UpgradeBackupClientsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpgradeBackupClientsResponse{}
	_body, _err := client.UpgradeBackupClientsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Upgrades an HBR backup client.
//
// Description:
//
// This operation upgrades the backup client to the latest version. Once the upgrade succeeds, you cannot roll back the version of the backup client.
//
// @param request - UpgradeClientRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpgradeClientResponse
func (client *Client) UpgradeClientWithOptions(request *UpgradeClientRequest, runtime *dara.RuntimeOptions) (_result *UpgradeClientResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientId) {
		query["ClientId"] = request.ClientId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.VaultId) {
		query["VaultId"] = request.VaultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpgradeClient"),
		Version:     dara.String("2017-09-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpgradeClientResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Upgrades an HBR backup client.
//
// Description:
//
// This operation upgrades the backup client to the latest version. Once the upgrade succeeds, you cannot roll back the version of the backup client.
//
// @param request - UpgradeClientRequest
//
// @return UpgradeClientResponse
func (client *Client) UpgradeClient(request *UpgradeClientRequest) (_result *UpgradeClientResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpgradeClientResponse{}
	_body, _err := client.UpgradeClientWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}
