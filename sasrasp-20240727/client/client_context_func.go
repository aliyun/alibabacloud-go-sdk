// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"context"
	openapiutil "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	"github.com/alibabacloud-go/tea/dara"
)

// Summary:
//
// Retrieves attack prevention counts.
//
// @param request - DescribeAttackProtectionCountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAttackProtectionCountResponse
func (client *Client) DescribeAttackProtectionCountWithContext(ctx context.Context, request *DescribeAttackProtectionCountRequest, runtime *dara.RuntimeOptions) (_result *DescribeAttackProtectionCountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AgentType) {
		query["AgentType"] = request.AgentType
	}

	if !dara.IsNil(request.EndTimestamp) {
		query["EndTimestamp"] = request.EndTimestamp
	}

	if !dara.IsNil(request.StartTimestamp) {
		query["StartTimestamp"] = request.StartTimestamp
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAttackProtectionCount"),
		Version:     dara.String("2024-07-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAttackProtectionCountResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of attack information on the attack alert page.
//
// @param request - DescribeAttacksRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAttacksResponse
func (client *Client) DescribeAttacksWithContext(ctx context.Context, request *DescribeAttacksRequest, runtime *dara.RuntimeOptions) (_result *DescribeAttacksResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AgentType) {
		query["AgentType"] = request.AgentType
	}

	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.AttackHostId) {
		query["AttackHostId"] = request.AttackHostId
	}

	if !dara.IsNil(request.AttackType) {
		query["AttackType"] = request.AttackType
	}

	if !dara.IsNil(request.AttackUrl) {
		query["AttackUrl"] = request.AttackUrl
	}

	if !dara.IsNil(request.EndTimestamp) {
		query["EndTimestamp"] = request.EndTimestamp
	}

	if !dara.IsNil(request.HandleStatus) {
		query["HandleStatus"] = request.HandleStatus
	}

	if !dara.IsNil(request.HandlerType) {
		query["HandlerType"] = request.HandlerType
	}

	if !dara.IsNil(request.Hostname) {
		query["Hostname"] = request.Hostname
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

	if !dara.IsNil(request.Pid) {
		query["Pid"] = request.Pid
	}

	if !dara.IsNil(request.RaspType) {
		query["RaspType"] = request.RaspType
	}

	if !dara.IsNil(request.Region) {
		query["Region"] = request.Region
	}

	if !dara.IsNil(request.Remote) {
		query["Remote"] = request.Remote
	}

	if !dara.IsNil(request.Severity) {
		query["Severity"] = request.Severity
	}

	if !dara.IsNil(request.StartTimestamp) {
		query["StartTimestamp"] = request.StartTimestamp
	}

	if !dara.IsNil(request.UnionId) {
		query["UnionId"] = request.UnionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAttacks"),
		Version:     dara.String("2024-07-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAttacksResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the Runtime Application Self-Protection (RASP) accessed state of pods in a Serverless App DPI engine (SAE) application based on a list of pod IDs.
//
// @param request - DescribeSaeMsgByPodListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSaeMsgByPodListResponse
func (client *Client) DescribeSaeMsgByPodListWithContext(ctx context.Context, request *DescribeSaeMsgByPodListRequest, runtime *dara.RuntimeOptions) (_result *DescribeSaeMsgByPodListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PodIdList) {
		query["PodIdList"] = request.PodIdList
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSaeMsgByPodList"),
		Version:     dara.String("2024-07-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSaeMsgByPodListResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the application group information of SAS RASP.
//
// @param request - DescribeSasApplicationsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSasApplicationsResponse
func (client *Client) DescribeSasApplicationsWithContext(ctx context.Context, request *DescribeSasApplicationsRequest, runtime *dara.RuntimeOptions) (_result *DescribeSasApplicationsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationName) {
		query["ApplicationName"] = request.ApplicationName
	}

	if !dara.IsNil(request.ExcludeHasIpTask) {
		query["ExcludeHasIpTask"] = request.ExcludeHasIpTask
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

	if !dara.IsNil(request.ProtectionMode) {
		query["ProtectionMode"] = request.ProtectionMode
	}

	if !dara.IsNil(request.ProtectionSwitch) {
		query["ProtectionSwitch"] = request.ProtectionSwitch
	}

	if !dara.IsNil(request.RaspType) {
		query["RaspType"] = request.RaspType
	}

	if !dara.IsNil(request.SortField) {
		query["SortField"] = request.SortField
	}

	if !dara.IsNil(request.SortOrder) {
		query["SortOrder"] = request.SortOrder
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSasApplications"),
		Version:     dara.String("2024-07-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSasApplicationsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the RASP probe access records for a specified application by paging.
//
// @param request - DescribeSasAttachRecordsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSasAttachRecordsResponse
func (client *Client) DescribeSasAttachRecordsWithContext(ctx context.Context, request *DescribeSasAttachRecordsRequest, runtime *dara.RuntimeOptions) (_result *DescribeSasAttachRecordsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.AttachRegionId) {
		query["AttachRegionId"] = request.AttachRegionId
	}

	if !dara.IsNil(request.AttachState) {
		query["AttachState"] = request.AttachState
	}

	if !dara.IsNil(request.AttachSwitch) {
		query["AttachSwitch"] = request.AttachSwitch
	}

	if !dara.IsNil(request.EcsUuID) {
		query["EcsUuID"] = request.EcsUuID
	}

	if !dara.IsNil(request.HostIdList) {
		query["HostIdList"] = request.HostIdList
	}

	if !dara.IsNil(request.InstallState) {
		query["InstallState"] = request.InstallState
	}

	if !dara.IsNil(request.InstanceName) {
		query["InstanceName"] = request.InstanceName
	}

	if !dara.IsNil(request.InternetIp) {
		query["InternetIp"] = request.InternetIp
	}

	if !dara.IsNil(request.IntranetIp) {
		query["IntranetIp"] = request.IntranetIp
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SaeAppId) {
		query["SaeAppId"] = request.SaeAppId
	}

	if !dara.IsNil(request.VendorName) {
		query["VendorName"] = request.VendorName
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSasAttachRecords"),
		Version:     dara.String("2024-07-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSasAttachRecordsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paging query to retrieve the runtime application self-protection (RASP) onboarding details of a specified ECS asset.
//
// @param request - DescribeSasEcsAttachMsgRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSasEcsAttachMsgResponse
func (client *Client) DescribeSasEcsAttachMsgWithContext(ctx context.Context, request *DescribeSasEcsAttachMsgRequest, runtime *dara.RuntimeOptions) (_result *DescribeSasEcsAttachMsgResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EcsUuID) {
		query["EcsUuID"] = request.EcsUuID
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSasEcsAttachMsg"),
		Version:     dara.String("2024-07-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSasEcsAttachMsgResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries application protection instances and their associated applications, hosts, and RASP agent information by paging.
//
// @param request - DescribeSasInstancesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSasInstancesResponse
func (client *Client) DescribeSasInstancesWithContext(ctx context.Context, request *DescribeSasInstancesRequest, runtime *dara.RuntimeOptions) (_result *DescribeSasInstancesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccessMethod) {
		query["AccessMethod"] = request.AccessMethod
	}

	if !dara.IsNil(request.AgentVersion) {
		query["AgentVersion"] = request.AgentVersion
	}

	if !dara.IsNil(request.ApplicationId) {
		query["ApplicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.CircuitSwitch) {
		query["CircuitSwitch"] = request.CircuitSwitch
	}

	if !dara.IsNil(request.HostIdList) {
		query["HostIdList"] = request.HostIdList
	}

	if !dara.IsNil(request.HostName) {
		query["HostName"] = request.HostName
	}

	if !dara.IsNil(request.Hostname) {
		query["Hostname"] = request.Hostname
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

	if !dara.IsNil(request.RaspType) {
		query["RaspType"] = request.RaspType
	}

	if !dara.IsNil(request.SaleValidity) {
		query["SaleValidity"] = request.SaleValidity
	}

	if !dara.IsNil(request.State) {
		query["State"] = request.State
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSasInstances"),
		Version:     dara.String("2024-07-27"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSasInstancesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}
