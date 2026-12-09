// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"context"
	openapiutil "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	"github.com/alibabacloud-go/tea/dara"
)

// Summary:
//
// Adds instances to a protection group.
//
// @param request - AddProtectionEntitiesIntoGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddProtectionEntitiesIntoGroupResponse
func (client *Client) AddProtectionEntitiesIntoGroupWithContext(ctx context.Context, request *AddProtectionEntitiesIntoGroupRequest, runtime *dara.RuntimeOptions) (_result *AddProtectionEntitiesIntoGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AgentPort) {
		body["AgentPort"] = request.AgentPort
	}

	if !dara.IsNil(request.DeletionProtection) {
		body["DeletionProtection"] = request.DeletionProtection
	}

	if !dara.IsNil(request.GroupId) {
		body["GroupId"] = request.GroupId
	}

	if !dara.IsNil(request.InstanceIds) {
		body["InstanceIds"] = request.InstanceIds
	}

	if !dara.IsNil(request.StorageSetId) {
		body["StorageSetId"] = request.StorageSetId
	}

	if !dara.IsNil(request.StorageSetPartitionNumber) {
		body["StorageSetPartitionNumber"] = request.StorageSetPartitionNumber
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddProtectionEntitiesIntoGroup"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddProtectionEntitiesIntoGroupResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Replaces the recovery point.
//
// @param request - ChangeRecoveryPointRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ChangeRecoveryPointResponse
func (client *Client) ChangeRecoveryPointWithContext(ctx context.Context, request *ChangeRecoveryPointRequest, runtime *dara.RuntimeOptions) (_result *ChangeRecoveryPointResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EipAddressId) {
		query["EipAddressId"] = request.EipAddressId
	}

	if !dara.IsNil(request.RecoveryCpu) {
		query["RecoveryCpu"] = request.RecoveryCpu
	}

	if !dara.IsNil(request.RecoveryEssdPerformanceLevel) {
		query["RecoveryEssdPerformanceLevel"] = request.RecoveryEssdPerformanceLevel
	}

	if !dara.IsNil(request.RecoveryInstanceName) {
		query["RecoveryInstanceName"] = request.RecoveryInstanceName
	}

	if !dara.IsNil(request.RecoveryInstanceType) {
		query["RecoveryInstanceType"] = request.RecoveryInstanceType
	}

	if !dara.IsNil(request.RecoveryIpAddress) {
		query["RecoveryIpAddress"] = request.RecoveryIpAddress
	}

	if !dara.IsNil(request.RecoveryMemory) {
		query["RecoveryMemory"] = request.RecoveryMemory
	}

	if !dara.IsNil(request.RecoveryNetwork) {
		query["RecoveryNetwork"] = request.RecoveryNetwork
	}

	if !dara.IsNil(request.RecoveryPointId) {
		query["RecoveryPointId"] = request.RecoveryPointId
	}

	if !dara.IsNil(request.RecoveryPointTime) {
		query["RecoveryPointTime"] = request.RecoveryPointTime
	}

	if !dara.IsNil(request.RecoveryPostScriptContent) {
		query["RecoveryPostScriptContent"] = request.RecoveryPostScriptContent
	}

	if !dara.IsNil(request.RecoveryPostScriptType) {
		query["RecoveryPostScriptType"] = request.RecoveryPostScriptType
	}

	if !dara.IsNil(request.RecoveryReserveIp) {
		query["RecoveryReserveIp"] = request.RecoveryReserveIp
	}

	if !dara.IsNil(request.RecoveryUseDhcp) {
		query["RecoveryUseDhcp"] = request.RecoveryUseDhcp
	}

	if !dara.IsNil(request.RecoveryUseEssd) {
		query["RecoveryUseEssd"] = request.RecoveryUseEssd
	}

	if !dara.IsNil(request.RecoveryUseSsd) {
		query["RecoveryUseSsd"] = request.RecoveryUseSsd
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.ServerId) {
		query["ServerId"] = request.ServerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ChangeRecoveryPoint"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ChangeRecoveryPointResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Confirms a failover.
//
// @param request - CommitFailoverRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CommitFailoverResponse
func (client *Client) CommitFailoverWithContext(ctx context.Context, request *CommitFailoverRequest, runtime *dara.RuntimeOptions) (_result *CommitFailoverResponse, _err error) {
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

	if !dara.IsNil(request.ServerId) {
		query["ServerId"] = request.ServerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CommitFailover"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CommitFailoverResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a site pair.
//
// @param request - CreateDrSitePairRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDrSitePairResponse
func (client *Client) CreateDrSitePairWithContext(ctx context.Context, request *CreateDrSitePairRequest, runtime *dara.RuntimeOptions) (_result *CreateDrSitePairResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AutoCreateDrVpc) {
		body["AutoCreateDrVpc"] = request.AutoCreateDrVpc
	}

	if !dara.IsNil(request.PrimarySiteCloudId) {
		body["PrimarySiteCloudId"] = request.PrimarySiteCloudId
	}

	if !dara.IsNil(request.PrimarySiteName) {
		body["PrimarySiteName"] = request.PrimarySiteName
	}

	if !dara.IsNil(request.PrimarySiteRegionId) {
		body["PrimarySiteRegionId"] = request.PrimarySiteRegionId
	}

	if !dara.IsNil(request.PrimarySiteType) {
		body["PrimarySiteType"] = request.PrimarySiteType
	}

	if !dara.IsNil(request.PrimarySiteVpcId) {
		body["PrimarySiteVpcId"] = request.PrimarySiteVpcId
	}

	if !dara.IsNil(request.PrimarySiteZoneId) {
		body["PrimarySiteZoneId"] = request.PrimarySiteZoneId
	}

	if !dara.IsNil(request.ReplicationType) {
		body["ReplicationType"] = request.ReplicationType
	}

	if !dara.IsNil(request.SecondarySiteCloudId) {
		body["SecondarySiteCloudId"] = request.SecondarySiteCloudId
	}

	if !dara.IsNil(request.SecondarySiteName) {
		body["SecondarySiteName"] = request.SecondarySiteName
	}

	if !dara.IsNil(request.SecondarySiteRegionId) {
		body["SecondarySiteRegionId"] = request.SecondarySiteRegionId
	}

	if !dara.IsNil(request.SecondarySiteType) {
		body["SecondarySiteType"] = request.SecondarySiteType
	}

	if !dara.IsNil(request.SecondarySiteVpcId) {
		body["SecondarySiteVpcId"] = request.SecondarySiteVpcId
	}

	if !dara.IsNil(request.SecondarySiteZoneId) {
		body["SecondarySiteZoneId"] = request.SecondarySiteZoneId
	}

	if !dara.IsNil(request.SitePairType) {
		body["SitePairType"] = request.SitePairType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDrSitePair"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDrSitePairResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a network mapping.
//
// @param request - CreateNetworkMappingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateNetworkMappingResponse
func (client *Client) CreateNetworkMappingWithContext(ctx context.Context, request *CreateNetworkMappingRequest, runtime *dara.RuntimeOptions) (_result *CreateNetworkMappingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.PrimaryInfrastructureId) {
		body["PrimaryInfrastructureId"] = request.PrimaryInfrastructureId
	}

	if !dara.IsNil(request.PrimaryNetworkId) {
		body["PrimaryNetworkId"] = request.PrimaryNetworkId
	}

	if !dara.IsNil(request.SecondaryInfrastructureId) {
		body["SecondaryInfrastructureId"] = request.SecondaryInfrastructureId
	}

	if !dara.IsNil(request.SecondaryNetworkId) {
		body["SecondaryNetworkId"] = request.SecondaryNetworkId
	}

	if !dara.IsNil(request.SitePairId) {
		body["SitePairId"] = request.SitePairId
	}

	if !dara.IsNil(request.SiteScopeType) {
		body["SiteScopeType"] = request.SiteScopeType
	}

	if !dara.IsNil(request.ZoneMappingId) {
		body["ZoneMappingId"] = request.ZoneMappingId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateNetworkMapping"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateNetworkMappingResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Create a protection group.
//
// @param request - CreateProtectionGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateProtectionGroupResponse
func (client *Client) CreateProtectionGroupWithContext(ctx context.Context, request *CreateProtectionGroupRequest, runtime *dara.RuntimeOptions) (_result *CreateProtectionGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DrStorageSetId) {
		body["DrStorageSetId"] = request.DrStorageSetId
	}

	if !dara.IsNil(request.Name) {
		body["Name"] = request.Name
	}

	if !dara.IsNil(request.PrimaryInfrastructureId) {
		body["PrimaryInfrastructureId"] = request.PrimaryInfrastructureId
	}

	if !dara.IsNil(request.PrimaryZoneId) {
		body["PrimaryZoneId"] = request.PrimaryZoneId
	}

	if !dara.IsNil(request.ProductStorageSetId) {
		body["ProductStorageSetId"] = request.ProductStorageSetId
	}

	if !dara.IsNil(request.ReplicaBandwidth) {
		body["ReplicaBandwidth"] = request.ReplicaBandwidth
	}

	if !dara.IsNil(request.Rpo) {
		body["Rpo"] = request.Rpo
	}

	if !dara.IsNil(request.SecondaryInfrastructureId) {
		body["SecondaryInfrastructureId"] = request.SecondaryInfrastructureId
	}

	if !dara.IsNil(request.SecondaryZoneId) {
		body["SecondaryZoneId"] = request.SecondaryZoneId
	}

	if !dara.IsNil(request.SitePairId) {
		body["SitePairId"] = request.SitePairId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateProtectionGroup"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateProtectionGroupResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a recovery plan.
//
// @param request - CreateRecoveryPlanRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateRecoveryPlanResponse
func (client *Client) CreateRecoveryPlanWithContext(ctx context.Context, request *CreateRecoveryPlanRequest, runtime *dara.RuntimeOptions) (_result *CreateRecoveryPlanResponse, _err error) {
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

	if !dara.IsNil(request.Direction) {
		query["Direction"] = request.Direction
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.SitePairId) {
		query["SitePairId"] = request.SitePairId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateRecoveryPlan"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateRecoveryPlanResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a security group mapping.
//
// @param request - CreateSecurityGroupMappingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSecurityGroupMappingResponse
func (client *Client) CreateSecurityGroupMappingWithContext(ctx context.Context, request *CreateSecurityGroupMappingRequest, runtime *dara.RuntimeOptions) (_result *CreateSecurityGroupMappingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AutoCreateSecurityGroup) {
		body["AutoCreateSecurityGroup"] = request.AutoCreateSecurityGroup
	}

	if !dara.IsNil(request.AutoSyncRule) {
		body["AutoSyncRule"] = request.AutoSyncRule
	}

	if !dara.IsNil(request.CreateSecurityGroupName) {
		body["CreateSecurityGroupName"] = request.CreateSecurityGroupName
	}

	if !dara.IsNil(request.PrimaryInfrastructureId) {
		body["PrimaryInfrastructureId"] = request.PrimaryInfrastructureId
	}

	if !dara.IsNil(request.PrimarySecurityGroupId) {
		body["PrimarySecurityGroupId"] = request.PrimarySecurityGroupId
	}

	if !dara.IsNil(request.SecondaryInfrastructureId) {
		body["SecondaryInfrastructureId"] = request.SecondaryInfrastructureId
	}

	if !dara.IsNil(request.SecondarySecurityGroupId) {
		body["SecondarySecurityGroupId"] = request.SecondarySecurityGroupId
	}

	if !dara.IsNil(request.SitePairId) {
		body["SitePairId"] = request.SitePairId
	}

	if !dara.IsNil(request.SiteScopeType) {
		body["SiteScopeType"] = request.SiteScopeType
	}

	if !dara.IsNil(request.ZoneMappingId) {
		body["ZoneMappingId"] = request.ZoneMappingId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSecurityGroupMapping"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSecurityGroupMappingResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a disaster recovery site pair.
//
// @param request - CreateSitePairRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSitePairResponse
func (client *Client) CreateSitePairWithContext(ctx context.Context, request *CreateSitePairRequest, runtime *dara.RuntimeOptions) (_result *CreateSitePairResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PrimarySiteName) {
		query["PrimarySiteName"] = request.PrimarySiteName
	}

	if !dara.IsNil(request.PrimarySiteRegionId) {
		query["PrimarySiteRegionId"] = request.PrimarySiteRegionId
	}

	if !dara.IsNil(request.PrimarySiteType) {
		query["PrimarySiteType"] = request.PrimarySiteType
	}

	if !dara.IsNil(request.PrimarySiteVpcId) {
		query["PrimarySiteVpcId"] = request.PrimarySiteVpcId
	}

	if !dara.IsNil(request.PrimarySiteZoneId) {
		query["PrimarySiteZoneId"] = request.PrimarySiteZoneId
	}

	if !dara.IsNil(request.SecondarySiteName) {
		query["SecondarySiteName"] = request.SecondarySiteName
	}

	if !dara.IsNil(request.SecondarySiteRegionId) {
		query["SecondarySiteRegionId"] = request.SecondarySiteRegionId
	}

	if !dara.IsNil(request.SecondarySiteType) {
		query["SecondarySiteType"] = request.SecondarySiteType
	}

	if !dara.IsNil(request.SecondarySiteVpcId) {
		query["SecondarySiteVpcId"] = request.SecondarySiteVpcId
	}

	if !dara.IsNil(request.SecondarySiteZoneId) {
		query["SecondarySiteZoneId"] = request.SecondarySiteZoneId
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.SitePairType) {
		query["SitePairType"] = request.SitePairType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSitePair"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSitePairResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a zone mapping.
//
// @param request - CreateZoneMappingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateZoneMappingResponse
func (client *Client) CreateZoneMappingWithContext(ctx context.Context, request *CreateZoneMappingRequest, runtime *dara.RuntimeOptions) (_result *CreateZoneMappingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.PrimaryZoneId) {
		body["PrimaryZoneId"] = request.PrimaryZoneId
	}

	if !dara.IsNil(request.SecondaryZoneId) {
		body["SecondaryZoneId"] = request.SecondaryZoneId
	}

	if !dara.IsNil(request.SitePairId) {
		body["SitePairId"] = request.SitePairId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateZoneMapping"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateZoneMappingResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a site pair.
//
// @param request - DeleteDrSitePairRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDrSitePairResponse
func (client *Client) DeleteDrSitePairWithContext(ctx context.Context, request *DeleteDrSitePairRequest, runtime *dara.RuntimeOptions) (_result *DeleteDrSitePairResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.SitePairId) {
		body["SitePairId"] = request.SitePairId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDrSitePair"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDrSitePairResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a network mapping.
//
// @param request - DeleteNetworkMappingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteNetworkMappingResponse
func (client *Client) DeleteNetworkMappingWithContext(ctx context.Context, request *DeleteNetworkMappingRequest, runtime *dara.RuntimeOptions) (_result *DeleteNetworkMappingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.NetworkMappingId) {
		body["NetworkMappingId"] = request.NetworkMappingId
	}

	if !dara.IsNil(request.SitePairId) {
		body["SitePairId"] = request.SitePairId
	}

	if !dara.IsNil(request.SiteScopeType) {
		body["SiteScopeType"] = request.SiteScopeType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteNetworkMapping"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteNetworkMappingResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a protection group.
//
// @param request - DeleteProtectionGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteProtectionGroupResponse
func (client *Client) DeleteProtectionGroupWithContext(ctx context.Context, request *DeleteProtectionGroupRequest, runtime *dara.RuntimeOptions) (_result *DeleteProtectionGroupResponse, _err error) {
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

	if !dara.IsNil(request.SitePairId) {
		body["SitePairId"] = request.SitePairId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteProtectionGroup"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteProtectionGroupResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a specified recovery plan based on the recovery plan ID.
//
// @param request - DeleteRecoveryPlanRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteRecoveryPlanResponse
func (client *Client) DeleteRecoveryPlanWithContext(ctx context.Context, request *DeleteRecoveryPlanRequest, runtime *dara.RuntimeOptions) (_result *DeleteRecoveryPlanResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RecoveryPlanId) {
		query["RecoveryPlanId"] = request.RecoveryPlanId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteRecoveryPlan"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteRecoveryPlanResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a security group mapping.
//
// @param request - DeleteSecurityGroupMappingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteSecurityGroupMappingResponse
func (client *Client) DeleteSecurityGroupMappingWithContext(ctx context.Context, request *DeleteSecurityGroupMappingRequest, runtime *dara.RuntimeOptions) (_result *DeleteSecurityGroupMappingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.SecurityGroupMappingId) {
		body["SecurityGroupMappingId"] = request.SecurityGroupMappingId
	}

	if !dara.IsNil(request.SitePairId) {
		body["SitePairId"] = request.SitePairId
	}

	if !dara.IsNil(request.SiteScopeType) {
		body["SiteScopeType"] = request.SiteScopeType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteSecurityGroupMapping"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteSecurityGroupMappingResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a site pair.
//
// @param request - DeleteSitePairRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteSitePairResponse
func (client *Client) DeleteSitePairWithContext(ctx context.Context, request *DeleteSitePairRequest, runtime *dara.RuntimeOptions) (_result *DeleteSitePairResponse, _err error) {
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

	if !dara.IsNil(request.SitePairId) {
		query["SitePairId"] = request.SitePairId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteSitePair"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteSitePairResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a zone mapping.
//
// @param request - DeleteZoneMappingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteZoneMappingResponse
func (client *Client) DeleteZoneMappingWithContext(ctx context.Context, request *DeleteZoneMappingRequest, runtime *dara.RuntimeOptions) (_result *DeleteZoneMappingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.SitePairId) {
		body["SitePairId"] = request.SitePairId
	}

	if !dara.IsNil(request.ZoneMappingId) {
		body["ZoneMappingId"] = request.ZoneMappingId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteZoneMapping"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteZoneMappingResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the available instance types for scenarios such as disaster recovery drills, failover, and failback.
//
// @param request - DescribeAvailableInstanceTypesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAvailableInstanceTypesResponse
func (client *Client) DescribeAvailableInstanceTypesWithContext(ctx context.Context, request *DescribeAvailableInstanceTypesRequest, runtime *dara.RuntimeOptions) (_result *DescribeAvailableInstanceTypesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ChargeType) {
		query["ChargeType"] = request.ChargeType
	}

	if !dara.IsNil(request.DiskType) {
		query["DiskType"] = request.DiskType
	}

	if !dara.IsNil(request.Filter) {
		query["Filter"] = request.Filter
	}

	if !dara.IsNil(request.IoOptimized) {
		query["IoOptimized"] = request.IoOptimized
	}

	if !dara.IsNil(request.Network) {
		query["Network"] = request.Network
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

	if !dara.IsNil(request.Region) {
		query["Region"] = request.Region
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.SortBy) {
		query["SortBy"] = request.SortBy
	}

	if !dara.IsNil(request.UserClient) {
		query["UserClient"] = request.UserClient
	}

	if !dara.IsNil(request.ZoneId) {
		query["ZoneId"] = request.ZoneId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAvailableInstanceTypes"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAvailableInstanceTypesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the disaster recovery site pairs.
//
// @param request - DescribeDrSitePairsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDrSitePairsResponse
func (client *Client) DescribeDrSitePairsWithContext(ctx context.Context, request *DescribeDrSitePairsRequest, runtime *dara.RuntimeOptions) (_result *DescribeDrSitePairsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.PageNumber) {
		body["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SitePairIds) {
		body["SitePairIds"] = request.SitePairIds
	}

	if !dara.IsNil(request.SitePairType) {
		body["SitePairType"] = request.SitePairType
	}

	if !dara.IsNil(request.Statistics) {
		body["Statistics"] = request.Statistics
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDrSitePairs"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDrSitePairsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the site infrastructure information. Hybrid Disaster Recovery supports IDC-to-cloud disaster recovery, cross-region disaster recovery, and cross-zone disaster recovery. The infrastructure used by sites varies across scenarios. For example, the source site for IDC-to-cloud disaster recovery may use physical servers or vCenter as the infrastructure, whereas cross-region and cross-zone disaster recovery primarily use Alibaba Cloud as the infrastructure.
//
// @param request - DescribeInfrastructuresRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeInfrastructuresResponse
func (client *Client) DescribeInfrastructuresWithContext(ctx context.Context, request *DescribeInfrastructuresRequest, runtime *dara.RuntimeOptions) (_result *DescribeInfrastructuresResponse, _err error) {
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

	if !dara.IsNil(request.SiteId) {
		query["SiteId"] = request.SiteId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeInfrastructures"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeInfrastructuresResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the network mappings.
//
// @param request - DescribeNetworkMappingsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeNetworkMappingsResponse
func (client *Client) DescribeNetworkMappingsWithContext(ctx context.Context, request *DescribeNetworkMappingsRequest, runtime *dara.RuntimeOptions) (_result *DescribeNetworkMappingsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.NetworkMappingId) {
		body["NetworkMappingId"] = request.NetworkMappingId
	}

	if !dara.IsNil(request.SitePairId) {
		body["SitePairId"] = request.SitePairId
	}

	if !dara.IsNil(request.SiteScopeType) {
		body["SiteScopeType"] = request.SiteScopeType
	}

	if !dara.IsNil(request.ZoneMappingId) {
		body["ZoneMappingId"] = request.ZoneMappingId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeNetworkMappings"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeNetworkMappingsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Deprecated: OpenAPI DescribeProtectionEntities is deprecated, please use hdr::2017-09-25::DescribeProtectionInstances instead.
//
// Summary:
//
// Queries a list of protected instances.
//
// @param request - DescribeProtectionEntitiesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeProtectionEntitiesResponse
func (client *Client) DescribeProtectionEntitiesWithContext(ctx context.Context, request *DescribeProtectionEntitiesRequest, runtime *dara.RuntimeOptions) (_result *DescribeProtectionEntitiesResponse, _err error) {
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

	if !dara.IsNil(request.InstanceId) {
		body["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.InstanceName) {
		body["InstanceName"] = request.InstanceName
	}

	if !dara.IsNil(request.PageNumber) {
		body["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ProtectionInstanceId) {
		body["ProtectionInstanceId"] = request.ProtectionInstanceId
	}

	if !dara.IsNil(request.Statuses) {
		body["Statuses"] = request.Statuses
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeProtectionEntities"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeProtectionEntitiesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of protection groups.
//
// @param request - DescribeProtectionGroupsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeProtectionGroupsResponse
func (client *Client) DescribeProtectionGroupsWithContext(ctx context.Context, request *DescribeProtectionGroupsRequest, runtime *dara.RuntimeOptions) (_result *DescribeProtectionGroupsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Directions) {
		body["Directions"] = request.Directions
	}

	if !dara.IsNil(request.GroupId) {
		body["GroupId"] = request.GroupId
	}

	if !dara.IsNil(request.Name) {
		body["Name"] = request.Name
	}

	if !dara.IsNil(request.PageNumber) {
		body["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RemoteCloudId) {
		body["RemoteCloudId"] = request.RemoteCloudId
	}

	if !dara.IsNil(request.ReplicationTypes) {
		body["ReplicationTypes"] = request.ReplicationTypes
	}

	if !dara.IsNil(request.SitePairId) {
		body["SitePairId"] = request.SitePairId
	}

	if !dara.IsNil(request.SitePairTypes) {
		body["SitePairTypes"] = request.SitePairTypes
	}

	if !dara.IsNil(request.Statuses) {
		body["Statuses"] = request.Statuses
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeProtectionGroups"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeProtectionGroupsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a recovery plan.
//
// @param request - DescribeRecoveryPlanRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeRecoveryPlanResponse
func (client *Client) DescribeRecoveryPlanWithContext(ctx context.Context, request *DescribeRecoveryPlanRequest, runtime *dara.RuntimeOptions) (_result *DescribeRecoveryPlanResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RecoveryPlanId) {
		query["RecoveryPlanId"] = request.RecoveryPlanId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeRecoveryPlan"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeRecoveryPlanResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the recovery plans in a site pair.
//
// @param request - DescribeRecoveryPlansRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeRecoveryPlansResponse
func (client *Client) DescribeRecoveryPlansWithContext(ctx context.Context, request *DescribeRecoveryPlansRequest, runtime *dara.RuntimeOptions) (_result *DescribeRecoveryPlansResponse, _err error) {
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

	if !dara.IsNil(request.SitePairId) {
		query["SitePairId"] = request.SitePairId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeRecoveryPlans"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeRecoveryPlansResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries available recovery points.
//
// @param request - DescribeRecoveryPointsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeRecoveryPointsResponse
func (client *Client) DescribeRecoveryPointsWithContext(ctx context.Context, request *DescribeRecoveryPointsRequest, runtime *dara.RuntimeOptions) (_result *DescribeRecoveryPointsResponse, _err error) {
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

	if !dara.IsNil(request.ServerId) {
		query["ServerId"] = request.ServerId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeRecoveryPoints"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeRecoveryPointsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries protected servers.
//
// @param request - DescribeServerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeServerResponse
func (client *Client) DescribeServerWithContext(ctx context.Context, request *DescribeServerRequest, runtime *dara.RuntimeOptions) (_result *DescribeServerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ServerId) {
		query["ServerId"] = request.ServerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeServer"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeServerResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries protected servers.
//
// @param request - DescribeServersRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeServersResponse
func (client *Client) DescribeServersWithContext(ctx context.Context, request *DescribeServersRequest, runtime *dara.RuntimeOptions) (_result *DescribeServersResponse, _err error) {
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

	if !dara.IsNil(request.ServerIds) {
		query["ServerIds"] = request.ServerIds
	}

	if !dara.IsNil(request.SitePairId) {
		query["SitePairId"] = request.SitePairId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeServers"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeServersResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the site information.
//
// @param request - DescribeSiteRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSiteResponse
func (client *Client) DescribeSiteWithContext(ctx context.Context, request *DescribeSiteRequest, runtime *dara.RuntimeOptions) (_result *DescribeSiteResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.SiteId) {
		query["SiteId"] = request.SiteId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSite"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSiteResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries site pair information.
//
// @param request - DescribeSitePairRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSitePairResponse
func (client *Client) DescribeSitePairWithContext(ctx context.Context, request *DescribeSitePairRequest, runtime *dara.RuntimeOptions) (_result *DescribeSitePairResponse, _err error) {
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

	if !dara.IsNil(request.SitePairId) {
		query["SitePairId"] = request.SitePairId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSitePair"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSitePairResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the security group mappings of a site pair.
//
// @param request - DescribeSitePairSecurityGroupMappingsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSitePairSecurityGroupMappingsResponse
func (client *Client) DescribeSitePairSecurityGroupMappingsWithContext(ctx context.Context, request *DescribeSitePairSecurityGroupMappingsRequest, runtime *dara.RuntimeOptions) (_result *DescribeSitePairSecurityGroupMappingsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.SecurityGroupMappingId) {
		body["SecurityGroupMappingId"] = request.SecurityGroupMappingId
	}

	if !dara.IsNil(request.SitePairId) {
		body["SitePairId"] = request.SitePairId
	}

	if !dara.IsNil(request.SiteScopeType) {
		body["SiteScopeType"] = request.SiteScopeType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSitePairSecurityGroupMappings"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSitePairSecurityGroupMappingsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Query performance statistics for a site.
//
// @param request - DescribeSitePairStatisticsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSitePairStatisticsResponse
func (client *Client) DescribeSitePairStatisticsWithContext(ctx context.Context, request *DescribeSitePairStatisticsRequest, runtime *dara.RuntimeOptions) (_result *DescribeSitePairStatisticsResponse, _err error) {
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

	if !dara.IsNil(request.SitePairId) {
		query["SitePairId"] = request.SitePairId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSitePairStatistics"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSitePairStatisticsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Query site pair information.
//
// @param request - DescribeSitePairsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSitePairsResponse
func (client *Client) DescribeSitePairsWithContext(ctx context.Context, request *DescribeSitePairsRequest, runtime *dara.RuntimeOptions) (_result *DescribeSitePairsResponse, _err error) {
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

	if !dara.IsNil(request.SitePairType) {
		query["SitePairType"] = request.SitePairType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSitePairs"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSitePairsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the overview information.
//
// @param request - DescribeSummaryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSummaryResponse
func (client *Client) DescribeSummaryWithContext(ctx context.Context, request *DescribeSummaryRequest, runtime *dara.RuntimeOptions) (_result *DescribeSummaryResponse, _err error) {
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
		Action:      dara.String("DescribeSummary"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSummaryResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a specified task by task ID.
//
// @param request - DescribeTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeTaskResponse
func (client *Client) DescribeTaskWithContext(ctx context.Context, request *DescribeTaskRequest, runtime *dara.RuntimeOptions) (_result *DescribeTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeTask"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeTaskResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists tasks.
//
// @param request - DescribeTasksRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeTasksResponse
func (client *Client) DescribeTasksWithContext(ctx context.Context, request *DescribeTasksRequest, runtime *dara.RuntimeOptions) (_result *DescribeTasksResponse, _err error) {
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

	if !dara.IsNil(request.SitePairId) {
		query["SitePairId"] = request.SitePairId
	}

	if !dara.IsNil(request.SortBy) {
		query["SortBy"] = request.SortBy
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeTasks"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeTasksResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of zone mappings.
//
// @param request - DescribeZoneMappingsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeZoneMappingsResponse
func (client *Client) DescribeZoneMappingsWithContext(ctx context.Context, request *DescribeZoneMappingsRequest, runtime *dara.RuntimeOptions) (_result *DescribeZoneMappingsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.SitePairId) {
		body["SitePairId"] = request.SitePairId
	}

	if !dara.IsNil(request.SiteScopeType) {
		body["SiteScopeType"] = request.SiteScopeType
	}

	if !dara.IsNil(request.ZoneMappingId) {
		body["ZoneMappingId"] = request.ZoneMappingId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeZoneMappings"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeZoneMappingsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Stop replication.
//
// @param request - DisableReplicationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableReplicationResponse
func (client *Client) DisableReplicationWithContext(ctx context.Context, request *DisableReplicationRequest, runtime *dara.RuntimeOptions) (_result *DisableReplicationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ServerId) {
		query["ServerId"] = request.ServerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableReplication"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableReplicationResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Starts replication.
//
// @param request - EnableReplicationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableReplicationResponse
func (client *Client) EnableReplicationWithContext(ctx context.Context, request *EnableReplicationRequest, runtime *dara.RuntimeOptions) (_result *EnableReplicationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CrashConsistentPointPolicy) {
		query["CrashConsistentPointPolicy"] = request.CrashConsistentPointPolicy
	}

	if !dara.IsNil(request.RecoveryNetwork) {
		query["RecoveryNetwork"] = request.RecoveryNetwork
	}

	if !dara.IsNil(request.ReplicationNetwork) {
		query["ReplicationNetwork"] = request.ReplicationNetwork
	}

	if !dara.IsNil(request.ReplicationUseEssd) {
		query["ReplicationUseEssd"] = request.ReplicationUseEssd
	}

	if !dara.IsNil(request.ReplicationUseSsd) {
		query["ReplicationUseSsd"] = request.ReplicationUseSsd
	}

	if !dara.IsNil(request.ServerId) {
		query["ServerId"] = request.ServerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableReplication"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableReplicationResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Failback.
//
// @param request - FailbackRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FailbackResponse
func (client *Client) FailbackWithContext(ctx context.Context, request *FailbackRequest, runtime *dara.RuntimeOptions) (_result *FailbackResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RecoveryCpu) {
		query["RecoveryCpu"] = request.RecoveryCpu
	}

	if !dara.IsNil(request.RecoveryInfrastructureId) {
		query["RecoveryInfrastructureId"] = request.RecoveryInfrastructureId
	}

	if !dara.IsNil(request.RecoveryInstanceName) {
		query["RecoveryInstanceName"] = request.RecoveryInstanceName
	}

	if !dara.IsNil(request.RecoveryInstanceType) {
		query["RecoveryInstanceType"] = request.RecoveryInstanceType
	}

	if !dara.IsNil(request.RecoveryIpAddress) {
		query["RecoveryIpAddress"] = request.RecoveryIpAddress
	}

	if !dara.IsNil(request.RecoveryMemory) {
		query["RecoveryMemory"] = request.RecoveryMemory
	}

	if !dara.IsNil(request.RecoveryNetwork) {
		query["RecoveryNetwork"] = request.RecoveryNetwork
	}

	if !dara.IsNil(request.RecoveryPointId) {
		query["RecoveryPointId"] = request.RecoveryPointId
	}

	if !dara.IsNil(request.RecoveryPostScriptContent) {
		query["RecoveryPostScriptContent"] = request.RecoveryPostScriptContent
	}

	if !dara.IsNil(request.RecoveryPostScriptType) {
		query["RecoveryPostScriptType"] = request.RecoveryPostScriptType
	}

	if !dara.IsNil(request.RecoveryReserveIp) {
		query["RecoveryReserveIp"] = request.RecoveryReserveIp
	}

	if !dara.IsNil(request.RecoveryUseDhcp) {
		query["RecoveryUseDhcp"] = request.RecoveryUseDhcp
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.ServerId) {
		query["ServerId"] = request.ServerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("Failback"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &FailbackResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a forced failover.
//
// @param request - ForcedFailoverRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ForcedFailoverResponse
func (client *Client) ForcedFailoverWithContext(ctx context.Context, request *ForcedFailoverRequest, runtime *dara.RuntimeOptions) (_result *ForcedFailoverResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EipAddressId) {
		query["EipAddressId"] = request.EipAddressId
	}

	if !dara.IsNil(request.RecoveryCpu) {
		query["RecoveryCpu"] = request.RecoveryCpu
	}

	if !dara.IsNil(request.RecoveryEssdPerformanceLevel) {
		query["RecoveryEssdPerformanceLevel"] = request.RecoveryEssdPerformanceLevel
	}

	if !dara.IsNil(request.RecoveryInstanceName) {
		query["RecoveryInstanceName"] = request.RecoveryInstanceName
	}

	if !dara.IsNil(request.RecoveryInstanceType) {
		query["RecoveryInstanceType"] = request.RecoveryInstanceType
	}

	if !dara.IsNil(request.RecoveryIpAddress) {
		query["RecoveryIpAddress"] = request.RecoveryIpAddress
	}

	if !dara.IsNil(request.RecoveryMemory) {
		query["RecoveryMemory"] = request.RecoveryMemory
	}

	if !dara.IsNil(request.RecoveryNetwork) {
		query["RecoveryNetwork"] = request.RecoveryNetwork
	}

	if !dara.IsNil(request.RecoveryPointId) {
		query["RecoveryPointId"] = request.RecoveryPointId
	}

	if !dara.IsNil(request.RecoveryPointTime) {
		query["RecoveryPointTime"] = request.RecoveryPointTime
	}

	if !dara.IsNil(request.RecoveryPostScriptContent) {
		query["RecoveryPostScriptContent"] = request.RecoveryPostScriptContent
	}

	if !dara.IsNil(request.RecoveryPostScriptType) {
		query["RecoveryPostScriptType"] = request.RecoveryPostScriptType
	}

	if !dara.IsNil(request.RecoveryReserveIp) {
		query["RecoveryReserveIp"] = request.RecoveryReserveIp
	}

	if !dara.IsNil(request.RecoveryUseDhcp) {
		query["RecoveryUseDhcp"] = request.RecoveryUseDhcp
	}

	if !dara.IsNil(request.RecoveryUseEssd) {
		query["RecoveryUseEssd"] = request.RecoveryUseEssd
	}

	if !dara.IsNil(request.RecoveryUseSsd) {
		query["RecoveryUseSsd"] = request.RecoveryUseSsd
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.ServerId) {
		query["ServerId"] = request.ServerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ForcedFailover"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ForcedFailoverResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Add servers to protection.
//
// @param request - RegisterServersRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RegisterServersResponse
func (client *Client) RegisterServersWithContext(ctx context.Context, request *RegisterServersRequest, runtime *dara.RuntimeOptions) (_result *RegisterServersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AgentPort) {
		query["AgentPort"] = request.AgentPort
	}

	if !dara.IsNil(request.ServerInstancesInfo) {
		query["ServerInstancesInfo"] = request.ServerInstancesInfo
	}

	if !dara.IsNil(request.SitePairId) {
		query["SitePairId"] = request.SitePairId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RegisterServers"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RegisterServersResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Removes protected instances from a protection group.
//
// @param request - RemoveProtectionEntitiesFromGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveProtectionEntitiesFromGroupResponse
func (client *Client) RemoveProtectionEntitiesFromGroupWithContext(ctx context.Context, request *RemoveProtectionEntitiesFromGroupRequest, runtime *dara.RuntimeOptions) (_result *RemoveProtectionEntitiesFromGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DeletionProtection) {
		body["DeletionProtection"] = request.DeletionProtection
	}

	if !dara.IsNil(request.EntityIds) {
		body["EntityIds"] = request.EntityIds
	}

	if !dara.IsNil(request.GroupId) {
		body["GroupId"] = request.GroupId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RemoveProtectionEntitiesFromGroup"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RemoveProtectionEntitiesFromGroupResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Stops reverse replication.
//
// @param request - ReversedDisableReplicationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReversedDisableReplicationResponse
func (client *Client) ReversedDisableReplicationWithContext(ctx context.Context, request *ReversedDisableReplicationRequest, runtime *dara.RuntimeOptions) (_result *ReversedDisableReplicationResponse, _err error) {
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

	if !dara.IsNil(request.ServerId) {
		query["ServerId"] = request.ServerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReversedDisableReplication"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ReversedDisableReplicationResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Start reverse replication.
//
// @param request - ReversedEnableReplicationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReversedEnableReplicationResponse
func (client *Client) ReversedEnableReplicationWithContext(ctx context.Context, request *ReversedEnableReplicationRequest, runtime *dara.RuntimeOptions) (_result *ReversedEnableReplicationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AppConsistentPointPolicy) {
		query["AppConsistentPointPolicy"] = request.AppConsistentPointPolicy
	}

	if !dara.IsNil(request.CrashConsistentPointPolicy) {
		query["CrashConsistentPointPolicy"] = request.CrashConsistentPointPolicy
	}

	if !dara.IsNil(request.RecoveryNetwork) {
		query["RecoveryNetwork"] = request.RecoveryNetwork
	}

	if !dara.IsNil(request.ReplicationComputeResource) {
		query["ReplicationComputeResource"] = request.ReplicationComputeResource
	}

	if !dara.IsNil(request.ReplicationDatastore) {
		query["ReplicationDatastore"] = request.ReplicationDatastore
	}

	if !dara.IsNil(request.ReplicationDns) {
		query["ReplicationDns"] = request.ReplicationDns
	}

	if !dara.IsNil(request.ReplicationGateway) {
		query["ReplicationGateway"] = request.ReplicationGateway
	}

	if !dara.IsNil(request.ReplicationInfrastructureId) {
		query["ReplicationInfrastructureId"] = request.ReplicationInfrastructureId
	}

	if !dara.IsNil(request.ReplicationIpAddress) {
		query["ReplicationIpAddress"] = request.ReplicationIpAddress
	}

	if !dara.IsNil(request.ReplicationLocation) {
		query["ReplicationLocation"] = request.ReplicationLocation
	}

	if !dara.IsNil(request.ReplicationNetMask) {
		query["ReplicationNetMask"] = request.ReplicationNetMask
	}

	if !dara.IsNil(request.ReplicationNetwork) {
		query["ReplicationNetwork"] = request.ReplicationNetwork
	}

	if !dara.IsNil(request.ReplicationUseDhcp) {
		query["ReplicationUseDhcp"] = request.ReplicationUseDhcp
	}

	if !dara.IsNil(request.ReplicationUseOriginalInstance) {
		query["ReplicationUseOriginalInstance"] = request.ReplicationUseOriginalInstance
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.ServerId) {
		query["ServerId"] = request.ServerId
	}

	if !dara.IsNil(request.ShadowInstanceType) {
		query["ShadowInstanceType"] = request.ShadowInstanceType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReversedEnableReplication"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ReversedEnableReplicationResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Reverse-registers a protected instance. This operation registers a protected instance that has completed a failover from the destination site back to the source site to prepare for reverse replication and failback.
//
// @param request - ReversedRegisterServerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ReversedRegisterServerResponse
func (client *Client) ReversedRegisterServerWithContext(ctx context.Context, request *ReversedRegisterServerRequest, runtime *dara.RuntimeOptions) (_result *ReversedRegisterServerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AgentVersion) {
		query["AgentVersion"] = request.AgentVersion
	}

	if !dara.IsNil(request.BootMode) {
		query["BootMode"] = request.BootMode
	}

	if !dara.IsNil(request.Cpu) {
		query["Cpu"] = request.Cpu
	}

	if !dara.IsNil(request.Disks) {
		query["Disks"] = request.Disks
	}

	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.Hostname) {
		query["Hostname"] = request.Hostname
	}

	if !dara.IsNil(request.IpAddress) {
		query["IpAddress"] = request.IpAddress
	}

	if !dara.IsNil(request.Memory) {
		query["Memory"] = request.Memory
	}

	if !dara.IsNil(request.OsDetail) {
		query["OsDetail"] = request.OsDetail
	}

	if !dara.IsNil(request.OsType) {
		query["OsType"] = request.OsType
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.ServerId) {
		query["ServerId"] = request.ServerId
	}

	if !dara.IsNil(request.UserUid) {
		query["UserUid"] = request.UserUid
	}

	if !dara.IsNil(request.Volumes) {
		query["Volumes"] = request.Volumes
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ReversedRegisterServer"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ReversedRegisterServerResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Cleans up the disaster recovery drills environment.
//
// @param request - TestCleanupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return TestCleanupResponse
func (client *Client) TestCleanupWithContext(ctx context.Context, request *TestCleanupRequest, runtime *dara.RuntimeOptions) (_result *TestCleanupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ServerId) {
		query["ServerId"] = request.ServerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("TestCleanup"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &TestCleanupResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a disaster recovery drill.
//
// @param request - TestFailoverRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return TestFailoverResponse
func (client *Client) TestFailoverWithContext(ctx context.Context, request *TestFailoverRequest, runtime *dara.RuntimeOptions) (_result *TestFailoverResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EipAddressId) {
		query["EipAddressId"] = request.EipAddressId
	}

	if !dara.IsNil(request.RecoveryCpu) {
		query["RecoveryCpu"] = request.RecoveryCpu
	}

	if !dara.IsNil(request.RecoveryEssdPerformanceLevel) {
		query["RecoveryEssdPerformanceLevel"] = request.RecoveryEssdPerformanceLevel
	}

	if !dara.IsNil(request.RecoveryInstanceName) {
		query["RecoveryInstanceName"] = request.RecoveryInstanceName
	}

	if !dara.IsNil(request.RecoveryInstanceType) {
		query["RecoveryInstanceType"] = request.RecoveryInstanceType
	}

	if !dara.IsNil(request.RecoveryIpAddress) {
		query["RecoveryIpAddress"] = request.RecoveryIpAddress
	}

	if !dara.IsNil(request.RecoveryMemory) {
		query["RecoveryMemory"] = request.RecoveryMemory
	}

	if !dara.IsNil(request.RecoveryNetwork) {
		query["RecoveryNetwork"] = request.RecoveryNetwork
	}

	if !dara.IsNil(request.RecoveryPointId) {
		query["RecoveryPointId"] = request.RecoveryPointId
	}

	if !dara.IsNil(request.RecoveryPointTime) {
		query["RecoveryPointTime"] = request.RecoveryPointTime
	}

	if !dara.IsNil(request.RecoveryPostScriptContent) {
		query["RecoveryPostScriptContent"] = request.RecoveryPostScriptContent
	}

	if !dara.IsNil(request.RecoveryPostScriptType) {
		query["RecoveryPostScriptType"] = request.RecoveryPostScriptType
	}

	if !dara.IsNil(request.RecoveryReserveIp) {
		query["RecoveryReserveIp"] = request.RecoveryReserveIp
	}

	if !dara.IsNil(request.RecoveryUseDhcp) {
		query["RecoveryUseDhcp"] = request.RecoveryUseDhcp
	}

	if !dara.IsNil(request.RecoveryUseEssd) {
		query["RecoveryUseEssd"] = request.RecoveryUseEssd
	}

	if !dara.IsNil(request.RecoveryUseSsd) {
		query["RecoveryUseSsd"] = request.RecoveryUseSsd
	}

	if !dara.IsNil(request.SecurityToken) {
		query["SecurityToken"] = request.SecurityToken
	}

	if !dara.IsNil(request.ServerId) {
		query["ServerId"] = request.ServerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("TestFailover"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &TestFailoverResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Reverse register the instance that completed failover. This operation registers the instance from the destination site back to the source site to prepare the system for reverse replication and failback.
//
// @param request - TriggerReversedRegisterRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return TriggerReversedRegisterResponse
func (client *Client) TriggerReversedRegisterWithContext(ctx context.Context, request *TriggerReversedRegisterRequest, runtime *dara.RuntimeOptions) (_result *TriggerReversedRegisterResponse, _err error) {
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

	if !dara.IsNil(request.ServerId) {
		query["ServerId"] = request.ServerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("TriggerReversedRegister"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &TriggerReversedRegisterResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Removes a protected server from the backup service.
//
// @param request - UnregisterServerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UnregisterServerResponse
func (client *Client) UnregisterServerWithContext(ctx context.Context, request *UnregisterServerRequest, runtime *dara.RuntimeOptions) (_result *UnregisterServerResponse, _err error) {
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

	if !dara.IsNil(request.ServerId) {
		query["ServerId"] = request.ServerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UnregisterServer"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UnregisterServerResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the site pair information.
//
// @param request - UpdateDrSitePairRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDrSitePairResponse
func (client *Client) UpdateDrSitePairWithContext(ctx context.Context, request *UpdateDrSitePairRequest, runtime *dara.RuntimeOptions) (_result *UpdateDrSitePairResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.PrimarySiteName) {
		body["PrimarySiteName"] = request.PrimarySiteName
	}

	if !dara.IsNil(request.SecondarySiteName) {
		body["SecondarySiteName"] = request.SecondarySiteName
	}

	if !dara.IsNil(request.SitePairId) {
		body["SitePairId"] = request.SitePairId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDrSitePair"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDrSitePairResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a network mapping.
//
// @param request - UpdateNetworkMappingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateNetworkMappingResponse
func (client *Client) UpdateNetworkMappingWithContext(ctx context.Context, request *UpdateNetworkMappingRequest, runtime *dara.RuntimeOptions) (_result *UpdateNetworkMappingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DrInfrastructureId) {
		body["DrInfrastructureId"] = request.DrInfrastructureId
	}

	if !dara.IsNil(request.NetworkMappingId) {
		body["NetworkMappingId"] = request.NetworkMappingId
	}

	if !dara.IsNil(request.PrimaryNetworkId) {
		body["PrimaryNetworkId"] = request.PrimaryNetworkId
	}

	if !dara.IsNil(request.ProductInfrastructureId) {
		body["ProductInfrastructureId"] = request.ProductInfrastructureId
	}

	if !dara.IsNil(request.SecondaryNetworkId) {
		body["SecondaryNetworkId"] = request.SecondaryNetworkId
	}

	if !dara.IsNil(request.SitePairId) {
		body["SitePairId"] = request.SitePairId
	}

	if !dara.IsNil(request.SiteScopeType) {
		body["SiteScopeType"] = request.SiteScopeType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateNetworkMapping"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateNetworkMappingResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the information of a protection group.
//
// @param request - UpdateProtectionGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateProtectionGroupResponse
func (client *Client) UpdateProtectionGroupWithContext(ctx context.Context, request *UpdateProtectionGroupRequest, runtime *dara.RuntimeOptions) (_result *UpdateProtectionGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DrStorageSetId) {
		body["DrStorageSetId"] = request.DrStorageSetId
	}

	if !dara.IsNil(request.GroupId) {
		body["GroupId"] = request.GroupId
	}

	if !dara.IsNil(request.Name) {
		body["Name"] = request.Name
	}

	if !dara.IsNil(request.ProductStorageSetId) {
		body["ProductStorageSetId"] = request.ProductStorageSetId
	}

	if !dara.IsNil(request.ReplicaBandwidth) {
		body["ReplicaBandwidth"] = request.ReplicaBandwidth
	}

	if !dara.IsNil(request.Rpo) {
		body["Rpo"] = request.Rpo
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateProtectionGroup"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateProtectionGroupResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the content of a recovery plan.
//
// @param request - UpdateRecoveryPlanRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateRecoveryPlanResponse
func (client *Client) UpdateRecoveryPlanWithContext(ctx context.Context, request *UpdateRecoveryPlanRequest, runtime *dara.RuntimeOptions) (_result *UpdateRecoveryPlanResponse, _err error) {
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

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.RecoveryPlanId) {
		query["RecoveryPlanId"] = request.RecoveryPlanId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateRecoveryPlan"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateRecoveryPlanResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the security group mapping.
//
// @param request - UpdateSecurityGroupMappingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateSecurityGroupMappingResponse
func (client *Client) UpdateSecurityGroupMappingWithContext(ctx context.Context, request *UpdateSecurityGroupMappingRequest, runtime *dara.RuntimeOptions) (_result *UpdateSecurityGroupMappingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AutoCreateSecurityGroup) {
		body["AutoCreateSecurityGroup"] = request.AutoCreateSecurityGroup
	}

	if !dara.IsNil(request.AutoSyncRule) {
		body["AutoSyncRule"] = request.AutoSyncRule
	}

	if !dara.IsNil(request.CreateSecurityGroupName) {
		body["CreateSecurityGroupName"] = request.CreateSecurityGroupName
	}

	if !dara.IsNil(request.DrInfrastructureId) {
		body["DrInfrastructureId"] = request.DrInfrastructureId
	}

	if !dara.IsNil(request.PrimarySecurityGroupId) {
		body["PrimarySecurityGroupId"] = request.PrimarySecurityGroupId
	}

	if !dara.IsNil(request.ProductInfrastructureId) {
		body["ProductInfrastructureId"] = request.ProductInfrastructureId
	}

	if !dara.IsNil(request.SecondarySecurityGroupId) {
		body["SecondarySecurityGroupId"] = request.SecondarySecurityGroupId
	}

	if !dara.IsNil(request.SecurityGroupMappingId) {
		body["SecurityGroupMappingId"] = request.SecurityGroupMappingId
	}

	if !dara.IsNil(request.SitePairId) {
		body["SitePairId"] = request.SitePairId
	}

	if !dara.IsNil(request.SiteScopeType) {
		body["SiteScopeType"] = request.SiteScopeType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateSecurityGroupMapping"),
		Version:     dara.String("2017-09-25"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateSecurityGroupMappingResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}
