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
	client.ProductId = dara.String("smc")
	gatewayClient, _err := gatewayclient.NewClient()
	if _err != nil {
		return _err
	}

	client.Spi = gatewayClient
	client.EndpointRule = dara.String("central")
	_err = client.CheckConfig(config)
	if _err != nil {
		return _err
	}
	client.Endpoint, _err = client.GetEndpoint(dara.String("smc"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// Associates a migration source with a workgroup.
//
// Description:
//
// A migration source can be associated with only one workgroup.
//
// @param request - AssociateSourceServersRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AssociateSourceServersResponse
func (client *Client) AssociateSourceServersWithOptions(request *AssociateSourceServersRequest, runtime *dara.RuntimeOptions) (_result *AssociateSourceServersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.SourceId) {
		query["SourceId"] = request.SourceId
	}

	if !dara.IsNil(request.WorkgroupId) {
		query["WorkgroupId"] = request.WorkgroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AssociateSourceServers"),
		Version:     dara.String("2019-06-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AssociateSourceServersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Associates a migration source with a workgroup.
//
// Description:
//
// A migration source can be associated with only one workgroup.
//
// @param request - AssociateSourceServersRequest
//
// @return AssociateSourceServersResponse
func (client *Client) AssociateSourceServers(request *AssociateSourceServersRequest) (_result *AssociateSourceServersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AssociateSourceServersResponse{}
	_body, _err := client.AssociateSourceServersWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an activation code.
//
// Description:
//
// If you need an activation code to import a migration source, call this operation to create one.
//
// @param request - CreateAccessTokenRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAccessTokenResponse
func (client *Client) CreateAccessTokenWithOptions(request *CreateAccessTokenRequest, runtime *dara.RuntimeOptions) (_result *CreateAccessTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Count) {
		query["Count"] = request.Count
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.TimeToLiveInDays) {
		query["TimeToLiveInDays"] = request.TimeToLiveInDays
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAccessToken"),
		Version:     dara.String("2019-06-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAccessTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an activation code.
//
// Description:
//
// If you need an activation code to import a migration source, call this operation to create one.
//
// @param request - CreateAccessTokenRequest
//
// @return CreateAccessTokenResponse
func (client *Client) CreateAccessToken(request *CreateAccessTokenRequest) (_result *CreateAccessTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateAccessTokenResponse{}
	_body, _err := client.CreateAccessTokenWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Server Migration Center (SMC) lets you migrate an Alibaba Cloud Elastic Compute Service (ECS) instance to a different zone within the same region and change its instance type, including the vCPU and memory, within the same instance family. This feature helps you meet business requirements for instance migration and specification changes. Call this operation to create a cross-zone migration job.
//
// Description:
//
// For more information about the limits and effects of cross-zone migration, see [Cross-zone migration](https://help.aliyun.com/document_detail/476797.html).
//
// @param request - CreateCrossZoneMigrationJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCrossZoneMigrationJobResponse
func (client *Client) CreateCrossZoneMigrationJobWithOptions(request *CreateCrossZoneMigrationJobRequest, runtime *dara.RuntimeOptions) (_result *CreateCrossZoneMigrationJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AutoPay) {
		query["AutoPay"] = request.AutoPay
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.Disk) {
		query["Disk"] = request.Disk
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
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

	if !dara.IsNil(request.TargetInstanceType) {
		query["TargetInstanceType"] = request.TargetInstanceType
	}

	if !dara.IsNil(request.TargetVSwitchId) {
		query["TargetVSwitchId"] = request.TargetVSwitchId
	}

	if !dara.IsNil(request.TargetZoneId) {
		query["TargetZoneId"] = request.TargetZoneId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCrossZoneMigrationJob"),
		Version:     dara.String("2019-06-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCrossZoneMigrationJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Server Migration Center (SMC) lets you migrate an Alibaba Cloud Elastic Compute Service (ECS) instance to a different zone within the same region and change its instance type, including the vCPU and memory, within the same instance family. This feature helps you meet business requirements for instance migration and specification changes. Call this operation to create a cross-zone migration job.
//
// Description:
//
// For more information about the limits and effects of cross-zone migration, see [Cross-zone migration](https://help.aliyun.com/document_detail/476797.html).
//
// @param request - CreateCrossZoneMigrationJobRequest
//
// @return CreateCrossZoneMigrationJobResponse
func (client *Client) CreateCrossZoneMigrationJob(request *CreateCrossZoneMigrationJobRequest) (_result *CreateCrossZoneMigrationJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateCrossZoneMigrationJobResponse{}
	_body, _err := client.CreateCrossZoneMigrationJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a migration task for a migration source.
//
// Description:
//
// ## Operation description
//
// - You can only create a migration task for a migration source that is in the Available state.
//
// - Each migration source can be associated with only one migration task that is not in the Finished state. Unfinished states include Ready, Running, Stopped, Waiting, InError, and Expired.
//
// - Each Alibaba Cloud account can create up to 1,000 migration tasks.
//
// - If the migration target type is Image, you must specify the ImageName, SystemDiskSize, and DataDisk parameters.
//
// - If you migrate data over a VPC internal network, the VSwitchId parameter is required and the VpcId parameter is optional.
//
// - The migration target of a migration source can be a Docker container image, which enables low-cost migration of containerized applications.
//
// @param request - CreateReplicationJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateReplicationJobResponse
func (client *Client) CreateReplicationJobWithOptions(request *CreateReplicationJobRequest, runtime *dara.RuntimeOptions) (_result *CreateReplicationJobResponse, _err error) {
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

	if !dara.IsNil(request.ContainerNamespace) {
		query["ContainerNamespace"] = request.ContainerNamespace
	}

	if !dara.IsNil(request.ContainerRepository) {
		query["ContainerRepository"] = request.ContainerRepository
	}

	if !dara.IsNil(request.ContainerTag) {
		query["ContainerTag"] = request.ContainerTag
	}

	if !dara.IsNil(request.DataDisk) {
		query["DataDisk"] = request.DataDisk
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.Disks) {
		query["Disks"] = request.Disks
	}

	if !dara.IsNil(request.Frequency) {
		query["Frequency"] = request.Frequency
	}

	if !dara.IsNil(request.ImageName) {
		query["ImageName"] = request.ImageName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.InstanceRamRole) {
		query["InstanceRamRole"] = request.InstanceRamRole
	}

	if !dara.IsNil(request.InstanceType) {
		query["InstanceType"] = request.InstanceType
	}

	if !dara.IsNil(request.JobType) {
		query["JobType"] = request.JobType
	}

	if !dara.IsNil(request.LaunchParameters) {
		query["LaunchParameters"] = request.LaunchParameters
	}

	if !dara.IsNil(request.LaunchTemplateId) {
		query["LaunchTemplateId"] = request.LaunchTemplateId
	}

	if !dara.IsNil(request.LaunchTemplateVersion) {
		query["LaunchTemplateVersion"] = request.LaunchTemplateVersion
	}

	if !dara.IsNil(request.LicenseType) {
		query["LicenseType"] = request.LicenseType
	}

	if !dara.IsNil(request.MaxNumberOfImageToKeep) {
		query["MaxNumberOfImageToKeep"] = request.MaxNumberOfImageToKeep
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.NetMode) {
		query["NetMode"] = request.NetMode
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ReplicationParameters) {
		query["ReplicationParameters"] = request.ReplicationParameters
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.RunOnce) {
		query["RunOnce"] = request.RunOnce
	}

	if !dara.IsNil(request.ScheduledStartTime) {
		query["ScheduledStartTime"] = request.ScheduledStartTime
	}

	if !dara.IsNil(request.SourceId) {
		query["SourceId"] = request.SourceId
	}

	if !dara.IsNil(request.SystemDiskPart) {
		query["SystemDiskPart"] = request.SystemDiskPart
	}

	if !dara.IsNil(request.SystemDiskSize) {
		query["SystemDiskSize"] = request.SystemDiskSize
	}

	if !dara.IsNil(request.Tag) {
		query["Tag"] = request.Tag
	}

	if !dara.IsNil(request.TargetType) {
		query["TargetType"] = request.TargetType
	}

	if !dara.IsNil(request.VSwitchId) {
		query["VSwitchId"] = request.VSwitchId
	}

	if !dara.IsNil(request.ValidTime) {
		query["ValidTime"] = request.ValidTime
	}

	if !dara.IsNil(request.VpcId) {
		query["VpcId"] = request.VpcId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateReplicationJob"),
		Version:     dara.String("2019-06-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateReplicationJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a migration task for a migration source.
//
// Description:
//
// ## Operation description
//
// - You can only create a migration task for a migration source that is in the Available state.
//
// - Each migration source can be associated with only one migration task that is not in the Finished state. Unfinished states include Ready, Running, Stopped, Waiting, InError, and Expired.
//
// - Each Alibaba Cloud account can create up to 1,000 migration tasks.
//
// - If the migration target type is Image, you must specify the ImageName, SystemDiskSize, and DataDisk parameters.
//
// - If you migrate data over a VPC internal network, the VSwitchId parameter is required and the VpcId parameter is optional.
//
// - The migration target of a migration source can be a Docker container image, which enables low-cost migration of containerized applications.
//
// @param request - CreateReplicationJobRequest
//
// @return CreateReplicationJobResponse
func (client *Client) CreateReplicationJob(request *CreateReplicationJobRequest) (_result *CreateReplicationJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateReplicationJobResponse{}
	_body, _err := client.CreateReplicationJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a workgroup to manage the lifecycle of multiple migration tasks simultaneously, which is suitable for scenarios that require batch server migration.
//
// Description:
//
// - Each Alibaba Cloud account can create up to 50 workgroups.
//
// - A workgroup can be associated with up to 50 migration sources.
//
// - A migration source can be associated with only one workgroup.
//
// @param request - CreateWorkgroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateWorkgroupResponse
func (client *Client) CreateWorkgroupWithOptions(request *CreateWorkgroupRequest, runtime *dara.RuntimeOptions) (_result *CreateWorkgroupResponse, _err error) {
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

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.Tag) {
		query["Tag"] = request.Tag
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateWorkgroup"),
		Version:     dara.String("2019-06-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateWorkgroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a workgroup to manage the lifecycle of multiple migration tasks simultaneously, which is suitable for scenarios that require batch server migration.
//
// Description:
//
// - Each Alibaba Cloud account can create up to 50 workgroups.
//
// - A workgroup can be associated with up to 50 migration sources.
//
// - A migration source can be associated with only one workgroup.
//
// @param request - CreateWorkgroupRequest
//
// @return CreateWorkgroupResponse
func (client *Client) CreateWorkgroup(request *CreateWorkgroupRequest) (_result *CreateWorkgroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateWorkgroupResponse{}
	_body, _err := client.CreateWorkgroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Stops the periodic execution of a specified incremental migration job and completes the migration.
//
// Description:
//
// ## Description
//
// - The incremental migration job must be in the Waiting state.
//
// - When you call this operation, the incremental migration job stops running periodically. The SyncData parameter determines the next action. If SyncData is `false`, no more data is migrated. If `SyncData` is `true`, a final full data migration is performed. The job is then completed after the intermediate resources are automatically released.
//
// @param request - CutOverReplicationJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CutOverReplicationJobResponse
func (client *Client) CutOverReplicationJobWithOptions(request *CutOverReplicationJobRequest, runtime *dara.RuntimeOptions) (_result *CutOverReplicationJobResponse, _err error) {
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

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.SyncData) {
		query["SyncData"] = request.SyncData
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CutOverReplicationJob"),
		Version:     dara.String("2019-06-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CutOverReplicationJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Stops the periodic execution of a specified incremental migration job and completes the migration.
//
// Description:
//
// ## Description
//
// - The incremental migration job must be in the Waiting state.
//
// - When you call this operation, the incremental migration job stops running periodically. The SyncData parameter determines the next action. If SyncData is `false`, no more data is migrated. If `SyncData` is `true`, a final full data migration is performed. The job is then completed after the intermediate resources are automatically released.
//
// @param request - CutOverReplicationJobRequest
//
// @return CutOverReplicationJobResponse
func (client *Client) CutOverReplicationJob(request *CutOverReplicationJobRequest) (_result *CutOverReplicationJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CutOverReplicationJobResponse{}
	_body, _err := client.CutOverReplicationJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an activation code.
//
// Description:
//
// You can delete an activation code when it is no longer needed for importing migration sources or has expired.
//
// @param request - DeleteAccessTokenRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteAccessTokenResponse
func (client *Client) DeleteAccessTokenWithOptions(request *DeleteAccessTokenRequest, runtime *dara.RuntimeOptions) (_result *DeleteAccessTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccessTokenId) {
		query["AccessTokenId"] = request.AccessTokenId
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteAccessToken"),
		Version:     dara.String("2019-06-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteAccessTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an activation code.
//
// Description:
//
// You can delete an activation code when it is no longer needed for importing migration sources or has expired.
//
// @param request - DeleteAccessTokenRequest
//
// @return DeleteAccessTokenResponse
func (client *Client) DeleteAccessToken(request *DeleteAccessTokenRequest) (_result *DeleteAccessTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteAccessTokenResponse{}
	_body, _err := client.DeleteAccessTokenWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a migration task.
//
// Description:
//
// ## Operation description
//
// - Deleted migration nodes cannot be recovered.
//
// - After a migration node is deleted, automatic release of created related resources, such as intermediate instances, is triggered.
//
// @param request - DeleteReplicationJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteReplicationJobResponse
func (client *Client) DeleteReplicationJobWithOptions(request *DeleteReplicationJobRequest, runtime *dara.RuntimeOptions) (_result *DeleteReplicationJobResponse, _err error) {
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

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteReplicationJob"),
		Version:     dara.String("2019-06-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteReplicationJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a migration task.
//
// Description:
//
// ## Operation description
//
// - Deleted migration nodes cannot be recovered.
//
// - After a migration node is deleted, automatic release of created related resources, such as intermediate instances, is triggered.
//
// @param request - DeleteReplicationJobRequest
//
// @return DeleteReplicationJobResponse
func (client *Client) DeleteReplicationJob(request *DeleteReplicationJobRequest) (_result *DeleteReplicationJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteReplicationJobResponse{}
	_body, _err := client.DeleteReplicationJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a migration source.
//
// Description:
//
// ## Operation description
//
// - You cannot delete a migration source if it is associated with a migration task in the Running state.
//
// - If a migration source is associated with a migration task in a state other than Running, you must set `Force=true` to delete the migration source.
//
// @param request - DeleteSourceServerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteSourceServerResponse
func (client *Client) DeleteSourceServerWithOptions(request *DeleteSourceServerRequest, runtime *dara.RuntimeOptions) (_result *DeleteSourceServerResponse, _err error) {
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

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.SourceId) {
		query["SourceId"] = request.SourceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteSourceServer"),
		Version:     dara.String("2019-06-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteSourceServerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a migration source.
//
// Description:
//
// ## Operation description
//
// - You cannot delete a migration source if it is associated with a migration task in the Running state.
//
// - If a migration source is associated with a migration task in a state other than Running, you must set `Force=true` to delete the migration source.
//
// @param request - DeleteSourceServerRequest
//
// @return DeleteSourceServerResponse
func (client *Client) DeleteSourceServer(request *DeleteSourceServerRequest) (_result *DeleteSourceServerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteSourceServerResponse{}
	_body, _err := client.DeleteSourceServerWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a workgroup if it is no longer needed.
//
// Description:
//
// Before deleting a workgroup, you must delete or dissociate the migration sources in the workgroup. Otherwise, the workgroup cannot be deleted. For more information, see [Delete a migration source](https://help.aliyun.com/document_detail/2402124.html).
//
// @param request - DeleteWorkgroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteWorkgroupResponse
func (client *Client) DeleteWorkgroupWithOptions(request *DeleteWorkgroupRequest, runtime *dara.RuntimeOptions) (_result *DeleteWorkgroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.WorkgroupId) {
		query["WorkgroupId"] = request.WorkgroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteWorkgroup"),
		Version:     dara.String("2019-06-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteWorkgroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a workgroup if it is no longer needed.
//
// Description:
//
// Before deleting a workgroup, you must delete or dissociate the migration sources in the workgroup. Otherwise, the workgroup cannot be deleted. For more information, see [Delete a migration source](https://help.aliyun.com/document_detail/2402124.html).
//
// @param request - DeleteWorkgroupRequest
//
// @return DeleteWorkgroupResponse
func (client *Client) DeleteWorkgroup(request *DeleteWorkgroupRequest) (_result *DeleteWorkgroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteWorkgroupResponse{}
	_body, _err := client.DeleteWorkgroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of one or more migration tasks.
//
// Description:
//
// ## Operation description
//
// - Request parameters act as filters and are connected by logical AND operators. If a parameter is left empty, the filter does not take effect.
//
// - The migration destination of a migration source can be a Docker container image, which enables low-cost migration of containerized applications. For more information about Docker container images, see [Container Registry](https://help.aliyun.com/document_detail/60744.html).
//
// @param request - DescribeReplicationJobsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeReplicationJobsResponse
func (client *Client) DescribeReplicationJobsWithOptions(request *DescribeReplicationJobsRequest, runtime *dara.RuntimeOptions) (_result *DescribeReplicationJobsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BusinessStatus) {
		query["BusinessStatus"] = request.BusinessStatus
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.JobId) {
		query["JobId"] = request.JobId
	}

	if !dara.IsNil(request.JobType) {
		query["JobType"] = request.JobType
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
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

	if !dara.IsNil(request.SourceId) {
		query["SourceId"] = request.SourceId
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	if !dara.IsNil(request.Tag) {
		query["Tag"] = request.Tag
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeReplicationJobs"),
		Version:     dara.String("2019-06-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeReplicationJobsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of one or more migration tasks.
//
// Description:
//
// ## Operation description
//
// - Request parameters act as filters and are connected by logical AND operators. If a parameter is left empty, the filter does not take effect.
//
// - The migration destination of a migration source can be a Docker container image, which enables low-cost migration of containerized applications. For more information about Docker container images, see [Container Registry](https://help.aliyun.com/document_detail/60744.html).
//
// @param request - DescribeReplicationJobsRequest
//
// @return DescribeReplicationJobsResponse
func (client *Client) DescribeReplicationJobs(request *DescribeReplicationJobsRequest) (_result *DescribeReplicationJobsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeReplicationJobsResponse{}
	_body, _err := client.DescribeReplicationJobsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of one or more migration sources.
//
// Description:
//
// ## Operation description
//
// Request parameters act as filters and are connected by the logical AND operator. If a parameter is left empty, the filter does not take effect.
//
// @param request - DescribeSourceServersRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSourceServersResponse
func (client *Client) DescribeSourceServersWithOptions(request *DescribeSourceServersRequest, runtime *dara.RuntimeOptions) (_result *DescribeSourceServersResponse, _err error) {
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

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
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

	if !dara.IsNil(request.RelatedJobType) {
		query["RelatedJobType"] = request.RelatedJobType
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.SourceId) {
		query["SourceId"] = request.SourceId
	}

	if !dara.IsNil(request.State) {
		query["State"] = request.State
	}

	if !dara.IsNil(request.Tag) {
		query["Tag"] = request.Tag
	}

	if !dara.IsNil(request.WorkgroupId) {
		query["WorkgroupId"] = request.WorkgroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSourceServers"),
		Version:     dara.String("2019-06-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSourceServersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of one or more migration sources.
//
// Description:
//
// ## Operation description
//
// Request parameters act as filters and are connected by the logical AND operator. If a parameter is left empty, the filter does not take effect.
//
// @param request - DescribeSourceServersRequest
//
// @return DescribeSourceServersResponse
func (client *Client) DescribeSourceServers(request *DescribeSourceServersRequest) (_result *DescribeSourceServersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSourceServersResponse{}
	_body, _err := client.DescribeSourceServersWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of workgroups, including the workgroup names, descriptions, and alert information.
//
// @param request - DescribeWorkgroupsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeWorkgroupsResponse
func (client *Client) DescribeWorkgroupsWithOptions(request *DescribeWorkgroupsRequest, runtime *dara.RuntimeOptions) (_result *DescribeWorkgroupsResponse, _err error) {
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

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	if !dara.IsNil(request.Tag) {
		query["Tag"] = request.Tag
	}

	if !dara.IsNil(request.WorkgroupId) {
		query["WorkgroupId"] = request.WorkgroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeWorkgroups"),
		Version:     dara.String("2019-06-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeWorkgroupsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of workgroups, including the workgroup names, descriptions, and alert information.
//
// @param request - DescribeWorkgroupsRequest
//
// @return DescribeWorkgroupsResponse
func (client *Client) DescribeWorkgroups(request *DescribeWorkgroupsRequest) (_result *DescribeWorkgroupsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeWorkgroupsResponse{}
	_body, _err := client.DescribeWorkgroupsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// You can call the DisableAccessToken operation to disable an activation code.
//
// Description:
//
// If you suspect that an activation code is compromised, call this operation to disable it. A disabled activation code cannot be used to register new migration sources. Existing migration sources are not affected.
//
// @param request - DisableAccessTokenRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableAccessTokenResponse
func (client *Client) DisableAccessTokenWithOptions(request *DisableAccessTokenRequest, runtime *dara.RuntimeOptions) (_result *DisableAccessTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccessTokenId) {
		query["AccessTokenId"] = request.AccessTokenId
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableAccessToken"),
		Version:     dara.String("2019-06-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableAccessTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// You can call the DisableAccessToken operation to disable an activation code.
//
// Description:
//
// If you suspect that an activation code is compromised, call this operation to disable it. A disabled activation code cannot be used to register new migration sources. Existing migration sources are not affected.
//
// @param request - DisableAccessTokenRequest
//
// @return DisableAccessTokenResponse
func (client *Client) DisableAccessToken(request *DisableAccessTokenRequest) (_result *DisableAccessTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableAccessTokenResponse{}
	_body, _err := client.DisableAccessTokenWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Dissociates a migration source from a workgroup if the migration source no longer requires batch migration through the workgroup or if the workgroup needs to be deleted.
//
// @param request - DisassociateSourceServersRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisassociateSourceServersResponse
func (client *Client) DisassociateSourceServersWithOptions(request *DisassociateSourceServersRequest, runtime *dara.RuntimeOptions) (_result *DisassociateSourceServersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.SourceId) {
		query["SourceId"] = request.SourceId
	}

	if !dara.IsNil(request.WorkgroupId) {
		query["WorkgroupId"] = request.WorkgroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisassociateSourceServers"),
		Version:     dara.String("2019-06-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisassociateSourceServersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Dissociates a migration source from a workgroup if the migration source no longer requires batch migration through the workgroup or if the workgroup needs to be deleted.
//
// @param request - DisassociateSourceServersRequest
//
// @return DisassociateSourceServersResponse
func (client *Client) DisassociateSourceServers(request *DisassociateSourceServersRequest) (_result *DisassociateSourceServersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisassociateSourceServersResponse{}
	_body, _err := client.DisassociateSourceServersWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the created activation codes and their usage.
//
// Description:
//
// Queries the created activation codes and their usage.
//
// The status of an activation code can be activated, unactivated, or expired.
//
// @param request - ListAccessTokensRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAccessTokensResponse
func (client *Client) ListAccessTokensWithOptions(request *ListAccessTokensRequest, runtime *dara.RuntimeOptions) (_result *ListAccessTokensResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccessTokenId) {
		query["AccessTokenId"] = request.AccessTokenId
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAccessTokens"),
		Version:     dara.String("2019-06-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAccessTokensResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the created activation codes and their usage.
//
// Description:
//
// Queries the created activation codes and their usage.
//
// The status of an activation code can be activated, unactivated, or expired.
//
// @param request - ListAccessTokensRequest
//
// @return ListAccessTokensResponse
func (client *Client) ListAccessTokens(request *ListAccessTokensRequest) (_result *ListAccessTokensResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAccessTokensResponse{}
	_body, _err := client.ListAccessTokensWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the tags bound to one or more Server Migration Center (SMC) resources, including migration sources and migration tasks.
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

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceId) {
		query["ResourceId"] = request.ResourceId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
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
		Version:     dara.String("2019-06-01"),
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
// Queries the tags bound to one or more Server Migration Center (SMC) resources, including migration sources and migration tasks.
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
// Modifies the attributes of a migration task.
//
// Description:
//
// ## Operation description
//
// Before you modify a migration task, read the following precautions:
//
// - You can modify the `Name` and `Description` parameters throughout the lifecycle of the migration task.
//
// - You can modify the `Frequency` and `MaxNumberOfImageToKeep` parameters only before the migration task is executed or when the task is in the `Waiting` state.
//
// - You can modify other parameters only before the migration task is executed.
//
// @param request - ModifyReplicationJobAttributeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyReplicationJobAttributeResponse
func (client *Client) ModifyReplicationJobAttributeWithOptions(request *ModifyReplicationJobAttributeRequest, runtime *dara.RuntimeOptions) (_result *ModifyReplicationJobAttributeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ContainerNamespace) {
		query["ContainerNamespace"] = request.ContainerNamespace
	}

	if !dara.IsNil(request.ContainerRepository) {
		query["ContainerRepository"] = request.ContainerRepository
	}

	if !dara.IsNil(request.ContainerTag) {
		query["ContainerTag"] = request.ContainerTag
	}

	if !dara.IsNil(request.DataDisk) {
		query["DataDisk"] = request.DataDisk
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.Frequency) {
		query["Frequency"] = request.Frequency
	}

	if !dara.IsNil(request.ImageName) {
		query["ImageName"] = request.ImageName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.InstanceRamRole) {
		query["InstanceRamRole"] = request.InstanceRamRole
	}

	if !dara.IsNil(request.InstanceType) {
		query["InstanceType"] = request.InstanceType
	}

	if !dara.IsNil(request.JobId) {
		query["JobId"] = request.JobId
	}

	if !dara.IsNil(request.LaunchParameters) {
		query["LaunchParameters"] = request.LaunchParameters
	}

	if !dara.IsNil(request.LaunchTemplateId) {
		query["LaunchTemplateId"] = request.LaunchTemplateId
	}

	if !dara.IsNil(request.LaunchTemplateVersion) {
		query["LaunchTemplateVersion"] = request.LaunchTemplateVersion
	}

	if !dara.IsNil(request.MaxNumberOfImageToKeep) {
		query["MaxNumberOfImageToKeep"] = request.MaxNumberOfImageToKeep
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.NetMode) {
		query["NetMode"] = request.NetMode
	}

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ReplicationParameters) {
		query["ReplicationParameters"] = request.ReplicationParameters
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.ScheduledStartTime) {
		query["ScheduledStartTime"] = request.ScheduledStartTime
	}

	if !dara.IsNil(request.SystemDiskPart) {
		query["SystemDiskPart"] = request.SystemDiskPart
	}

	if !dara.IsNil(request.SystemDiskSize) {
		query["SystemDiskSize"] = request.SystemDiskSize
	}

	if !dara.IsNil(request.TargetType) {
		query["TargetType"] = request.TargetType
	}

	if !dara.IsNil(request.VSwitchId) {
		query["VSwitchId"] = request.VSwitchId
	}

	if !dara.IsNil(request.ValidTime) {
		query["ValidTime"] = request.ValidTime
	}

	if !dara.IsNil(request.VpcId) {
		query["VpcId"] = request.VpcId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyReplicationJobAttribute"),
		Version:     dara.String("2019-06-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyReplicationJobAttributeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the attributes of a migration task.
//
// Description:
//
// ## Operation description
//
// Before you modify a migration task, read the following precautions:
//
// - You can modify the `Name` and `Description` parameters throughout the lifecycle of the migration task.
//
// - You can modify the `Frequency` and `MaxNumberOfImageToKeep` parameters only before the migration task is executed or when the task is in the `Waiting` state.
//
// - You can modify other parameters only before the migration task is executed.
//
// @param request - ModifyReplicationJobAttributeRequest
//
// @return ModifyReplicationJobAttributeResponse
func (client *Client) ModifyReplicationJobAttribute(request *ModifyReplicationJobAttributeRequest) (_result *ModifyReplicationJobAttributeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyReplicationJobAttributeResponse{}
	_body, _err := client.ModifyReplicationJobAttributeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// The ModifySourceServerAttribute operation modifies the name and description of a migration source.
//
// Description:
//
// ## Description
//
// You can modify the name and description of a migration source regardless of its status.
//
// @param request - ModifySourceServerAttributeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifySourceServerAttributeResponse
func (client *Client) ModifySourceServerAttributeWithOptions(request *ModifySourceServerAttributeRequest, runtime *dara.RuntimeOptions) (_result *ModifySourceServerAttributeResponse, _err error) {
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

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.SourceId) {
		query["SourceId"] = request.SourceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifySourceServerAttribute"),
		Version:     dara.String("2019-06-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifySourceServerAttributeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// The ModifySourceServerAttribute operation modifies the name and description of a migration source.
//
// Description:
//
// ## Description
//
// You can modify the name and description of a migration source regardless of its status.
//
// @param request - ModifySourceServerAttributeRequest
//
// @return ModifySourceServerAttributeResponse
func (client *Client) ModifySourceServerAttribute(request *ModifySourceServerAttributeRequest) (_result *ModifySourceServerAttributeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifySourceServerAttributeResponse{}
	_body, _err := client.ModifySourceServerAttributeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the name and description of a workgroup.
//
// @param request - ModifyWorkgroupAttributeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyWorkgroupAttributeResponse
func (client *Client) ModifyWorkgroupAttributeWithOptions(request *ModifyWorkgroupAttributeRequest, runtime *dara.RuntimeOptions) (_result *ModifyWorkgroupAttributeResponse, _err error) {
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

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	if !dara.IsNil(request.WorkgroupId) {
		query["WorkgroupId"] = request.WorkgroupId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyWorkgroupAttribute"),
		Version:     dara.String("2019-06-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyWorkgroupAttributeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the name and description of a workgroup.
//
// @param request - ModifyWorkgroupAttributeRequest
//
// @return ModifyWorkgroupAttributeResponse
func (client *Client) ModifyWorkgroupAttribute(request *ModifyWorkgroupAttributeRequest) (_result *ModifyWorkgroupAttributeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyWorkgroupAttributeResponse{}
	_body, _err := client.ModifyWorkgroupAttributeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Starts a migration task.
//
// Description:
//
// ## Operation description
//
// You can call this API operation to start a migration task only when the task is in the **Ready**, **Stopped**, or **InError*	- state.
//
// @param request - StartReplicationJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StartReplicationJobResponse
func (client *Client) StartReplicationJobWithOptions(request *StartReplicationJobRequest, runtime *dara.RuntimeOptions) (_result *StartReplicationJobResponse, _err error) {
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

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StartReplicationJob"),
		Version:     dara.String("2019-06-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &StartReplicationJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Starts a migration task.
//
// Description:
//
// ## Operation description
//
// You can call this API operation to start a migration task only when the task is in the **Ready**, **Stopped**, or **InError*	- state.
//
// @param request - StartReplicationJobRequest
//
// @return StartReplicationJobResponse
func (client *Client) StartReplicationJob(request *StartReplicationJobRequest) (_result *StartReplicationJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &StartReplicationJobResponse{}
	_body, _err := client.StartReplicationJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Stops a migration task.
//
// Description:
//
// ## Operation description
//
// You can use this API operation to stop a migration task only when it is in the Running and Syncing state.
//
// @param request - StopReplicationJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StopReplicationJobResponse
func (client *Client) StopReplicationJobWithOptions(request *StopReplicationJobRequest, runtime *dara.RuntimeOptions) (_result *StopReplicationJobResponse, _err error) {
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

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StopReplicationJob"),
		Version:     dara.String("2019-06-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &StopReplicationJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Stops a migration task.
//
// Description:
//
// ## Operation description
//
// You can use this API operation to stop a migration task only when it is in the Running and Syncing state.
//
// @param request - StopReplicationJobRequest
//
// @return StopReplicationJobResponse
func (client *Client) StopReplicationJob(request *StopReplicationJobRequest) (_result *StopReplicationJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &StopReplicationJobResponse{}
	_body, _err := client.StopReplicationJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates and attaches tags to a list of specified Server Migration Center (SMC) resources, including migration sources and migration tasks.
//
// Description:
//
// ## Operation description
//
// You can attach up to 20 tags to each SMC resource.
//
// Before attaching tags, Alibaba Cloud checks the number of existing tags on the resource. If the limit is exceeded, an error message is returned.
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
	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceId) {
		query["ResourceId"] = request.ResourceId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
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
		Version:     dara.String("2019-06-01"),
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
// Creates and attaches tags to a list of specified Server Migration Center (SMC) resources, including migration sources and migration tasks.
//
// Description:
//
// ## Operation description
//
// You can attach up to 20 tags to each SMC resource.
//
// Before attaching tags, Alibaba Cloud checks the number of existing tags on the resource. If the limit is exceeded, an error message is returned.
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
// Detaches and deletes tags from the specified Server Migration Center (SMC) resources, including migration sources and migration tasks.
//
// Description:
//
// If tags are no longer in use, you can use this operation to detach and delete tags from migration sources and migration tasks.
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

	if !dara.IsNil(request.OwnerId) {
		query["OwnerId"] = request.OwnerId
	}

	if !dara.IsNil(request.ResourceId) {
		query["ResourceId"] = request.ResourceId
	}

	if !dara.IsNil(request.ResourceOwnerAccount) {
		query["ResourceOwnerAccount"] = request.ResourceOwnerAccount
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
		Version:     dara.String("2019-06-01"),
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
// Detaches and deletes tags from the specified Server Migration Center (SMC) resources, including migration sources and migration tasks.
//
// Description:
//
// If tags are no longer in use, you can use this operation to detach and delete tags from migration sources and migration tasks.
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
