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
	client.ProductId = dara.String("nis")
	gatewayClient, _err := gatewayclient.NewClient()
	if _err != nil {
		return _err
	}

	client.Spi = gatewayClient
	client.EndpointRule = dara.String("regional")
	client.EndpointMap = map[string]*string{
		"cn-shanghai":    dara.String("nis.aliyuncs.com"),
		"ap-southeast-1": dara.String("nis-intl.aliyuncs.com"),
	}
	_err = client.CheckConfig(config)
	if _err != nil {
		return _err
	}
	client.Endpoint, _err = client.GetEndpoint(dara.String("nis"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// 将已有数据源关联到指定流量分析器，返回新建映射的 ID、名称和分析器 ID。
//
// Description:
//
// 调用本接口，将已有数据源关联到指定流量分析器。
//
// 调用前请确保：
//
// - 流量分析器存在、属于当前调用账号，且处于允许添加数据源的状态。
//
// - 数据源存在，类型、地域、版本和状态满足接入要求。
//
// - 数据源的聚合间隔不大于流量分析器配置中的最小统计间隔。
//
// - 数据源尚未建立映射。同一数据源不能重复关联，也不能同时关联到多个流量分析器。
//
// 类型相关限制：
//
// - `TrFlowlog`：流日志版本需要不低于 3，分析器不能仅配置一元组分析。
//
// - `CbwpMetric`：分析器需要包含一元组分析配置。
//
// 接口返回成功表示映射已创建，不能据此判断分析结果已产生。请调用 `ListNisTrafficAnalyzerDataMappings` 核对映射。
//
// 如需预检查，将 `DryRun` 设置为 `true`。收到 `DryRunOperation` 表示预检查通过，本次未创建映射；实际创建时再提交 `DryRun=false` 的请求。若返回 `DuplicatedParam.DataSourceId`，请先查询已有映射，避免重复添加。
//
// @param request - AddNisTrafficAnalyzerDataMappingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddNisTrafficAnalyzerDataMappingResponse
func (client *Client) AddNisTrafficAnalyzerDataMappingWithOptions(request *AddNisTrafficAnalyzerDataMappingRequest, runtime *dara.RuntimeOptions) (_result *AddNisTrafficAnalyzerDataMappingResponse, _err error) {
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

	if !dara.IsNil(request.DataSourceOwnerId) {
		query["DataSourceOwnerId"] = request.DataSourceOwnerId
	}

	if !dara.IsNil(request.DataSourceRegionId) {
		query["DataSourceRegionId"] = request.DataSourceRegionId
	}

	if !dara.IsNil(request.DataSourceType) {
		query["DataSourceType"] = request.DataSourceType
	}

	if !dara.IsNil(request.DryRun) {
		query["DryRun"] = request.DryRun
	}

	if !dara.IsNil(request.MappingName) {
		query["MappingName"] = request.MappingName
	}

	if !dara.IsNil(request.TrafficAnalyzerId) {
		query["TrafficAnalyzerId"] = request.TrafficAnalyzerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddNisTrafficAnalyzerDataMapping"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddNisTrafficAnalyzerDataMappingResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 将已有数据源关联到指定流量分析器，返回新建映射的 ID、名称和分析器 ID。
//
// Description:
//
// 调用本接口，将已有数据源关联到指定流量分析器。
//
// 调用前请确保：
//
// - 流量分析器存在、属于当前调用账号，且处于允许添加数据源的状态。
//
// - 数据源存在，类型、地域、版本和状态满足接入要求。
//
// - 数据源的聚合间隔不大于流量分析器配置中的最小统计间隔。
//
// - 数据源尚未建立映射。同一数据源不能重复关联，也不能同时关联到多个流量分析器。
//
// 类型相关限制：
//
// - `TrFlowlog`：流日志版本需要不低于 3，分析器不能仅配置一元组分析。
//
// - `CbwpMetric`：分析器需要包含一元组分析配置。
//
// 接口返回成功表示映射已创建，不能据此判断分析结果已产生。请调用 `ListNisTrafficAnalyzerDataMappings` 核对映射。
//
// 如需预检查，将 `DryRun` 设置为 `true`。收到 `DryRunOperation` 表示预检查通过，本次未创建映射；实际创建时再提交 `DryRun=false` 的请求。若返回 `DuplicatedParam.DataSourceId`，请先查询已有映射，避免重复添加。
//
// @param request - AddNisTrafficAnalyzerDataMappingRequest
//
// @return AddNisTrafficAnalyzerDataMappingResponse
func (client *Client) AddNisTrafficAnalyzerDataMapping(request *AddNisTrafficAnalyzerDataMappingRequest) (_result *AddNisTrafficAnalyzerDataMappingResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddNisTrafficAnalyzerDataMappingResponse{}
	_body, _err := client.AddNisTrafficAnalyzerDataMappingWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Initiates a network reachability analysis task.
//
// Description:
//
// This operation initiates a reachability analysis task directly based on the specified source and destination information without creating a network analysis path. The analysis results are not recorded in the system. To retain the network path or reachability analysis task results in Network Intelligence Service (NIS), use the **CreateNetworkReachableAnalysis*	- operation.
//
// @param request - CreateAndAnalyzeNetworkPathRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAndAnalyzeNetworkPathResponse
func (client *Client) CreateAndAnalyzeNetworkPathWithOptions(request *CreateAndAnalyzeNetworkPathRequest, runtime *dara.RuntimeOptions) (_result *CreateAndAnalyzeNetworkPathResponse, _err error) {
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
		Action:      dara.String("CreateAndAnalyzeNetworkPath"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAndAnalyzeNetworkPathResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Initiates a network reachability analysis task.
//
// Description:
//
// This operation initiates a reachability analysis task directly based on the specified source and destination information without creating a network analysis path. The analysis results are not recorded in the system. To retain the network path or reachability analysis task results in Network Intelligence Service (NIS), use the **CreateNetworkReachableAnalysis*	- operation.
//
// @param request - CreateAndAnalyzeNetworkPathRequest
//
// @return CreateAndAnalyzeNetworkPathResponse
func (client *Client) CreateAndAnalyzeNetworkPath(request *CreateAndAnalyzeNetworkPathRequest) (_result *CreateAndAnalyzeNetworkPathResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateAndAnalyzeNetworkPathResponse{}
	_body, _err := client.CreateAndAnalyzeNetworkPathWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a network analysis path for reachability analysis of cloud network paths.
//
// Description:
//
// - The **CreateNetworkPath*	- operation supports path creation across various networking scenarios and between multiple resources. After a path is created, its parameters are saved for repeated analysis.
//
// - A single Alibaba Cloud account supports a maximum of 100 paths.
//
// @param request - CreateNetworkPathRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateNetworkPathResponse
func (client *Client) CreateNetworkPathWithOptions(request *CreateNetworkPathRequest, runtime *dara.RuntimeOptions) (_result *CreateNetworkPathResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.NetworkPathDescription) {
		query["NetworkPathDescription"] = request.NetworkPathDescription
	}

	if !dara.IsNil(request.NetworkPathName) {
		query["NetworkPathName"] = request.NetworkPathName
	}

	if !dara.IsNil(request.Protocol) {
		query["Protocol"] = request.Protocol
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.SourceAliUid) {
		query["SourceAliUid"] = request.SourceAliUid
	}

	if !dara.IsNil(request.SourceId) {
		query["SourceId"] = request.SourceId
	}

	if !dara.IsNil(request.SourceIpAddress) {
		query["SourceIpAddress"] = request.SourceIpAddress
	}

	if !dara.IsNil(request.SourcePort) {
		query["SourcePort"] = request.SourcePort
	}

	if !dara.IsNil(request.SourceType) {
		query["SourceType"] = request.SourceType
	}

	if !dara.IsNil(request.Tag) {
		query["Tag"] = request.Tag
	}

	if !dara.IsNil(request.TargetAliUid) {
		query["TargetAliUid"] = request.TargetAliUid
	}

	if !dara.IsNil(request.TargetId) {
		query["TargetId"] = request.TargetId
	}

	if !dara.IsNil(request.TargetIpAddress) {
		query["TargetIpAddress"] = request.TargetIpAddress
	}

	if !dara.IsNil(request.TargetPort) {
		query["TargetPort"] = request.TargetPort
	}

	if !dara.IsNil(request.TargetType) {
		query["TargetType"] = request.TargetType
	}

	if !dara.IsNil(request.UseMultiAccount) {
		query["UseMultiAccount"] = request.UseMultiAccount
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateNetworkPath"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateNetworkPathResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a network analysis path for reachability analysis of cloud network paths.
//
// Description:
//
// - The **CreateNetworkPath*	- operation supports path creation across various networking scenarios and between multiple resources. After a path is created, its parameters are saved for repeated analysis.
//
// - A single Alibaba Cloud account supports a maximum of 100 paths.
//
// @param request - CreateNetworkPathRequest
//
// @return CreateNetworkPathResponse
func (client *Client) CreateNetworkPath(request *CreateNetworkPathRequest) (_result *CreateNetworkPathResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateNetworkPathResponse{}
	_body, _err := client.CreateNetworkPathWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a network reachability analysis task.
//
// Description:
//
// - The **CreateNetworkReachableAnalysis*	- operation creates a reachability analysis task for the network path returned by the **CreateNetworkPath*	- operation and records the analysis results.
//
//   - The **CreateNetworkReachableAnalysis*	- operation supports multiple analyses on the same network path.
//
//   - An Alibaba Cloud account can create up to 1,000 reachability analysis records.
//
// @param request - CreateNetworkReachableAnalysisRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateNetworkReachableAnalysisResponse
func (client *Client) CreateNetworkReachableAnalysisWithOptions(request *CreateNetworkReachableAnalysisRequest, runtime *dara.RuntimeOptions) (_result *CreateNetworkReachableAnalysisResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.NetworkPathId) {
		query["NetworkPathId"] = request.NetworkPathId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Tag) {
		query["Tag"] = request.Tag
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateNetworkReachableAnalysis"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateNetworkReachableAnalysisResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a network reachability analysis task.
//
// Description:
//
// - The **CreateNetworkReachableAnalysis*	- operation creates a reachability analysis task for the network path returned by the **CreateNetworkPath*	- operation and records the analysis results.
//
//   - The **CreateNetworkReachableAnalysis*	- operation supports multiple analyses on the same network path.
//
//   - An Alibaba Cloud account can create up to 1,000 reachability analysis records.
//
// @param request - CreateNetworkReachableAnalysisRequest
//
// @return CreateNetworkReachableAnalysisResponse
func (client *Client) CreateNetworkReachableAnalysis(request *CreateNetworkReachableAnalysisRequest) (_result *CreateNetworkReachableAnalysisResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateNetworkReachableAnalysisResponse{}
	_body, _err := client.CreateNetworkReachableAnalysisWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a network analysis path.
//
// @param tmpReq - DeleteNetworkPathRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteNetworkPathResponse
func (client *Client) DeleteNetworkPathWithOptions(tmpReq *DeleteNetworkPathRequest, runtime *dara.RuntimeOptions) (_result *DeleteNetworkPathResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DeleteNetworkPathShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.NetworkPathIds) {
		request.NetworkPathIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.NetworkPathIds, dara.String("NetworkPathIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.NetworkPathIdsShrink) {
		query["NetworkPathIds"] = request.NetworkPathIdsShrink
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteNetworkPath"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteNetworkPathResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a network analysis path.
//
// @param request - DeleteNetworkPathRequest
//
// @return DeleteNetworkPathResponse
func (client *Client) DeleteNetworkPath(request *DeleteNetworkPathRequest) (_result *DeleteNetworkPathResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteNetworkPathResponse{}
	_body, _err := client.DeleteNetworkPathWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a network reachability analysis task.
//
// @param tmpReq - DeleteNetworkReachableAnalysisRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteNetworkReachableAnalysisResponse
func (client *Client) DeleteNetworkReachableAnalysisWithOptions(tmpReq *DeleteNetworkReachableAnalysisRequest, runtime *dara.RuntimeOptions) (_result *DeleteNetworkReachableAnalysisResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DeleteNetworkReachableAnalysisShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.NetworkReachableAnalysisIds) {
		request.NetworkReachableAnalysisIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.NetworkReachableAnalysisIds, dara.String("NetworkReachableAnalysisIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.NetworkReachableAnalysisIdsShrink) {
		query["NetworkReachableAnalysisIds"] = request.NetworkReachableAnalysisIdsShrink
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteNetworkReachableAnalysis"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteNetworkReachableAnalysisResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a network reachability analysis task.
//
// @param request - DeleteNetworkReachableAnalysisRequest
//
// @return DeleteNetworkReachableAnalysisResponse
func (client *Client) DeleteNetworkReachableAnalysis(request *DeleteNetworkReachableAnalysisRequest) (_result *DeleteNetworkReachableAnalysisResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteNetworkReachableAnalysisResponse{}
	_body, _err := client.DeleteNetworkReachableAnalysisWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an inspection report.
//
// @param request - DeleteNisInspectionReportRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteNisInspectionReportResponse
func (client *Client) DeleteNisInspectionReportWithOptions(request *DeleteNisInspectionReportRequest, runtime *dara.RuntimeOptions) (_result *DeleteNisInspectionReportResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InspectionReportId) {
		query["InspectionReportId"] = request.InspectionReportId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteNisInspectionReport"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteNisInspectionReportResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an inspection report.
//
// @param request - DeleteNisInspectionReportRequest
//
// @return DeleteNisInspectionReportResponse
func (client *Client) DeleteNisInspectionReport(request *DeleteNisInspectionReportRequest) (_result *DeleteNisInspectionReportResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteNisInspectionReportResponse{}
	_body, _err := client.DeleteNisInspectionReportWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an inspection task.
//
// @param request - DeleteNisInspectionTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteNisInspectionTaskResponse
func (client *Client) DeleteNisInspectionTaskWithOptions(request *DeleteNisInspectionTaskRequest, runtime *dara.RuntimeOptions) (_result *DeleteNisInspectionTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InspectionTaskId) {
		query["InspectionTaskId"] = request.InspectionTaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteNisInspectionTask"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteNisInspectionTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an inspection task.
//
// @param request - DeleteNisInspectionTaskRequest
//
// @return DeleteNisInspectionTaskResponse
func (client *Client) DeleteNisInspectionTask(request *DeleteNisInspectionTaskRequest) (_result *DeleteNisInspectionTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteNisInspectionTaskResponse{}
	_body, _err := client.DeleteNisInspectionTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of instances with exceptions in an inspection report.
//
// @param request - DescribeNisInspectionRecommendationResourcesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeNisInspectionRecommendationResourcesResponse
func (client *Client) DescribeNisInspectionRecommendationResourcesWithOptions(request *DescribeNisInspectionRecommendationResourcesRequest, runtime *dara.RuntimeOptions) (_result *DescribeNisInspectionRecommendationResourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InspectionReportId) {
		query["InspectionReportId"] = request.InspectionReportId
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

	if !dara.IsNil(request.RecommendationCode) {
		query["RecommendationCode"] = request.RecommendationCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeNisInspectionRecommendationResources"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeNisInspectionRecommendationResourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of instances with exceptions in an inspection report.
//
// @param request - DescribeNisInspectionRecommendationResourcesRequest
//
// @return DescribeNisInspectionRecommendationResourcesResponse
func (client *Client) DescribeNisInspectionRecommendationResources(request *DescribeNisInspectionRecommendationResourcesRequest) (_result *DescribeNisInspectionRecommendationResourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeNisInspectionRecommendationResourcesResponse{}
	_body, _err := client.DescribeNisInspectionRecommendationResourcesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of check items in an inspection report.
//
// @param tmpReq - DescribeNisInspectionReportCheckItemsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeNisInspectionReportCheckItemsResponse
func (client *Client) DescribeNisInspectionReportCheckItemsWithOptions(tmpReq *DescribeNisInspectionReportCheckItemsRequest, runtime *dara.RuntimeOptions) (_result *DescribeNisInspectionReportCheckItemsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DescribeNisInspectionReportCheckItemsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ResourceType) {
		request.ResourceTypeShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ResourceType, dara.String("ResourceType"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.RiskLevel) {
		request.RiskLevelShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.RiskLevel, dara.String("RiskLevel"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CategoryCode) {
		query["CategoryCode"] = request.CategoryCode
	}

	if !dara.IsNil(request.InspectionReportId) {
		query["InspectionReportId"] = request.InspectionReportId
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

	if !dara.IsNil(request.ResourceTypeShrink) {
		query["ResourceType"] = request.ResourceTypeShrink
	}

	if !dara.IsNil(request.RiskLevelShrink) {
		query["RiskLevel"] = request.RiskLevelShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeNisInspectionReportCheckItems"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeNisInspectionReportCheckItemsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of check items in an inspection report.
//
// @param request - DescribeNisInspectionReportCheckItemsRequest
//
// @return DescribeNisInspectionReportCheckItemsResponse
func (client *Client) DescribeNisInspectionReportCheckItems(request *DescribeNisInspectionReportCheckItemsRequest) (_result *DescribeNisInspectionReportCheckItemsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeNisInspectionReportCheckItemsResponse{}
	_body, _err := client.DescribeNisInspectionReportCheckItemsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the status of an inspection report.
//
// @param request - DescribeNisInspectionReportStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeNisInspectionReportStatusResponse
func (client *Client) DescribeNisInspectionReportStatusWithOptions(request *DescribeNisInspectionReportStatusRequest, runtime *dara.RuntimeOptions) (_result *DescribeNisInspectionReportStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InspectionReportId) {
		query["InspectionReportId"] = request.InspectionReportId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeNisInspectionReportStatus"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeNisInspectionReportStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the status of an inspection report.
//
// @param request - DescribeNisInspectionReportStatusRequest
//
// @return DescribeNisInspectionReportStatusResponse
func (client *Client) DescribeNisInspectionReportStatus(request *DescribeNisInspectionReportStatusRequest) (_result *DescribeNisInspectionReportStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeNisInspectionReportStatusResponse{}
	_body, _err := client.DescribeNisInspectionReportStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the summary of an inspection report.
//
// @param request - DescribeNisInspectionReportSummaryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeNisInspectionReportSummaryResponse
func (client *Client) DescribeNisInspectionReportSummaryWithOptions(request *DescribeNisInspectionReportSummaryRequest, runtime *dara.RuntimeOptions) (_result *DescribeNisInspectionReportSummaryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InspectionReportId) {
		query["InspectionReportId"] = request.InspectionReportId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeNisInspectionReportSummary"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeNisInspectionReportSummaryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the summary of an inspection report.
//
// @param request - DescribeNisInspectionReportSummaryRequest
//
// @return DescribeNisInspectionReportSummaryResponse
func (client *Client) DescribeNisInspectionReportSummary(request *DescribeNisInspectionReportSummaryRequest) (_result *DescribeNisInspectionReportSummaryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeNisInspectionReportSummaryResponse{}
	_body, _err := client.DescribeNisInspectionReportSummaryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of an inspection task.
//
// @param request - DescribeNisInspectionTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeNisInspectionTaskResponse
func (client *Client) DescribeNisInspectionTaskWithOptions(request *DescribeNisInspectionTaskRequest, runtime *dara.RuntimeOptions) (_result *DescribeNisInspectionTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InspectionTaskId) {
		query["InspectionTaskId"] = request.InspectionTaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeNisInspectionTask"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeNisInspectionTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an inspection task.
//
// @param request - DescribeNisInspectionTaskRequest
//
// @return DescribeNisInspectionTaskResponse
func (client *Client) DescribeNisInspectionTask(request *DescribeNisInspectionTaskRequest) (_result *DescribeNisInspectionTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeNisInspectionTaskResponse{}
	_body, _err := client.DescribeNisInspectionTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the NIS traffic ranking analysis results.
//
// Description:
//
// [Make sure that you fully understand the billing methods and pricing of NIS Traffic Analysis before you call this operation.](https://www.alibabacloud.com/help/en/nis/product-overview/billing-method-new-version)
//
// Supported analysis scenarios:
//
// - All VPC flow log network traffic analysis
//
// - Public network VPC flow log network traffic analysis
//
// - All TR flow log network traffic analysis
//
// - Internet Shared Bandwidth metric analysis
//
// ## VPC flow logs - All VPC flow log query and analysis results
//
// ### Request parameters
//
// | Name                | Type    | Required | Description                                                                 | Example                                      | Valid values |
//
// |---------------------|---------|------|----------------------------------------------------------------------|---------------------------------------------|--------|
//
// | NisTrafficRankingId | string  | Yes   | The ID of the network traffic analysis result.                                               | task-6462a7b4c4a54b***	- |        |
//
// | NextToken           | string  | No   | The paging token. Set the value to the NextToken value returned from the previous API call.   | 2A07PfBPlzmmNi/75Qca9SK73UfY48/+WBiREjfVfXqMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | No   | The paging size. Valid values: 1 to 100. Default value: 20.                             | 20                                          |        |
//
// ### Response parameters
//
// | Name                | Type    | Description                                           | Example                                      | Valid values |
//
// |---------------------|---------|------------------------------------------------|---------------------------------------------|--------|
//
// | -                   | object  | The RPC response.                                    |                                             |        |
//
// | RequestId           | string  | The request ID.                                       | 4DAC4BE1-BEEA-5D84-BE06-E1B796F3B941        |        |
//
// | NisTrafficRankingId | string  | The ID of the network traffic analysis result.                           | task-7619ecb1db9148bab9f4                   |        |
//
// | Status              | string  | The running status of the node.                                 | Complete                                    |        |
//
// | NextToken           | string  | The paging token for the next query.                       | LoeJLhK0fsDqYoXkXieZUqB2vWnccJtVnsyKu9KxFFOMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | The paging size. Valid values: 1 to 100. Default value: 20.       | 20                                          |        |
//
// | TotalCount          | integer | The total number of returned entries.                               | 72                                          |        |
//
// | FlowRankingList     | array   | The list of network traffic analysis results.                         |                                             |        |
//
// #### FlowRankingList element structure
//
// | Name               | Type   | Description                                                                                       | Example             | Valid values   |
//
// |--------------------|--------|--------------------------------------------------------------------------------------------|--------------------|----------|
//
// | RegionId           | string | The region where the flow log resides.                                                                           | cn-hangzhou        |          |
//
// | VpcId              | string | The virtual private cloud (VPC) ID.                                                                        | vpc-m5ec6i0h5xss**	- |         |
//
// | VSwitchId          | string | The vSwitch ID.                                                                                | vsw-2zeekevlh***	- |          |
//
// | NetworkInterfaceId | string | The elastic network interface controller (NIC) ID.                                                                              | eni-8vbf2jxul**	- |          |
//
// | EcsId              | string | The ID of the management node ECS instance.                                                                     | i-uf6i1zi6yhq7h**	- |          |
//
// | TrafficPath        | string | The traffic path.                                                                                 | all                |          |
//
// | Direction          | string | The traffic direction based on Alibaba Cloud network resource instances. Valid values:
//
// ● in: inbound traffic.
//
// ● out: outbound traffic.             | in                 | -in / -out |
//
// | SourceIp           | string | The source IP address.
//
// ● This field is returned only when 2-tuple statistics are collected.                                           | 47.92.245.**	- |          |
//
// | SourcePort         | string | The source port.
//
// ● This field is returned only when 5-tuple statistics are collected.                                          | 5432               |          |
//
// | DestinationIp      | string | The destination IP address.
//
// ● This field is returned only when 2-tuple statistics are collected.                                         | 192.168.***.0      |          |
//
// | DestinationPort    | string | The destination port.
//
// ● This field is returned only when 5-tuple statistics are collected.                                        | 23                 |          |
//
// | Protocol           | string | The network protocol.
//
// ● This field is returned only when 5-tuple statistics are collected.                                          | TCP                |          |
//
// | Bytes              | number | The bandwidth.                                                                                     | 100                |          |
//
// | Packets            | number | The number of packets.                                                                                     | 100                |          |
//
// | RoundTripTime      | number | The TCP round-trip time (RTT).                                                                                  | 2                  |          |
//
// | BytesRate          | number | The traffic proportion.                                                                                 | 0.2                |          |
//
// ---
//
// ## VPC flow logs - Public network VPC flow log query and analysis results
//
// ### Request parameters
//
// | Name                | Type    | Required | Description                                                                 | Example                                      | Valid values |
//
// |---------------------|---------|------|----------------------------------------------------------------------|---------------------------------------------|--------|
//
// | NisTrafficRankingId | string  | Yes   | The ID of the network traffic analysis result.                                               | task-6462a7b4c4a54b***	- |        |
//
// | NextToken           | string  | No   | The paging token. Set the value to the NextToken value returned from the previous API call.   | 2A07PfBPlzmmNi/75Qca9SK73UfY48/+WBiREjfVfXqMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | No   | The paging size. Valid values: 1 to 100. Default value: 20.                             | 20                                          |        |
//
// ### Response parameters
//
// | Name                | Type    | Description                                           | Example                                      | Valid values |
//
// |---------------------|---------|------------------------------------------------|---------------------------------------------|--------|
//
// | -                   | object  | The RPC response.                                    |                                             |        |
//
// | RequestId           | string  | The request ID.                                       | 4DAC4BE1-BEEA-5D84-BE06-E1B796F3B941        |        |
//
// | NisTrafficRankingId | string  | The ID of the network traffic analysis result.                           | task-7619ecb1db9148bab9f4                   |        |
//
// | Status              | string  | The running status of the node.                                 | Complete                                    |        |
//
// | NextToken           | string  | The paging token for the next query.                       | LoeJLhK0fsDqYoXkXieZUqB2vWnccJtVnsyKu9KxFFOMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | The paging size. Valid values: 1 to 100. Default value: 20.       | 20                                          |        |
//
// | TotalCount          | integer | The total number of returned entries.                               | 72                                          |        |
//
// | FlowRankingList     | array   | The list of network traffic analysis results.                         |                                             |        |
//
// #### FlowRankingList element structure
//
// | Name               | Type   | Description                                                                                       | Example                 | Valid values   |
//
// |--------------------|--------|--------------------------------------------------------------------------------------------|------------------------|----------|
//
// | RegionId           | string | The region where the flow log resides.                                                                           | cn-hangzhou            |          |
//
// | VpcId              | string | The virtual private cloud (VPC) ID.                                                                        | vpc-m5ec6i0h5xss**	- |          |
//
// | VSwitchId          | string | The vSwitch ID.                                                                                | vsw-2zeekevlh***	- |          |
//
// | NetworkInterfaceId | string | The elastic network interface controller (NIC) ID.                                                                              | eni-8vbf2jxul**	- |          |
//
// | EcsId              | string | The ID of the management node ECS instance.                                                                     | i-uf6i1zi6yhq7h**	- |          |
//
// | TrafficPath        | string | The traffic path.                                                                                 | all                    |          |
//
// | Direction          | string | The traffic direction based on Alibaba Cloud network resource instances. Valid values:
//
// ● in: inbound traffic.
//
// ● out: outbound traffic.             | in                     | -in / -out |
//
// | SourceIp           | string | The source IP address.
//
// ● This field is returned only when 2-tuple statistics are collected.                                           | 47.92.245.**	- |          |
//
// | SourcePort         | string | The source port.
//
// ● This field is returned only when 5-tuple statistics are collected.                                          | 5432                   |          |
//
// | DestinationIp      | string | The destination IP address.
//
// ● This field is returned only when 2-tuple statistics are collected.                                         | 192.168.***.0          |          |
//
// | DestinationPort    | string | The destination port.
//
// ● This field is returned only when 5-tuple statistics are collected.                                        | 23                     |          |
//
// | Protocol           | string | The network protocol.
//
// ● This field is returned only when 5-tuple statistics are collected.                                          | TCP                    |          |
//
// | ClientCountry      | string | The country or region of the client.                                                                     | China                   |          |
//
// | ClientProvince     | string | The province of the client.                                                                           | Hong Kong SAR         |          |
//
// | ClientCity         | string | The city of the client.                                                                           | Kowloon                   |          |
//
// | ClientIsp          | string | The Internet service provider (ISP).                                                                           | Alibaba Cloud                 |          |
//
// | ClientAsn          | string | The autonomous system number (ASN).                                                                             | 45102                  |          |
//
// | Bytes              | number | The bandwidth.                                                                                     | 100                    |          |
//
// | Packets            | number | The number of packets.                                                                                     | 100                    |          |
//
// | RoundTripTime      | number | The TCP round-trip time (RTT).                                                                                  | 2                      |          |
//
// | BytesRate          | number | The traffic proportion.                                                                                 | 0.2                    |          |
//
// ---
//
// ## TR flow logs - TR cross-region scenario analysis results.
//
// ### Request parameters
//
// | Name                | Type    | Required | Description                                                                 | Example                                      | Valid values |
//
// |---------------------|---------|------|----------------------------------------------------------------------|---------------------------------------------|--------|
//
// | NisTrafficRankingId | string  | Yes   | The ID of the network traffic analysis result.                                               | task-6462a7b4c4a54b***	- |        |
//
// | NextToken           | string  | No   | The paging token. Set the value to the NextToken value returned from the previous API call.   | 2A07PfBPlzmmNi/75Qca9SK73UfY48/+WBiREjfVfXqMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | No   | The paging size. Valid values: 1 to 100. Default value: 20.                             | 20                                          |        |
//
// ### Response parameters
//
// | Name                | Type    | Description                                           | Example                                      | Valid values |
//
// |---------------------|---------|------------------------------------------------|---------------------------------------------|--------|
//
// | -                   | object  | The RPC response.                                    |                                             |        |
//
// | RequestId           | string  | The request ID.                                       | 4DAC4BE1-BEEA-5D84-BE06-E1B796F3B941        |        |
//
// | NisTrafficRankingId | string  | The ID of the network traffic analysis result.                           | task-7619ecb1db9148bab9f4                   |        |
//
// | Status              | string  | The running status of the node.                                 | Complete                                    |        |
//
// | NextToken           | string  | The paging token for the next query.                       | LoeJLhK0fsDqYoXkXieZUqB2vWnccJtVnsyKu9KxFFOMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | The paging size. Valid values: 1 to 100. Default value: 20.       | 20                                          |        |
//
// | TotalCount          | integer | The total number of returned entries.                               | 72                                          |        |
//
// | FlowRankingList     | array   | The list of network traffic analysis results.                         |                                             |        |
//
// #### FlowRankingList element structure
//
// | Name                      | Type   | Description                                                                                       | Example                  | Valid values   |
//
// |---------------------------|--------|--------------------------------------------------------------------------------------------|-------------------------|----------|
//
// | Direction                 | string | The traffic direction based on Alibaba Cloud network resource instances. Valid values:
//
// ● in: inbound traffic.
//
// ● out: outbound traffic.             | in                      | -in / -out |
//
// | SourceIp                  | string | The source IP address.
//
// ● This field is returned only when 2-tuple statistics are collected.                                           | 47.92.245.**	- |          |
//
// | SourcePort                | string | The source port.
//
// ● This field is returned only when 5-tuple statistics are collected.                                          | 5432                    |          |
//
// | DestinationIp             | string | The destination IP address.
//
// ● This field is returned only when 2-tuple statistics are collected.                                         | 192.168.***.0           |          |
//
// | DestinationPort           | string | The destination port.
//
// ● This field is returned only when 5-tuple statistics are collected.                                        | 23                      |          |
//
// | Protocol                  | string | The network protocol.
//
// ● This field is returned only when 5-tuple statistics are collected.                                          | TCP                     |          |
//
// | Dscp                      | string | The differentiated services code point (DSCP).                                                                           | 0                       |          |
//
// | DestinationRegionNo       | string | The destination region ID.                                                                            | cn-hangzhou             |          |
//
// | SourceRegionNo            | string | The source region ID.                                                                               | cn-hangzhou             |          |
//
// | TransitRouterAttachmentId | string | The network instance connection ID.                                                                          | tr-attach-bfde1cd4cj**	- |          |
//
// | TransitRouterId           | string | The forward router instance ID.                                                                        | tr-2zefvwy2fz3444**	- |          |
//
// | TransitRouterPairAttachmentId | string | The forward router peer connection instance ID.                                                              | tr-attach-okvj1cd4cjp**	- |         |
//
// | Bytes                     | number | The bandwidth.                                                                                     | 100                     |          |
//
// | Packets                   | number | The number of packets.                                                                                     | 100                     |          |
//
// | BytesRate                 | number | The traffic proportion.                                                                                 | 0.2                     |          |
//
// | PacketsLostNoRoute        | number | The packet loss due to no routing.                                                                             | 2                       |          |
//
// | PacketsLostBlackhole      | number | The packet loss due to blackhole routing.                                                                           | 4                       |          |
//
// | PacketsLostTTLExpired     | number | The packet loss due to TTL timeout.                                                                           | 7                       |          |
//
// ---
//
// ## TR flow logs - VPC connection traffic scenario analysis results.
//
// ### Request parameters
//
// | Name                | Type    | Required | Description                                                                 | Example                                      | Valid values |
//
// |---------------------|---------|------|----------------------------------------------------------------------|---------------------------------------------|--------|
//
// | NisTrafficRankingId | string  | Yes   | The ID of the network traffic analysis result.                                               | task-6462a7b4c4a54b***	- |        |
//
// | NextToken           | string  | No   | The paging token. Set the value to the NextToken value returned from the previous API call.   | 2A07PfBPlzmmNi/75Qca9SK73UfY48/+WBiREjfVfXqMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | No   | The paging size. Valid values: 1 to 100. Default value: 20.                             | 20                                          |        |
//
// ### Response parameters
//
// | Name                | Type    | Description                                           | Example                                      | Valid values |
//
// |---------------------|---------|------------------------------------------------|---------------------------------------------|--------|
//
// | -                   | object  | The RPC response.                                    |                                             |        |
//
// | RequestId           | string  | The request ID.                                       | 4DAC4BE1-BEEA-5D84-BE06-E1B796F3B941        |        |
//
// | NisTrafficRankingId | string  | The ID of the network traffic analysis result.                           | task-7619ecb1db9148bab9f4                   |        |
//
// | Status              | string  | The running status of the node.                                 | Complete                                    |        |
//
// | NextToken           | string  | The paging token for the next query.                       | LoeJLhK0fsDqYoXkXieZUqB2vWnccJtVnsyKu9KxFFOMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | The paging size. Valid values: 1 to 100. Default value: 20.       | 20                                          |        |
//
// | TotalCount          | integer | The total number of returned entries.                               | 72                                          |        |
//
// | FlowRankingList     | array   | The list of network traffic analysis results.                         |                                             |        |
//
// #### FlowRankingList element structure
//
// | Name                                   | Type   | Description                                                                                       | Example value                          | Enum values   |
//
// |----------------------------------------|--------|--------------------------------------------------------------------------------------------|---------------------------------|----------|
//
// | Direction                              | string | The traffic direction based on the Alibaba Cloud network resource instance. Valid values:
//
// ● in: inbound traffic.
//
// ● out: outbound traffic.             | in                              | -in / -out |
//
// | SourceIp                               | string | The source IP address.
//
// ● This field is returned only when 2-tuple statistics are collected.                                           | 47.92.245.**	- |          |
//
// | SourcePort                             | string | The source port.
//
// ● This field is returned only when 5-tuple statistics are collected.                                          | 5432                            |          |
//
// | DestinationIp                          | string | The destination IP address.
//
// ● This field is returned only when 2-tuple statistics are collected.                                         | 192.168.***.0                   |          |
//
// | DestinationPort                        | string | The destination port.
//
// ● This field is returned only when 5-tuple statistics are collected.                                        | 23                              |          |
//
// | Protocol                               | string | The network protocol.
//
// ● This field is returned only when 5-tuple statistics are collected.                                          | TCP                             |          |
//
// | Dscp                                   | string | The differentiated services code point.                                                                           | 0                               |          |
//
// | DestinationRegionNo                    | string | The destination region ID.                                                                            | cn-hangzhou                     |          |
//
// | SourceRegionNo                         | string | The source region ID.                                                                               | cn-hangzhou                     |          |
//
// | TransitRouterAttachmentId              | string | The ID of the network instance connection.                                                                          | tr-attach-bfde1cd4cj**	- |          |
//
// | TransitRouterId                        | string | The ID of the transit router instance.                                                                        | tr-2zefvwy2fz3444**	- |          |
//
// | TransitRouterPairAttachmentId          | string | The ID of the transit router peering connection.                                                                | tr-attach-okvj1cd4cjp**	- |          |
//
// | TransitRouterSourceResourceId          | string | The ID of the source network instance.                                                                            | tr-attach-hvve1cd4cjpj**	- |          |
//
// | TransitRouterSourceAccountId           | string | The account ID of the source network instance.                                                                         | 1906814138**	- |          |
//
// | TransitRouterSourceVSwitchId           | string | The ID of the vSwitch to which the source transit router ENI belongs.                                                                 | vsw-ikfdkevlhxpqxuz***	- |          |
//
// | TransitRouterSourceNetworkInterface    | string | The source transit router ENI.                                                                                 | eni-8vbf2jxulma**	- |          |
//
// | TransitRouterSourceAvailableZone       | string | The source zone ID.                                                                                  | cn-hangzhou-j                   |          |
//
// | TransitRouterDestinationResourceId     | string | The ID of the destination network instance.                                                                          | tr-attach-bfve1cd4cjp***	- |          |
//
// | TransitRouterDestinationAccountId      | string | The account ID of the destination network instance.                                                                       | 1906814138**	- |          |
//
// | TransitRouterDestinationVSwitchId      | string | The ID of the vSwitch to which the destination transit router ENI belongs.                                                               | vsw-ikfdkevlhxpqxuz***	- |          |
//
// | TransitRouterDestinationNetworkInterface | string | The destination transit router ENI.                                                                              | eni-7kcf2jxulma**	- |          |
//
// | TransitRouterDestinationAvailableZone  | string | The destination zone ID.                                                                                | cn-hangzhou-j                   |          |
//
// | Bytes                                  | number | The bandwidth.                                                                                     | 100                             |          |
//
// | Packets                                | number | The number of packets.                                                                                     | 100                             |          |
//
// | BytesRate                              | number | The traffic proportion.                                                                                 | 0.2                             |          |
//
// | PacketsLostNoRoute                     | number | The packet loss count due to no routing.                                                                             | 2                               |          |
//
// | PacketsLostBlackhole                   | number | The packet loss count due to blackhole routing.                                                                           | 4                               |          |
//
// | PacketsLostTTLExpired                  | number | The packet loss count due to TTL timeout.                                                                           | 7                               |          |
//
// ---
//
// ## TR flow log - VBR access traffic scenario analysis results.
//
// ### Request parameters
//
// | Name                | Type    | Required | Description                                                                 | Example value                                      | Enum values |
//
// |---------------------|---------|------|----------------------------------------------------------------------|---------------------------------------------|--------|
//
// | NisTrafficRankingId | string  | Yes   | The ID of the network traffic analysis result.                                               | task-6462a7b4c4a54b***	- |        |
//
// | NextToken           | string  | No   | The query token. The value is the NextToken parameter value returned by the previous API call.   | 2A07PfBPlzmmNi/75Qca9SK73UfY48/+WBiREjfVfXqMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | No   | The paging size. Valid values: 1 to 100. Default value: 20.                             | 20                                          |        |
//
// ### Response parameters
//
// | Name                | Type    | Description                                           | Example value                                      | Enum values |
//
// |---------------------|---------|------------------------------------------------|---------------------------------------------|--------|
//
// | -                   | object  | RpcResponse                                    |                                             |        |
//
// | RequestId           | string  | The request ID.                                       | 4DAC4BE1-BEEA-5D84-BE06-E1B796F3B941        |        |
//
// | NisTrafficRankingId | string  | The ID of the network traffic analysis result.                           | task-7619ecb1db9148bab9f4                   |        |
//
// | Status              | string  | The running status of the node.                                 | Complete                                    |        |
//
// | NextToken           | string  | The token for the next query.                       | LoeJLhK0fsDqYoXkXieZUqB2vWnccJtVnsyKu9KxFFOMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | The paging size. Valid values: 1 to 100. Default value: 20.       | 20                                          |        |
//
// | TotalCount          | integer | The total number of returned entries.                               | 72                                          |        |
//
// | FlowRankingList     | array   | The list of network traffic analysis results.                         |                                             |        |
//
// #### FlowRankingList element structure
//
// | Name                              | Type   | Description                                                                                       | Example value                          | Enum values   |
//
// |-----------------------------------|--------|--------------------------------------------------------------------------------------------|---------------------------------|----------|
//
// | Direction                         | string | The traffic direction based on the Alibaba Cloud network resource instance. Valid values:
//
// ● in: inbound traffic.
//
// ● out: outbound traffic.             | in                              | -in / -out |
//
// | SourceIp                          | string | The source IP address.
//
// ● This field is returned only when 2-tuple statistics are collected.                                           | 47.92.245.**	- |          |
//
// | SourcePort                        | string | The source port.
//
// ● This field is returned only when 5-tuple statistics are collected.                                          | 5432                            |          |
//
// | DestinationIp                     | string | The destination IP address.
//
// ● This field is returned only when 2-tuple statistics are collected.                                         | 192.168.***.0                   |          |
//
// | DestinationPort                   | string | The destination port.
//
// ● This field is returned only when 5-tuple statistics are collected.                                        | 23                              |          |
//
// | Protocol                          | string | The network protocol.
//
// ● This field is returned only when 5-tuple statistics are collected.                                          | TCP                             |          |
//
// | Dscp                              | string | The differentiated services code point.                                                                           | 0                               |          |
//
// | DestinationRegionNo               | string | The destination region ID.                                                                            | cn-hangzhou                     |          |
//
// | SourceRegionNo                    | string | The source region ID.                                                                               | cn-hangzhou                     |          |
//
// | TransitRouterAttachmentId         | string | The ID of the network instance connection.                                                                          | tr-attach-bfde1cd4cj**	- |          |
//
// | TransitRouterId                   | string | The ID of the transit router instance.                                                                        | tr-2zefvwy2fz3444**	- |          |
//
// | TransitRouterPairAttachmentId     | string | The ID of the transit router peering connection.                                                                | tr-attach-okvj1cd4cjp**	- |          |
//
// | TransitRouterSourceResourceId     | string | The ID of the source network instance.                                                                            | tr-attach-hvve1cd4cjpj**	- |          |
//
// | TransitRouterSourceAccountId      | string | The account ID of the source network instance.                                                                         | 1906814138**	- |          |
//
// | TransitRouterDestinationResourceId| string | The ID of the destination network instance.                                                                          | tr-attach-bfve1cd4cjp***	- |          |
//
// | TransitRouterDestinationAccountId | string | The account ID of the destination network instance.                                                                       | 1906814138**	- |          |
//
// | Bytes                             | number | The bandwidth.                                                                                     | 100                             |          |
//
// | Packets                           | number | The number of packets.                                                                                     | 100                             |          |
//
// | BytesRate                         | number | The traffic proportion.                                                                                 | 0.2                             |          |
//
// | PacketsLostNoRoute                | number | The packet loss count due to no routing.                                                                             | 2                               |          |
//
// | PacketsLostBlackhole              | number | The packet loss count due to blackhole routing.                                                                           | 4                               |          |
//
// | PacketsLostTTLExpired             | number | The packet loss count due to TTL timeout.                                                                           | 7                               |          |
//
// ---
//
// ## TR flow log - ECR access traffic scenario analysis results.
//
// ### Request parameters
//
// | Name                | Type    | Required | Description                                                                 | Example value                                      | Enum values |
//
// |---------------------|---------|------|----------------------------------------------------------------------|---------------------------------------------|--------|
//
// | NisTrafficRankingId | string  | Yes   | The ID of the network traffic analysis result.                                               | task-6462a7b4c4a54b***	- |        |
//
// | NextToken           | string  | No   | The query token. The value is the NextToken parameter value returned by the previous API call.   | 2A07PfBPlzmmNi/75Qca9SK73UfY48/+WBiREjfVfXqMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | No   | The paging size. Valid values: 1 to 100. Default value: 20.                             | 20                                          |        |
//
// ### Response parameters
//
// | Name                | Type    | Description                                           | Example value                                      | Enum values |
//
// |---------------------|---------|------------------------------------------------|---------------------------------------------|--------|
//
// | -                   | object  | RpcResponse                                    |                                             |        |
//
// | RequestId           | string  | The request ID.                                       | 4DAC4BE1-BEEA-5D84-BE06-E1B796F3B941        |        |
//
// | NisTrafficRankingId | string  | The ID of the network traffic analysis result.                           | task-7619ecb1db9148bab9f4                   |        |
//
// | Status              | string  | The running status of the node.                                 | Complete                                    |        |
//
// | NextToken           | string  | The token for the next query.                       | LoeJLhK0fsDqYoXkXieZUqB2vWnccJtVnsyKu9KxFFOMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | The paging size. Valid values: 1 to 100. Default value: 20.       | 20                                          |        |
//
// | TotalCount          | integer | The total number of returned entries.                               | 72                                          |        |
//
// | FlowRankingList     | array   | The list of network traffic analysis results.                         |                                             |        |
//
// #### FlowRankingList element structure
//
// | Name                              | Type   | Description                                                                                       | Example value                          | Enum values   |
//
// |-----------------------------------|--------|--------------------------------------------------------------------------------------------|---------------------------------|----------|
//
// | Direction                         | string | The traffic direction based on the Alibaba Cloud network resource instance. Valid values:
//
// ● in: inbound traffic.
//
// ● out: outbound traffic.             | in                              | -in / -out |
//
// | SourceIp                          | string | The source IP address.
//
// ● This field is returned only when 2-tuple statistics are collected.                                           | 47.92.245.**	- |          |
//
// | SourcePort                        | string | The source port.
//
// ● This field is returned only when 5-tuple statistics are collected.                                          | 5432                            |          |
//
// | DestinationIp                     | string | The destination IP address.
//
// ● This field is returned only when 2-tuple statistics are collected.                                         | 192.168.***.0                   |          |
//
// | DestinationPort                   | string | The destination port.
//
// ● This field is returned only when 5-tuple statistics are collected.                                        | 23                              |          |
//
// | Protocol                          | string | The network protocol.
//
// ● This field is returned only when 5-tuple statistics are collected.                                          | TCP                             |          |
//
// | Dscp                              | string | The differentiated services code point.                                                                           | 0                               |          |
//
// | DestinationRegionNo               | string | The destination region ID.                                                                            | cn-hangzhou                     |          |
//
// | SourceRegionNo                    | string | The source region ID.                                                                               | cn-hangzhou                     |          |
//
// | TransitRouterAttachmentId         | string | The ID of the network instance connection.                                                                          | tr-attach-bfde1cd4cj**	- |          |
//
// | TransitRouterId                   | string | The ID of the transit router instance.                                                                        | tr-2zefvwy2fz3444**	- |          |
//
// | TransitRouterPairAttachmentId     | string | The ID of the transit router peering connection.                                                                | tr-attach-okvj1cd4cjp**	- |          |
//
// | TransitRouterSourceResourceId     | string | The ID of the source network instance.                                                                            | tr-attach-hvve1cd4cjpj**	- |          |
//
// | TransitRouterSourceAccountId      | string | The account ID of the source network instance.                                                                         | 1906814138**	- |          |
//
// | TransitRouterDestinationResourceId| string | The ID of the destination network instance.                                                                          | tr-attach-bfve1cd4cjp***	- |          |
//
// | TransitRouterDestinationAccountId | string | The account ID of the destination network instance.                                                                       | 1906814138**	- |          |
//
// | Bytes                             | number | The bandwidth.                                                                                     | 100                             |          |
//
// | Packets                           | number | The number of packets.                                                                                     | 100                             |          |
//
// | BytesRate                         | number | The traffic proportion.                                                                                 | 0.2                             |          |
//
// | PacketsLostNoRoute                | number | The packet loss count due to no routing.                                                                             | 2                               |          |
//
// | PacketsLostBlackhole              | number | The packet loss count due to blackhole routing.                                                                           | 4                               |          |
//
// | PacketsLostTTLExpired             | number | The packet loss count due to TTL timeout.                                                                           | 7                               |          |
//
// ---
//
// ## TR flow log - VPN access traffic scenario analysis results.
//
// ### Request parameters
//
// | Name                | Type    | Required | Description                                                                 | Example value                                      | Enum values |
//
// |---------------------|---------|------|----------------------------------------------------------------------|---------------------------------------------|--------|
//
// | NisTrafficRankingId | string  | Yes   | The ID of the network traffic analysis result.                                               | task-6462a7b4c4a54b***	- |        |
//
// | NextToken           | string  | No   | The query token. The value is the NextToken parameter value returned by the previous API call.   | 2A07PfBPlzmmNi/75Qca9SK73UfY48/+WBiREjfVfXqMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | No   | The paging size. Valid values: 1 to 100. Default value: 20.                             | 20                                          |        |
//
// ### Response parameters
//
// | Name                | Type    | Description                                           | Example                                      | Valid values |
//
// |---------------------|---------|------------------------------------------------|---------------------------------------------|--------|
//
// | -                   | object  | RpcResponse                                    |                                             |        |
//
// | RequestId           | string  | The request ID.                                       | 4DAC4BE1-BEEA-5D84-BE06-E1B796F3B941        |        |
//
// | NisTrafficRankingId | string  | The ID of the network traffic analysis result.                           | task-7619ecb1db9148bab9f4                   |        |
//
// | Status              | string  | The status of the node.                                 | Complete                                    |        |
//
// | NextToken           | string  | The token for the next query.                       | LoeJLhK0fsDqYoXkXieZUqB2vWnccJtVnsyKu9KxFFOMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | The paging size. Valid values: 1 to 100. Default value: 20.       | 20                                          |        |
//
// | TotalCount          | integer | The total number of returned entries.                               | 72                                          |        |
//
// | FlowRankingList     | array   | The list of network traffic analysis results.                         |                                             |        |
//
// #### FlowRankingList element structure
//
// | Name                              | Type   | Description                                                                                       | Example                          | Valid values   |
//
// |-----------------------------------|--------|--------------------------------------------------------------------------------------------|---------------------------------|----------|
//
// | Direction                         | string | The traffic direction based on the Alibaba Cloud network resource instance. Valid values:
//
// ● in: Inbound traffic.
//
// ● out: Outbound traffic.             | in                              | -in / -out |
//
// | SourceIp                          | string | The source IP address.
//
// ● This field is returned only when 2-tuple statistics are collected.                                           | 47.92.245.**	- |          |
//
// | SourcePort                        | string | The source port.
//
// ● This field is returned only when 5-tuple statistics are collected.                                          | 5432                            |          |
//
// | DestinationIp                     | string | The destination IP address.
//
// ● This field is returned only when 2-tuple statistics are collected.                                         | 192.168.***.0                   |          |
//
// | DestinationPort                   | string | The destination port.
//
// ● This field is returned only when 5-tuple statistics are collected.                                        | 23                              |          |
//
// | Protocol                          | string | The network protocol.
//
// ● This field is returned only when 5-tuple statistics are collected.                                          | TCP                             |          |
//
// | Dscp                              | string | The differentiated services code point (DSCP).                                                                           | 0                               |          |
//
// | DestinationRegionNo               | string | The destination region ID.                                                                            | cn-hangzhou                     |          |
//
// | SourceRegionNo                    | string | The source region ID.                                                                               | cn-hangzhou                     |          |
//
// | TransitRouterAttachmentId         | string | The network instance connection ID.                                                                          | tr-attach-bfde1cd4cj**	- |          |
//
// | TransitRouterId                   | string | The ID of the transit router instance used for forward routing.                                                                        | tr-2zefvwy2fz3444**	- |          |
//
// | TransitRouterPairAttachmentId     | string | The ID of the transit router peering connection used for forward routing.                                                                | tr-attach-okvj1cd4cjp**	- |          |
//
// | TransitRouterSourceResourceId     | string | The source network instance ID.                                                                            | tr-attach-hvve1cd4cjpj**	- |          |
//
// | TransitRouterSourceAccountId      | string | The account ID of the source network instance.                                                                         | 1906814138**	- |          |
//
// | TransitRouterDestinationResourceId| string | The destination network instance ID.                                                                          | tr-attach-bfve1cd4cjp***	- |          |
//
// | TransitRouterDestinationAccountId | string | The account ID of the destination network instance.                                                                       | 1906814138**	- |          |
//
// | Bytes                             | number | The bandwidth.                                                                                     | 100                             |          |
//
// | Packets                           | number | The number of packets.                                                                                     | 100                             |          |
//
// | BytesRate                         | number | The traffic proportion.                                                                                 | 0.2                             |          |
//
// | PacketsLostNoRoute                | number | The packet loss count due to no route.                                                                             | 2                               |          |
//
// | PacketsLostBlackhole              | number | The packet loss count due to blackhole routing.                                                                           | 4                               |          |
//
// | PacketsLostTTLExpired             | number | The packet loss count due to TTL timeout.                                                                           | 7                               |          |
//
// ---
//
// ## Internet Shared Bandwidth metric analysis (CBWP metric analysis)
//
// ### Request parameters
//
// | Name                | Type    | Required | Description                                                                 | Example                                      | Valid values |
//
// |---------------------|---------|------|----------------------------------------------------------------------|---------------------------------------------|--------|
//
// | NisTrafficRankingId | string  | Yes   | The ID of the network traffic analysis result.                                               | task-6462a7b4c4a54b***	- |        |
//
// | NextToken           | string  | No   | The query token. The value is the NextToken parameter returned by the previous API call.   | 2A07PfBPlzmmNi/75Qca9SK73UfY48/+WBiREjfVfXqMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | No   | The paging size. Valid values: 1 to 100. Default value: 20.                             | 20                                          |        |
//
// ### Response parameters
//
// | Name                | Type    | Description                                           | Example                                      | Valid values |
//
// |---------------------|---------|------------------------------------------------|---------------------------------------------|--------|
//
// | -                   | object  | RpcResponse                                    |                                             |        |
//
// | RequestId           | string  | The request ID.                                       | 4DAC4BE1-BEEA-5D84-BE06-E1B796F3B941        |        |
//
// | NisTrafficRankingId | string  | The ID of the network traffic analysis result.                           | task-7619ecb1db9148bab9f4                   |        |
//
// | Status              | string  | The status of the node.                                 | Complete                                    |        |
//
// | NextToken           | string  | The token for the next query.                       | LoeJLhK0fsDqYoXkXieZUqB2vWnccJtVnsyKu9KxFFOMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | The paging size. Valid values: 1 to 100. Default value: 20.       | 20                                          |        |
//
// | TotalCount          | integer | The total number of returned entries.                               | 72                                          |        |
//
// | FlowRankingList     | array   | The list of network traffic analysis results.                         |                                             |        |
//
// #### FlowRankingList element structure
//
// | Name               | Type   | Description                                                                                               | Example                | Valid values                                                                 |
//
// |--------------------|--------|----------------------------------------------------------------------------------------------------|-----------------------|------------------------------------------------------------------------|
//
// | Direction          | string | The traffic direction based on the Alibaba Cloud network resource instance. Valid values:
//
// ● in: Inbound traffic.
//
// ● out: Outbound traffic.                     | in                    | -in / -out                                                             |
//
// | PublicIpAddress    | string | The public IP address of the attached EIP.                                                                        | 118.31.***.86         |                                                                        |
//
// | InstanceId         | string | The EIP ID attached to the Internet Shared Bandwidth.                                                                          | eip-fb6wzjl9hm***	- |                                                                        |
//
// | BindingResourceType| string | The type of the instance resource attached to the EIP.
//
// ● Valid values:
//
//	○ EIP_ECS: ECS instance
//
//	○ EIP_ENI: Server Load Balancer (SLB) instance
//
//	○ EIP_NAT: NAT gateway
//
//	○ EIP_SLB: elastic network interface controller (NIC) instance
//
//	○ HAVIP_ECS: high-availability (active) virtual IP
//
//	○ TARGET_IP: IP address | EIP_NAT               | EIP_ECS / EIP_ENI / EIP_NAT / EIP_SLB / HAVIP_ECS / TARGET_IP         |
//
// | BindingResourceId  | string | The instance resource attached to the EIP.                                                                             | ngw-ufwerthgvc****	- |                                                                        |
//
// | Bytes              | number | The bandwidth.                                                                                             | 100                   |                                                                        |
//
// | Packets            | number | The number of packets.                                                                                             | 100                   |                                                                        |
//
// @param request - DescribeNisTrafficRankingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeNisTrafficRankingResponse
func (client *Client) DescribeNisTrafficRankingWithOptions(request *DescribeNisTrafficRankingRequest, runtime *dara.RuntimeOptions) (_result *DescribeNisTrafficRankingResponse, _err error) {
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

	if !dara.IsNil(request.NisTrafficRankingId) {
		query["NisTrafficRankingId"] = request.NisTrafficRankingId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeNisTrafficRanking"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeNisTrafficRankingResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the NIS traffic ranking analysis results.
//
// Description:
//
// [Make sure that you fully understand the billing methods and pricing of NIS Traffic Analysis before you call this operation.](https://www.alibabacloud.com/help/en/nis/product-overview/billing-method-new-version)
//
// Supported analysis scenarios:
//
// - All VPC flow log network traffic analysis
//
// - Public network VPC flow log network traffic analysis
//
// - All TR flow log network traffic analysis
//
// - Internet Shared Bandwidth metric analysis
//
// ## VPC flow logs - All VPC flow log query and analysis results
//
// ### Request parameters
//
// | Name                | Type    | Required | Description                                                                 | Example                                      | Valid values |
//
// |---------------------|---------|------|----------------------------------------------------------------------|---------------------------------------------|--------|
//
// | NisTrafficRankingId | string  | Yes   | The ID of the network traffic analysis result.                                               | task-6462a7b4c4a54b***	- |        |
//
// | NextToken           | string  | No   | The paging token. Set the value to the NextToken value returned from the previous API call.   | 2A07PfBPlzmmNi/75Qca9SK73UfY48/+WBiREjfVfXqMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | No   | The paging size. Valid values: 1 to 100. Default value: 20.                             | 20                                          |        |
//
// ### Response parameters
//
// | Name                | Type    | Description                                           | Example                                      | Valid values |
//
// |---------------------|---------|------------------------------------------------|---------------------------------------------|--------|
//
// | -                   | object  | The RPC response.                                    |                                             |        |
//
// | RequestId           | string  | The request ID.                                       | 4DAC4BE1-BEEA-5D84-BE06-E1B796F3B941        |        |
//
// | NisTrafficRankingId | string  | The ID of the network traffic analysis result.                           | task-7619ecb1db9148bab9f4                   |        |
//
// | Status              | string  | The running status of the node.                                 | Complete                                    |        |
//
// | NextToken           | string  | The paging token for the next query.                       | LoeJLhK0fsDqYoXkXieZUqB2vWnccJtVnsyKu9KxFFOMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | The paging size. Valid values: 1 to 100. Default value: 20.       | 20                                          |        |
//
// | TotalCount          | integer | The total number of returned entries.                               | 72                                          |        |
//
// | FlowRankingList     | array   | The list of network traffic analysis results.                         |                                             |        |
//
// #### FlowRankingList element structure
//
// | Name               | Type   | Description                                                                                       | Example             | Valid values   |
//
// |--------------------|--------|--------------------------------------------------------------------------------------------|--------------------|----------|
//
// | RegionId           | string | The region where the flow log resides.                                                                           | cn-hangzhou        |          |
//
// | VpcId              | string | The virtual private cloud (VPC) ID.                                                                        | vpc-m5ec6i0h5xss**	- |         |
//
// | VSwitchId          | string | The vSwitch ID.                                                                                | vsw-2zeekevlh***	- |          |
//
// | NetworkInterfaceId | string | The elastic network interface controller (NIC) ID.                                                                              | eni-8vbf2jxul**	- |          |
//
// | EcsId              | string | The ID of the management node ECS instance.                                                                     | i-uf6i1zi6yhq7h**	- |          |
//
// | TrafficPath        | string | The traffic path.                                                                                 | all                |          |
//
// | Direction          | string | The traffic direction based on Alibaba Cloud network resource instances. Valid values:
//
// ● in: inbound traffic.
//
// ● out: outbound traffic.             | in                 | -in / -out |
//
// | SourceIp           | string | The source IP address.
//
// ● This field is returned only when 2-tuple statistics are collected.                                           | 47.92.245.**	- |          |
//
// | SourcePort         | string | The source port.
//
// ● This field is returned only when 5-tuple statistics are collected.                                          | 5432               |          |
//
// | DestinationIp      | string | The destination IP address.
//
// ● This field is returned only when 2-tuple statistics are collected.                                         | 192.168.***.0      |          |
//
// | DestinationPort    | string | The destination port.
//
// ● This field is returned only when 5-tuple statistics are collected.                                        | 23                 |          |
//
// | Protocol           | string | The network protocol.
//
// ● This field is returned only when 5-tuple statistics are collected.                                          | TCP                |          |
//
// | Bytes              | number | The bandwidth.                                                                                     | 100                |          |
//
// | Packets            | number | The number of packets.                                                                                     | 100                |          |
//
// | RoundTripTime      | number | The TCP round-trip time (RTT).                                                                                  | 2                  |          |
//
// | BytesRate          | number | The traffic proportion.                                                                                 | 0.2                |          |
//
// ---
//
// ## VPC flow logs - Public network VPC flow log query and analysis results
//
// ### Request parameters
//
// | Name                | Type    | Required | Description                                                                 | Example                                      | Valid values |
//
// |---------------------|---------|------|----------------------------------------------------------------------|---------------------------------------------|--------|
//
// | NisTrafficRankingId | string  | Yes   | The ID of the network traffic analysis result.                                               | task-6462a7b4c4a54b***	- |        |
//
// | NextToken           | string  | No   | The paging token. Set the value to the NextToken value returned from the previous API call.   | 2A07PfBPlzmmNi/75Qca9SK73UfY48/+WBiREjfVfXqMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | No   | The paging size. Valid values: 1 to 100. Default value: 20.                             | 20                                          |        |
//
// ### Response parameters
//
// | Name                | Type    | Description                                           | Example                                      | Valid values |
//
// |---------------------|---------|------------------------------------------------|---------------------------------------------|--------|
//
// | -                   | object  | The RPC response.                                    |                                             |        |
//
// | RequestId           | string  | The request ID.                                       | 4DAC4BE1-BEEA-5D84-BE06-E1B796F3B941        |        |
//
// | NisTrafficRankingId | string  | The ID of the network traffic analysis result.                           | task-7619ecb1db9148bab9f4                   |        |
//
// | Status              | string  | The running status of the node.                                 | Complete                                    |        |
//
// | NextToken           | string  | The paging token for the next query.                       | LoeJLhK0fsDqYoXkXieZUqB2vWnccJtVnsyKu9KxFFOMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | The paging size. Valid values: 1 to 100. Default value: 20.       | 20                                          |        |
//
// | TotalCount          | integer | The total number of returned entries.                               | 72                                          |        |
//
// | FlowRankingList     | array   | The list of network traffic analysis results.                         |                                             |        |
//
// #### FlowRankingList element structure
//
// | Name               | Type   | Description                                                                                       | Example                 | Valid values   |
//
// |--------------------|--------|--------------------------------------------------------------------------------------------|------------------------|----------|
//
// | RegionId           | string | The region where the flow log resides.                                                                           | cn-hangzhou            |          |
//
// | VpcId              | string | The virtual private cloud (VPC) ID.                                                                        | vpc-m5ec6i0h5xss**	- |          |
//
// | VSwitchId          | string | The vSwitch ID.                                                                                | vsw-2zeekevlh***	- |          |
//
// | NetworkInterfaceId | string | The elastic network interface controller (NIC) ID.                                                                              | eni-8vbf2jxul**	- |          |
//
// | EcsId              | string | The ID of the management node ECS instance.                                                                     | i-uf6i1zi6yhq7h**	- |          |
//
// | TrafficPath        | string | The traffic path.                                                                                 | all                    |          |
//
// | Direction          | string | The traffic direction based on Alibaba Cloud network resource instances. Valid values:
//
// ● in: inbound traffic.
//
// ● out: outbound traffic.             | in                     | -in / -out |
//
// | SourceIp           | string | The source IP address.
//
// ● This field is returned only when 2-tuple statistics are collected.                                           | 47.92.245.**	- |          |
//
// | SourcePort         | string | The source port.
//
// ● This field is returned only when 5-tuple statistics are collected.                                          | 5432                   |          |
//
// | DestinationIp      | string | The destination IP address.
//
// ● This field is returned only when 2-tuple statistics are collected.                                         | 192.168.***.0          |          |
//
// | DestinationPort    | string | The destination port.
//
// ● This field is returned only when 5-tuple statistics are collected.                                        | 23                     |          |
//
// | Protocol           | string | The network protocol.
//
// ● This field is returned only when 5-tuple statistics are collected.                                          | TCP                    |          |
//
// | ClientCountry      | string | The country or region of the client.                                                                     | China                   |          |
//
// | ClientProvince     | string | The province of the client.                                                                           | Hong Kong SAR         |          |
//
// | ClientCity         | string | The city of the client.                                                                           | Kowloon                   |          |
//
// | ClientIsp          | string | The Internet service provider (ISP).                                                                           | Alibaba Cloud                 |          |
//
// | ClientAsn          | string | The autonomous system number (ASN).                                                                             | 45102                  |          |
//
// | Bytes              | number | The bandwidth.                                                                                     | 100                    |          |
//
// | Packets            | number | The number of packets.                                                                                     | 100                    |          |
//
// | RoundTripTime      | number | The TCP round-trip time (RTT).                                                                                  | 2                      |          |
//
// | BytesRate          | number | The traffic proportion.                                                                                 | 0.2                    |          |
//
// ---
//
// ## TR flow logs - TR cross-region scenario analysis results.
//
// ### Request parameters
//
// | Name                | Type    | Required | Description                                                                 | Example                                      | Valid values |
//
// |---------------------|---------|------|----------------------------------------------------------------------|---------------------------------------------|--------|
//
// | NisTrafficRankingId | string  | Yes   | The ID of the network traffic analysis result.                                               | task-6462a7b4c4a54b***	- |        |
//
// | NextToken           | string  | No   | The paging token. Set the value to the NextToken value returned from the previous API call.   | 2A07PfBPlzmmNi/75Qca9SK73UfY48/+WBiREjfVfXqMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | No   | The paging size. Valid values: 1 to 100. Default value: 20.                             | 20                                          |        |
//
// ### Response parameters
//
// | Name                | Type    | Description                                           | Example                                      | Valid values |
//
// |---------------------|---------|------------------------------------------------|---------------------------------------------|--------|
//
// | -                   | object  | The RPC response.                                    |                                             |        |
//
// | RequestId           | string  | The request ID.                                       | 4DAC4BE1-BEEA-5D84-BE06-E1B796F3B941        |        |
//
// | NisTrafficRankingId | string  | The ID of the network traffic analysis result.                           | task-7619ecb1db9148bab9f4                   |        |
//
// | Status              | string  | The running status of the node.                                 | Complete                                    |        |
//
// | NextToken           | string  | The paging token for the next query.                       | LoeJLhK0fsDqYoXkXieZUqB2vWnccJtVnsyKu9KxFFOMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | The paging size. Valid values: 1 to 100. Default value: 20.       | 20                                          |        |
//
// | TotalCount          | integer | The total number of returned entries.                               | 72                                          |        |
//
// | FlowRankingList     | array   | The list of network traffic analysis results.                         |                                             |        |
//
// #### FlowRankingList element structure
//
// | Name                      | Type   | Description                                                                                       | Example                  | Valid values   |
//
// |---------------------------|--------|--------------------------------------------------------------------------------------------|-------------------------|----------|
//
// | Direction                 | string | The traffic direction based on Alibaba Cloud network resource instances. Valid values:
//
// ● in: inbound traffic.
//
// ● out: outbound traffic.             | in                      | -in / -out |
//
// | SourceIp                  | string | The source IP address.
//
// ● This field is returned only when 2-tuple statistics are collected.                                           | 47.92.245.**	- |          |
//
// | SourcePort                | string | The source port.
//
// ● This field is returned only when 5-tuple statistics are collected.                                          | 5432                    |          |
//
// | DestinationIp             | string | The destination IP address.
//
// ● This field is returned only when 2-tuple statistics are collected.                                         | 192.168.***.0           |          |
//
// | DestinationPort           | string | The destination port.
//
// ● This field is returned only when 5-tuple statistics are collected.                                        | 23                      |          |
//
// | Protocol                  | string | The network protocol.
//
// ● This field is returned only when 5-tuple statistics are collected.                                          | TCP                     |          |
//
// | Dscp                      | string | The differentiated services code point (DSCP).                                                                           | 0                       |          |
//
// | DestinationRegionNo       | string | The destination region ID.                                                                            | cn-hangzhou             |          |
//
// | SourceRegionNo            | string | The source region ID.                                                                               | cn-hangzhou             |          |
//
// | TransitRouterAttachmentId | string | The network instance connection ID.                                                                          | tr-attach-bfde1cd4cj**	- |          |
//
// | TransitRouterId           | string | The forward router instance ID.                                                                        | tr-2zefvwy2fz3444**	- |          |
//
// | TransitRouterPairAttachmentId | string | The forward router peer connection instance ID.                                                              | tr-attach-okvj1cd4cjp**	- |         |
//
// | Bytes                     | number | The bandwidth.                                                                                     | 100                     |          |
//
// | Packets                   | number | The number of packets.                                                                                     | 100                     |          |
//
// | BytesRate                 | number | The traffic proportion.                                                                                 | 0.2                     |          |
//
// | PacketsLostNoRoute        | number | The packet loss due to no routing.                                                                             | 2                       |          |
//
// | PacketsLostBlackhole      | number | The packet loss due to blackhole routing.                                                                           | 4                       |          |
//
// | PacketsLostTTLExpired     | number | The packet loss due to TTL timeout.                                                                           | 7                       |          |
//
// ---
//
// ## TR flow logs - VPC connection traffic scenario analysis results.
//
// ### Request parameters
//
// | Name                | Type    | Required | Description                                                                 | Example                                      | Valid values |
//
// |---------------------|---------|------|----------------------------------------------------------------------|---------------------------------------------|--------|
//
// | NisTrafficRankingId | string  | Yes   | The ID of the network traffic analysis result.                                               | task-6462a7b4c4a54b***	- |        |
//
// | NextToken           | string  | No   | The paging token. Set the value to the NextToken value returned from the previous API call.   | 2A07PfBPlzmmNi/75Qca9SK73UfY48/+WBiREjfVfXqMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | No   | The paging size. Valid values: 1 to 100. Default value: 20.                             | 20                                          |        |
//
// ### Response parameters
//
// | Name                | Type    | Description                                           | Example                                      | Valid values |
//
// |---------------------|---------|------------------------------------------------|---------------------------------------------|--------|
//
// | -                   | object  | The RPC response.                                    |                                             |        |
//
// | RequestId           | string  | The request ID.                                       | 4DAC4BE1-BEEA-5D84-BE06-E1B796F3B941        |        |
//
// | NisTrafficRankingId | string  | The ID of the network traffic analysis result.                           | task-7619ecb1db9148bab9f4                   |        |
//
// | Status              | string  | The running status of the node.                                 | Complete                                    |        |
//
// | NextToken           | string  | The paging token for the next query.                       | LoeJLhK0fsDqYoXkXieZUqB2vWnccJtVnsyKu9KxFFOMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | The paging size. Valid values: 1 to 100. Default value: 20.       | 20                                          |        |
//
// | TotalCount          | integer | The total number of returned entries.                               | 72                                          |        |
//
// | FlowRankingList     | array   | The list of network traffic analysis results.                         |                                             |        |
//
// #### FlowRankingList element structure
//
// | Name                                   | Type   | Description                                                                                       | Example value                          | Enum values   |
//
// |----------------------------------------|--------|--------------------------------------------------------------------------------------------|---------------------------------|----------|
//
// | Direction                              | string | The traffic direction based on the Alibaba Cloud network resource instance. Valid values:
//
// ● in: inbound traffic.
//
// ● out: outbound traffic.             | in                              | -in / -out |
//
// | SourceIp                               | string | The source IP address.
//
// ● This field is returned only when 2-tuple statistics are collected.                                           | 47.92.245.**	- |          |
//
// | SourcePort                             | string | The source port.
//
// ● This field is returned only when 5-tuple statistics are collected.                                          | 5432                            |          |
//
// | DestinationIp                          | string | The destination IP address.
//
// ● This field is returned only when 2-tuple statistics are collected.                                         | 192.168.***.0                   |          |
//
// | DestinationPort                        | string | The destination port.
//
// ● This field is returned only when 5-tuple statistics are collected.                                        | 23                              |          |
//
// | Protocol                               | string | The network protocol.
//
// ● This field is returned only when 5-tuple statistics are collected.                                          | TCP                             |          |
//
// | Dscp                                   | string | The differentiated services code point.                                                                           | 0                               |          |
//
// | DestinationRegionNo                    | string | The destination region ID.                                                                            | cn-hangzhou                     |          |
//
// | SourceRegionNo                         | string | The source region ID.                                                                               | cn-hangzhou                     |          |
//
// | TransitRouterAttachmentId              | string | The ID of the network instance connection.                                                                          | tr-attach-bfde1cd4cj**	- |          |
//
// | TransitRouterId                        | string | The ID of the transit router instance.                                                                        | tr-2zefvwy2fz3444**	- |          |
//
// | TransitRouterPairAttachmentId          | string | The ID of the transit router peering connection.                                                                | tr-attach-okvj1cd4cjp**	- |          |
//
// | TransitRouterSourceResourceId          | string | The ID of the source network instance.                                                                            | tr-attach-hvve1cd4cjpj**	- |          |
//
// | TransitRouterSourceAccountId           | string | The account ID of the source network instance.                                                                         | 1906814138**	- |          |
//
// | TransitRouterSourceVSwitchId           | string | The ID of the vSwitch to which the source transit router ENI belongs.                                                                 | vsw-ikfdkevlhxpqxuz***	- |          |
//
// | TransitRouterSourceNetworkInterface    | string | The source transit router ENI.                                                                                 | eni-8vbf2jxulma**	- |          |
//
// | TransitRouterSourceAvailableZone       | string | The source zone ID.                                                                                  | cn-hangzhou-j                   |          |
//
// | TransitRouterDestinationResourceId     | string | The ID of the destination network instance.                                                                          | tr-attach-bfve1cd4cjp***	- |          |
//
// | TransitRouterDestinationAccountId      | string | The account ID of the destination network instance.                                                                       | 1906814138**	- |          |
//
// | TransitRouterDestinationVSwitchId      | string | The ID of the vSwitch to which the destination transit router ENI belongs.                                                               | vsw-ikfdkevlhxpqxuz***	- |          |
//
// | TransitRouterDestinationNetworkInterface | string | The destination transit router ENI.                                                                              | eni-7kcf2jxulma**	- |          |
//
// | TransitRouterDestinationAvailableZone  | string | The destination zone ID.                                                                                | cn-hangzhou-j                   |          |
//
// | Bytes                                  | number | The bandwidth.                                                                                     | 100                             |          |
//
// | Packets                                | number | The number of packets.                                                                                     | 100                             |          |
//
// | BytesRate                              | number | The traffic proportion.                                                                                 | 0.2                             |          |
//
// | PacketsLostNoRoute                     | number | The packet loss count due to no routing.                                                                             | 2                               |          |
//
// | PacketsLostBlackhole                   | number | The packet loss count due to blackhole routing.                                                                           | 4                               |          |
//
// | PacketsLostTTLExpired                  | number | The packet loss count due to TTL timeout.                                                                           | 7                               |          |
//
// ---
//
// ## TR flow log - VBR access traffic scenario analysis results.
//
// ### Request parameters
//
// | Name                | Type    | Required | Description                                                                 | Example value                                      | Enum values |
//
// |---------------------|---------|------|----------------------------------------------------------------------|---------------------------------------------|--------|
//
// | NisTrafficRankingId | string  | Yes   | The ID of the network traffic analysis result.                                               | task-6462a7b4c4a54b***	- |        |
//
// | NextToken           | string  | No   | The query token. The value is the NextToken parameter value returned by the previous API call.   | 2A07PfBPlzmmNi/75Qca9SK73UfY48/+WBiREjfVfXqMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | No   | The paging size. Valid values: 1 to 100. Default value: 20.                             | 20                                          |        |
//
// ### Response parameters
//
// | Name                | Type    | Description                                           | Example value                                      | Enum values |
//
// |---------------------|---------|------------------------------------------------|---------------------------------------------|--------|
//
// | -                   | object  | RpcResponse                                    |                                             |        |
//
// | RequestId           | string  | The request ID.                                       | 4DAC4BE1-BEEA-5D84-BE06-E1B796F3B941        |        |
//
// | NisTrafficRankingId | string  | The ID of the network traffic analysis result.                           | task-7619ecb1db9148bab9f4                   |        |
//
// | Status              | string  | The running status of the node.                                 | Complete                                    |        |
//
// | NextToken           | string  | The token for the next query.                       | LoeJLhK0fsDqYoXkXieZUqB2vWnccJtVnsyKu9KxFFOMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | The paging size. Valid values: 1 to 100. Default value: 20.       | 20                                          |        |
//
// | TotalCount          | integer | The total number of returned entries.                               | 72                                          |        |
//
// | FlowRankingList     | array   | The list of network traffic analysis results.                         |                                             |        |
//
// #### FlowRankingList element structure
//
// | Name                              | Type   | Description                                                                                       | Example value                          | Enum values   |
//
// |-----------------------------------|--------|--------------------------------------------------------------------------------------------|---------------------------------|----------|
//
// | Direction                         | string | The traffic direction based on the Alibaba Cloud network resource instance. Valid values:
//
// ● in: inbound traffic.
//
// ● out: outbound traffic.             | in                              | -in / -out |
//
// | SourceIp                          | string | The source IP address.
//
// ● This field is returned only when 2-tuple statistics are collected.                                           | 47.92.245.**	- |          |
//
// | SourcePort                        | string | The source port.
//
// ● This field is returned only when 5-tuple statistics are collected.                                          | 5432                            |          |
//
// | DestinationIp                     | string | The destination IP address.
//
// ● This field is returned only when 2-tuple statistics are collected.                                         | 192.168.***.0                   |          |
//
// | DestinationPort                   | string | The destination port.
//
// ● This field is returned only when 5-tuple statistics are collected.                                        | 23                              |          |
//
// | Protocol                          | string | The network protocol.
//
// ● This field is returned only when 5-tuple statistics are collected.                                          | TCP                             |          |
//
// | Dscp                              | string | The differentiated services code point.                                                                           | 0                               |          |
//
// | DestinationRegionNo               | string | The destination region ID.                                                                            | cn-hangzhou                     |          |
//
// | SourceRegionNo                    | string | The source region ID.                                                                               | cn-hangzhou                     |          |
//
// | TransitRouterAttachmentId         | string | The ID of the network instance connection.                                                                          | tr-attach-bfde1cd4cj**	- |          |
//
// | TransitRouterId                   | string | The ID of the transit router instance.                                                                        | tr-2zefvwy2fz3444**	- |          |
//
// | TransitRouterPairAttachmentId     | string | The ID of the transit router peering connection.                                                                | tr-attach-okvj1cd4cjp**	- |          |
//
// | TransitRouterSourceResourceId     | string | The ID of the source network instance.                                                                            | tr-attach-hvve1cd4cjpj**	- |          |
//
// | TransitRouterSourceAccountId      | string | The account ID of the source network instance.                                                                         | 1906814138**	- |          |
//
// | TransitRouterDestinationResourceId| string | The ID of the destination network instance.                                                                          | tr-attach-bfve1cd4cjp***	- |          |
//
// | TransitRouterDestinationAccountId | string | The account ID of the destination network instance.                                                                       | 1906814138**	- |          |
//
// | Bytes                             | number | The bandwidth.                                                                                     | 100                             |          |
//
// | Packets                           | number | The number of packets.                                                                                     | 100                             |          |
//
// | BytesRate                         | number | The traffic proportion.                                                                                 | 0.2                             |          |
//
// | PacketsLostNoRoute                | number | The packet loss count due to no routing.                                                                             | 2                               |          |
//
// | PacketsLostBlackhole              | number | The packet loss count due to blackhole routing.                                                                           | 4                               |          |
//
// | PacketsLostTTLExpired             | number | The packet loss count due to TTL timeout.                                                                           | 7                               |          |
//
// ---
//
// ## TR flow log - ECR access traffic scenario analysis results.
//
// ### Request parameters
//
// | Name                | Type    | Required | Description                                                                 | Example value                                      | Enum values |
//
// |---------------------|---------|------|----------------------------------------------------------------------|---------------------------------------------|--------|
//
// | NisTrafficRankingId | string  | Yes   | The ID of the network traffic analysis result.                                               | task-6462a7b4c4a54b***	- |        |
//
// | NextToken           | string  | No   | The query token. The value is the NextToken parameter value returned by the previous API call.   | 2A07PfBPlzmmNi/75Qca9SK73UfY48/+WBiREjfVfXqMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | No   | The paging size. Valid values: 1 to 100. Default value: 20.                             | 20                                          |        |
//
// ### Response parameters
//
// | Name                | Type    | Description                                           | Example value                                      | Enum values |
//
// |---------------------|---------|------------------------------------------------|---------------------------------------------|--------|
//
// | -                   | object  | RpcResponse                                    |                                             |        |
//
// | RequestId           | string  | The request ID.                                       | 4DAC4BE1-BEEA-5D84-BE06-E1B796F3B941        |        |
//
// | NisTrafficRankingId | string  | The ID of the network traffic analysis result.                           | task-7619ecb1db9148bab9f4                   |        |
//
// | Status              | string  | The running status of the node.                                 | Complete                                    |        |
//
// | NextToken           | string  | The token for the next query.                       | LoeJLhK0fsDqYoXkXieZUqB2vWnccJtVnsyKu9KxFFOMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | The paging size. Valid values: 1 to 100. Default value: 20.       | 20                                          |        |
//
// | TotalCount          | integer | The total number of returned entries.                               | 72                                          |        |
//
// | FlowRankingList     | array   | The list of network traffic analysis results.                         |                                             |        |
//
// #### FlowRankingList element structure
//
// | Name                              | Type   | Description                                                                                       | Example value                          | Enum values   |
//
// |-----------------------------------|--------|--------------------------------------------------------------------------------------------|---------------------------------|----------|
//
// | Direction                         | string | The traffic direction based on the Alibaba Cloud network resource instance. Valid values:
//
// ● in: inbound traffic.
//
// ● out: outbound traffic.             | in                              | -in / -out |
//
// | SourceIp                          | string | The source IP address.
//
// ● This field is returned only when 2-tuple statistics are collected.                                           | 47.92.245.**	- |          |
//
// | SourcePort                        | string | The source port.
//
// ● This field is returned only when 5-tuple statistics are collected.                                          | 5432                            |          |
//
// | DestinationIp                     | string | The destination IP address.
//
// ● This field is returned only when 2-tuple statistics are collected.                                         | 192.168.***.0                   |          |
//
// | DestinationPort                   | string | The destination port.
//
// ● This field is returned only when 5-tuple statistics are collected.                                        | 23                              |          |
//
// | Protocol                          | string | The network protocol.
//
// ● This field is returned only when 5-tuple statistics are collected.                                          | TCP                             |          |
//
// | Dscp                              | string | The differentiated services code point.                                                                           | 0                               |          |
//
// | DestinationRegionNo               | string | The destination region ID.                                                                            | cn-hangzhou                     |          |
//
// | SourceRegionNo                    | string | The source region ID.                                                                               | cn-hangzhou                     |          |
//
// | TransitRouterAttachmentId         | string | The ID of the network instance connection.                                                                          | tr-attach-bfde1cd4cj**	- |          |
//
// | TransitRouterId                   | string | The ID of the transit router instance.                                                                        | tr-2zefvwy2fz3444**	- |          |
//
// | TransitRouterPairAttachmentId     | string | The ID of the transit router peering connection.                                                                | tr-attach-okvj1cd4cjp**	- |          |
//
// | TransitRouterSourceResourceId     | string | The ID of the source network instance.                                                                            | tr-attach-hvve1cd4cjpj**	- |          |
//
// | TransitRouterSourceAccountId      | string | The account ID of the source network instance.                                                                         | 1906814138**	- |          |
//
// | TransitRouterDestinationResourceId| string | The ID of the destination network instance.                                                                          | tr-attach-bfve1cd4cjp***	- |          |
//
// | TransitRouterDestinationAccountId | string | The account ID of the destination network instance.                                                                       | 1906814138**	- |          |
//
// | Bytes                             | number | The bandwidth.                                                                                     | 100                             |          |
//
// | Packets                           | number | The number of packets.                                                                                     | 100                             |          |
//
// | BytesRate                         | number | The traffic proportion.                                                                                 | 0.2                             |          |
//
// | PacketsLostNoRoute                | number | The packet loss count due to no routing.                                                                             | 2                               |          |
//
// | PacketsLostBlackhole              | number | The packet loss count due to blackhole routing.                                                                           | 4                               |          |
//
// | PacketsLostTTLExpired             | number | The packet loss count due to TTL timeout.                                                                           | 7                               |          |
//
// ---
//
// ## TR flow log - VPN access traffic scenario analysis results.
//
// ### Request parameters
//
// | Name                | Type    | Required | Description                                                                 | Example value                                      | Enum values |
//
// |---------------------|---------|------|----------------------------------------------------------------------|---------------------------------------------|--------|
//
// | NisTrafficRankingId | string  | Yes   | The ID of the network traffic analysis result.                                               | task-6462a7b4c4a54b***	- |        |
//
// | NextToken           | string  | No   | The query token. The value is the NextToken parameter value returned by the previous API call.   | 2A07PfBPlzmmNi/75Qca9SK73UfY48/+WBiREjfVfXqMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | No   | The paging size. Valid values: 1 to 100. Default value: 20.                             | 20                                          |        |
//
// ### Response parameters
//
// | Name                | Type    | Description                                           | Example                                      | Valid values |
//
// |---------------------|---------|------------------------------------------------|---------------------------------------------|--------|
//
// | -                   | object  | RpcResponse                                    |                                             |        |
//
// | RequestId           | string  | The request ID.                                       | 4DAC4BE1-BEEA-5D84-BE06-E1B796F3B941        |        |
//
// | NisTrafficRankingId | string  | The ID of the network traffic analysis result.                           | task-7619ecb1db9148bab9f4                   |        |
//
// | Status              | string  | The status of the node.                                 | Complete                                    |        |
//
// | NextToken           | string  | The token for the next query.                       | LoeJLhK0fsDqYoXkXieZUqB2vWnccJtVnsyKu9KxFFOMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | The paging size. Valid values: 1 to 100. Default value: 20.       | 20                                          |        |
//
// | TotalCount          | integer | The total number of returned entries.                               | 72                                          |        |
//
// | FlowRankingList     | array   | The list of network traffic analysis results.                         |                                             |        |
//
// #### FlowRankingList element structure
//
// | Name                              | Type   | Description                                                                                       | Example                          | Valid values   |
//
// |-----------------------------------|--------|--------------------------------------------------------------------------------------------|---------------------------------|----------|
//
// | Direction                         | string | The traffic direction based on the Alibaba Cloud network resource instance. Valid values:
//
// ● in: Inbound traffic.
//
// ● out: Outbound traffic.             | in                              | -in / -out |
//
// | SourceIp                          | string | The source IP address.
//
// ● This field is returned only when 2-tuple statistics are collected.                                           | 47.92.245.**	- |          |
//
// | SourcePort                        | string | The source port.
//
// ● This field is returned only when 5-tuple statistics are collected.                                          | 5432                            |          |
//
// | DestinationIp                     | string | The destination IP address.
//
// ● This field is returned only when 2-tuple statistics are collected.                                         | 192.168.***.0                   |          |
//
// | DestinationPort                   | string | The destination port.
//
// ● This field is returned only when 5-tuple statistics are collected.                                        | 23                              |          |
//
// | Protocol                          | string | The network protocol.
//
// ● This field is returned only when 5-tuple statistics are collected.                                          | TCP                             |          |
//
// | Dscp                              | string | The differentiated services code point (DSCP).                                                                           | 0                               |          |
//
// | DestinationRegionNo               | string | The destination region ID.                                                                            | cn-hangzhou                     |          |
//
// | SourceRegionNo                    | string | The source region ID.                                                                               | cn-hangzhou                     |          |
//
// | TransitRouterAttachmentId         | string | The network instance connection ID.                                                                          | tr-attach-bfde1cd4cj**	- |          |
//
// | TransitRouterId                   | string | The ID of the transit router instance used for forward routing.                                                                        | tr-2zefvwy2fz3444**	- |          |
//
// | TransitRouterPairAttachmentId     | string | The ID of the transit router peering connection used for forward routing.                                                                | tr-attach-okvj1cd4cjp**	- |          |
//
// | TransitRouterSourceResourceId     | string | The source network instance ID.                                                                            | tr-attach-hvve1cd4cjpj**	- |          |
//
// | TransitRouterSourceAccountId      | string | The account ID of the source network instance.                                                                         | 1906814138**	- |          |
//
// | TransitRouterDestinationResourceId| string | The destination network instance ID.                                                                          | tr-attach-bfve1cd4cjp***	- |          |
//
// | TransitRouterDestinationAccountId | string | The account ID of the destination network instance.                                                                       | 1906814138**	- |          |
//
// | Bytes                             | number | The bandwidth.                                                                                     | 100                             |          |
//
// | Packets                           | number | The number of packets.                                                                                     | 100                             |          |
//
// | BytesRate                         | number | The traffic proportion.                                                                                 | 0.2                             |          |
//
// | PacketsLostNoRoute                | number | The packet loss count due to no route.                                                                             | 2                               |          |
//
// | PacketsLostBlackhole              | number | The packet loss count due to blackhole routing.                                                                           | 4                               |          |
//
// | PacketsLostTTLExpired             | number | The packet loss count due to TTL timeout.                                                                           | 7                               |          |
//
// ---
//
// ## Internet Shared Bandwidth metric analysis (CBWP metric analysis)
//
// ### Request parameters
//
// | Name                | Type    | Required | Description                                                                 | Example                                      | Valid values |
//
// |---------------------|---------|------|----------------------------------------------------------------------|---------------------------------------------|--------|
//
// | NisTrafficRankingId | string  | Yes   | The ID of the network traffic analysis result.                                               | task-6462a7b4c4a54b***	- |        |
//
// | NextToken           | string  | No   | The query token. The value is the NextToken parameter returned by the previous API call.   | 2A07PfBPlzmmNi/75Qca9SK73UfY48/+WBiREjfVfXqMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | No   | The paging size. Valid values: 1 to 100. Default value: 20.                             | 20                                          |        |
//
// ### Response parameters
//
// | Name                | Type    | Description                                           | Example                                      | Valid values |
//
// |---------------------|---------|------------------------------------------------|---------------------------------------------|--------|
//
// | -                   | object  | RpcResponse                                    |                                             |        |
//
// | RequestId           | string  | The request ID.                                       | 4DAC4BE1-BEEA-5D84-BE06-E1B796F3B941        |        |
//
// | NisTrafficRankingId | string  | The ID of the network traffic analysis result.                           | task-7619ecb1db9148bab9f4                   |        |
//
// | Status              | string  | The status of the node.                                 | Complete                                    |        |
//
// | NextToken           | string  | The token for the next query.                       | LoeJLhK0fsDqYoXkXieZUqB2vWnccJtVnsyKu9KxFFOMQxtV8XckOg5lk7F2bhC+ |        |
//
// | MaxResults          | integer | The paging size. Valid values: 1 to 100. Default value: 20.       | 20                                          |        |
//
// | TotalCount          | integer | The total number of returned entries.                               | 72                                          |        |
//
// | FlowRankingList     | array   | The list of network traffic analysis results.                         |                                             |        |
//
// #### FlowRankingList element structure
//
// | Name               | Type   | Description                                                                                               | Example                | Valid values                                                                 |
//
// |--------------------|--------|----------------------------------------------------------------------------------------------------|-----------------------|------------------------------------------------------------------------|
//
// | Direction          | string | The traffic direction based on the Alibaba Cloud network resource instance. Valid values:
//
// ● in: Inbound traffic.
//
// ● out: Outbound traffic.                     | in                    | -in / -out                                                             |
//
// | PublicIpAddress    | string | The public IP address of the attached EIP.                                                                        | 118.31.***.86         |                                                                        |
//
// | InstanceId         | string | The EIP ID attached to the Internet Shared Bandwidth.                                                                          | eip-fb6wzjl9hm***	- |                                                                        |
//
// | BindingResourceType| string | The type of the instance resource attached to the EIP.
//
// ● Valid values:
//
//	○ EIP_ECS: ECS instance
//
//	○ EIP_ENI: Server Load Balancer (SLB) instance
//
//	○ EIP_NAT: NAT gateway
//
//	○ EIP_SLB: elastic network interface controller (NIC) instance
//
//	○ HAVIP_ECS: high-availability (active) virtual IP
//
//	○ TARGET_IP: IP address | EIP_NAT               | EIP_ECS / EIP_ENI / EIP_NAT / EIP_SLB / HAVIP_ECS / TARGET_IP         |
//
// | BindingResourceId  | string | The instance resource attached to the EIP.                                                                             | ngw-ufwerthgvc****	- |                                                                        |
//
// | Bytes              | number | The bandwidth.                                                                                             | 100                   |                                                                        |
//
// | Packets            | number | The number of packets.                                                                                             | 100                   |                                                                        |
//
// @param request - DescribeNisTrafficRankingRequest
//
// @return DescribeNisTrafficRankingResponse
func (client *Client) DescribeNisTrafficRanking(request *DescribeNisTrafficRankingRequest) (_result *DescribeNisTrafficRankingResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeNisTrafficRankingResponse{}
	_body, _err := client.DescribeNisTrafficRankingWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Deprecated: OpenAPI GetInternetTuple is deprecated, please use nis::2021-12-16::GetNisNetworkRanking instead.
//
// Summary:
//
// Retrieves the ranking of public network traffic details at 1-tuple, 2-tuple, and 5-tuple granularities, and supports sorting by metrics such as traffic volume and packet count.
//
// @param tmpReq - GetInternetTupleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetInternetTupleResponse
func (client *Client) GetInternetTupleWithOptions(tmpReq *GetInternetTupleRequest, runtime *dara.RuntimeOptions) (_result *GetInternetTupleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetInternetTupleShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CloudIpList) {
		request.CloudIpListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CloudIpList, dara.String("CloudIpList"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.InstanceList) {
		request.InstanceListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.InstanceList, dara.String("InstanceList"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AccountIds) {
		query["AccountIds"] = request.AccountIds
	}

	if !dara.IsNil(request.BeginTime) {
		query["BeginTime"] = request.BeginTime
	}

	if !dara.IsNil(request.CloudIp) {
		query["CloudIp"] = request.CloudIp
	}

	if !dara.IsNil(request.CloudIpListShrink) {
		query["CloudIpList"] = request.CloudIpListShrink
	}

	if !dara.IsNil(request.CloudIsp) {
		query["CloudIsp"] = request.CloudIsp
	}

	if !dara.IsNil(request.CloudPort) {
		query["CloudPort"] = request.CloudPort
	}

	if !dara.IsNil(request.Direction) {
		query["Direction"] = request.Direction
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.InstanceListShrink) {
		query["InstanceList"] = request.InstanceListShrink
	}

	if !dara.IsNil(request.OrderBy) {
		query["OrderBy"] = request.OrderBy
	}

	if !dara.IsNil(request.OtherCity) {
		query["OtherCity"] = request.OtherCity
	}

	if !dara.IsNil(request.OtherCountry) {
		query["OtherCountry"] = request.OtherCountry
	}

	if !dara.IsNil(request.OtherIp) {
		query["OtherIp"] = request.OtherIp
	}

	if !dara.IsNil(request.OtherIsp) {
		query["OtherIsp"] = request.OtherIsp
	}

	if !dara.IsNil(request.OtherPort) {
		query["OtherPort"] = request.OtherPort
	}

	if !dara.IsNil(request.Protocol) {
		query["Protocol"] = request.Protocol
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Sort) {
		query["Sort"] = request.Sort
	}

	if !dara.IsNil(request.TopN) {
		query["TopN"] = request.TopN
	}

	if !dara.IsNil(request.TupleType) {
		query["TupleType"] = request.TupleType
	}

	if !dara.IsNil(request.UseMultiAccount) {
		query["UseMultiAccount"] = request.UseMultiAccount
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetInternetTuple"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetInternetTupleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Deprecated: OpenAPI GetInternetTuple is deprecated, please use nis::2021-12-16::GetNisNetworkRanking instead.
//
// Summary:
//
// Retrieves the ranking of public network traffic details at 1-tuple, 2-tuple, and 5-tuple granularities, and supports sorting by metrics such as traffic volume and packet count.
//
// @param request - GetInternetTupleRequest
//
// @return GetInternetTupleResponse
// Deprecated
func (client *Client) GetInternetTuple(request *GetInternetTupleRequest) (_result *GetInternetTupleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetInternetTupleResponse{}
	_body, _err := client.GetInternetTupleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Deprecated: OpenAPI GetNatTopN is deprecated, please use nis::2021-12-16::GetNisNetworkRanking instead.
//
// Summary:
//
// Retrieves the real-time SNAT forwarding data rankings for a NAT gateway.
//
// @param request - GetNatTopNRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetNatTopNResponse
func (client *Client) GetNatTopNWithOptions(request *GetNatTopNRequest, runtime *dara.RuntimeOptions) (_result *GetNatTopNResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BeginTime) {
		query["BeginTime"] = request.BeginTime
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Ip) {
		query["Ip"] = request.Ip
	}

	if !dara.IsNil(request.NatGatewayId) {
		query["NatGatewayId"] = request.NatGatewayId
	}

	if !dara.IsNil(request.OrderBy) {
		query["OrderBy"] = request.OrderBy
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TopN) {
		query["TopN"] = request.TopN
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetNatTopN"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetNatTopNResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Deprecated: OpenAPI GetNatTopN is deprecated, please use nis::2021-12-16::GetNisNetworkRanking instead.
//
// Summary:
//
// Retrieves the real-time SNAT forwarding data rankings for a NAT gateway.
//
// @param request - GetNatTopNRequest
//
// @return GetNatTopNResponse
// Deprecated
func (client *Client) GetNatTopN(request *GetNatTopNRequest) (_result *GetNatTopNResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetNatTopNResponse{}
	_body, _err := client.GetNatTopNWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Calls the GetNetworkReachableAnalysis operation to obtain the results of a network reachability analysis task.
//
// Description:
//
// *GetNetworkReachableAnalysis*	- is an asynchronous operation. The system returns a task ID, but the network reachability analysis result has not been obtained yet because the background task is still in progress. You can query the status of the network reachability analysis task:
//
// - When the network reachability analysis task is in the **init*	- state, the task is in progress.
//
// - When the network reachability analysis task is in the **finish*	- state, the task is complete and you can obtain the results.
//
// @param request - GetNetworkReachableAnalysisRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetNetworkReachableAnalysisResponse
func (client *Client) GetNetworkReachableAnalysisWithOptions(request *GetNetworkReachableAnalysisRequest, runtime *dara.RuntimeOptions) (_result *GetNetworkReachableAnalysisResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.NetworkReachableAnalysisId) {
		query["NetworkReachableAnalysisId"] = request.NetworkReachableAnalysisId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetNetworkReachableAnalysis"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetNetworkReachableAnalysisResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Calls the GetNetworkReachableAnalysis operation to obtain the results of a network reachability analysis task.
//
// Description:
//
// *GetNetworkReachableAnalysis*	- is an asynchronous operation. The system returns a task ID, but the network reachability analysis result has not been obtained yet because the background task is still in progress. You can query the status of the network reachability analysis task:
//
// - When the network reachability analysis task is in the **init*	- state, the task is in progress.
//
// - When the network reachability analysis task is in the **finish*	- state, the task is complete and you can obtain the results.
//
// @param request - GetNetworkReachableAnalysisRequest
//
// @return GetNetworkReachableAnalysisResponse
func (client *Client) GetNetworkReachableAnalysis(request *GetNetworkReachableAnalysisRequest) (_result *GetNetworkReachableAnalysisResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetNetworkReachableAnalysisResponse{}
	_body, _err := client.GetNetworkReachableAnalysisWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves detailed metric trends for monitoring metrics in specified Network Intelligence Service (NIS) network analysis scenarios, including metric trends for traffic metrics in network traffic analysis scenarios and metric trends for performance metrics in performance observation scenarios.
//
// Description:
//
// Synchronization description for data query results:
//
// - API data is synchronized every 6 hours. Current network analysis data can be queried only after 6 hours.
//
// Supported analysis scenarios:
//
// - Cross-zone internal network performance observation dashboard scenario
//
// - Cross-region internal network performance observation dashboard scenario
//
// ## Cross-zone internal network performance observation dashboard scenario
//
// **Description**
//
// -   If the query time span exceeds 5 days, the query result returns one data point per day.
//
// -   If the query time span exceeds 1 day, the query result returns one data point per hour.
//
// -   If the query time span is less than 1 day, the query result returns one data point every 5 minutes.
//
// ### **Request parameters**
//
// | **Name*	- | **Type*	- | **Required*	- | **Description*	- |
//
// | --- | --- | --- | --- |
//
// | RegionNo | string | Yes | The Alibaba Cloud region. |
//
// | ResourceType | string | Yes | Set the value to **IntranetProbing**, which specifies that cross-zone performance monitoring trends are queried. |
//
// | MetricName | string | Yes | The metric whose trends you want to query. Set the value to **rtt**, which specifies the round-trip time (RTT) of the probe. |
//
// | Dimensions | object[\\] | Yes | The filter conditions. |
//
// | \\-Name | string | Yes | The filter condition. Valid values:
//
//   - **SourceZone**: the source zone of the probe. This parameter is required.
//
//   - **DestinationZone**: the destination zone of the probe. This parameter is required. |
//
// | \\-Value | string | Yes | The value of the filter condition. Examples:
//
//   - SourceZone: cn-hangzhou-j
//
//   - DestinationZone: cn-hangzhou-k |
//
// ### **Response parameters**
//
// | **Name*	- | **Type*	- | **Description*	- |
//
// | --- | --- | --- |
//
// | RequestId | string | The request ID. |
//
// | Data | object | The cloud network metric trends data object. |
//
// | Metrics | array | The metric trends collection. |
//
// | \\-TimeStamp | long | The UNIX timestamp in milliseconds. |
//
// | \\-Value | double | The metric value corresponding to the **MetricName*	- request parameter. |
//
// | Unit | String | The unit of the **Value*	- parameter. |
//
// ## **Cross-region internal network performance observation dashboard scenario**
//
// **Description**
//
// -   If the query time span exceeds 5 days, the query result returns one data point per day.
//
// -   If the query time span exceeds 1 day, the query result returns one data point per hour.
//
// -   If the query time span is less than 1 day, the query result returns one data point every 5 minutes.
//
// ### **Request parameters**
//
// | **Name*	- | **Type*	- | **Required*	- | **Description*	- |
//
// | --- | --- | --- | --- |
//
// | RegionNo | string | Yes | The Alibaba Cloud region. |
//
// | ResourceType | string | Yes | Set the value to **IntranetProbing**, which specifies that cross-region performance observation rankings are queried. |
//
// | Direction | string | Yes | The probe direction. Valid values:
//
//   - **in**: probes destined for the region specified by RegionNo.
//
//   - **out**: probes originating from the region specified by RegionNo. |
//
// | MetricName | string | Yes | The metric whose trends you want to query. Set the value to **rtt**, which specifies the round-trip time (RTT) of the probe. |
//
// | Dimensions | object[\\] | No | The filter conditions. |
//
// | \\-Name | string | No | The filter condition. Set the value to **DestinationRegionNo**, which specifies the destination region of the probe. This parameter is required. |
//
// | \\-Value | string | No | The ID of the destination region. Example: DestinationRegionNo: cn-shenzhen. |
//
// ### **Response parameters**
//
// | **Name*	- | **Type*	- | **Description*	- |
//
// | --- | --- | --- |
//
// | RequestId | string | The request ID. |
//
// | Data | object | The cloud network metric trends data object. |
//
// | Metrics | array | The metric trends collection. |
//
// | \\-TimeStamp | long | The UNIX timestamp in milliseconds. |
//
// | \\-Value | double | The metric value corresponding to the **MetricName*	- request parameter. |
//
// | Unit | String | The unit of the **Value*	- parameter. |
//
// @param tmpReq - GetNisNetworkMetricsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetNisNetworkMetricsResponse
func (client *Client) GetNisNetworkMetricsWithOptions(tmpReq *GetNisNetworkMetricsRequest, runtime *dara.RuntimeOptions) (_result *GetNisNetworkMetricsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetNisNetworkMetricsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Dimensions) {
		request.DimensionsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Dimensions, dara.String("Dimensions"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AccountIds) {
		query["AccountIds"] = request.AccountIds
	}

	if !dara.IsNil(request.BeginTime) {
		query["BeginTime"] = request.BeginTime
	}

	if !dara.IsNil(request.DimensionsShrink) {
		query["Dimensions"] = request.DimensionsShrink
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.MetricName) {
		query["MetricName"] = request.MetricName
	}

	if !dara.IsNil(request.RegionNo) {
		query["RegionNo"] = request.RegionNo
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.ScanBy) {
		query["ScanBy"] = request.ScanBy
	}

	if !dara.IsNil(request.StepMinutes) {
		query["StepMinutes"] = request.StepMinutes
	}

	if !dara.IsNil(request.UseCrossAccount) {
		query["UseCrossAccount"] = request.UseCrossAccount
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetNisNetworkMetrics"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetNisNetworkMetricsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves detailed metric trends for monitoring metrics in specified Network Intelligence Service (NIS) network analysis scenarios, including metric trends for traffic metrics in network traffic analysis scenarios and metric trends for performance metrics in performance observation scenarios.
//
// Description:
//
// Synchronization description for data query results:
//
// - API data is synchronized every 6 hours. Current network analysis data can be queried only after 6 hours.
//
// Supported analysis scenarios:
//
// - Cross-zone internal network performance observation dashboard scenario
//
// - Cross-region internal network performance observation dashboard scenario
//
// ## Cross-zone internal network performance observation dashboard scenario
//
// **Description**
//
// -   If the query time span exceeds 5 days, the query result returns one data point per day.
//
// -   If the query time span exceeds 1 day, the query result returns one data point per hour.
//
// -   If the query time span is less than 1 day, the query result returns one data point every 5 minutes.
//
// ### **Request parameters**
//
// | **Name*	- | **Type*	- | **Required*	- | **Description*	- |
//
// | --- | --- | --- | --- |
//
// | RegionNo | string | Yes | The Alibaba Cloud region. |
//
// | ResourceType | string | Yes | Set the value to **IntranetProbing**, which specifies that cross-zone performance monitoring trends are queried. |
//
// | MetricName | string | Yes | The metric whose trends you want to query. Set the value to **rtt**, which specifies the round-trip time (RTT) of the probe. |
//
// | Dimensions | object[\\] | Yes | The filter conditions. |
//
// | \\-Name | string | Yes | The filter condition. Valid values:
//
//   - **SourceZone**: the source zone of the probe. This parameter is required.
//
//   - **DestinationZone**: the destination zone of the probe. This parameter is required. |
//
// | \\-Value | string | Yes | The value of the filter condition. Examples:
//
//   - SourceZone: cn-hangzhou-j
//
//   - DestinationZone: cn-hangzhou-k |
//
// ### **Response parameters**
//
// | **Name*	- | **Type*	- | **Description*	- |
//
// | --- | --- | --- |
//
// | RequestId | string | The request ID. |
//
// | Data | object | The cloud network metric trends data object. |
//
// | Metrics | array | The metric trends collection. |
//
// | \\-TimeStamp | long | The UNIX timestamp in milliseconds. |
//
// | \\-Value | double | The metric value corresponding to the **MetricName*	- request parameter. |
//
// | Unit | String | The unit of the **Value*	- parameter. |
//
// ## **Cross-region internal network performance observation dashboard scenario**
//
// **Description**
//
// -   If the query time span exceeds 5 days, the query result returns one data point per day.
//
// -   If the query time span exceeds 1 day, the query result returns one data point per hour.
//
// -   If the query time span is less than 1 day, the query result returns one data point every 5 minutes.
//
// ### **Request parameters**
//
// | **Name*	- | **Type*	- | **Required*	- | **Description*	- |
//
// | --- | --- | --- | --- |
//
// | RegionNo | string | Yes | The Alibaba Cloud region. |
//
// | ResourceType | string | Yes | Set the value to **IntranetProbing**, which specifies that cross-region performance observation rankings are queried. |
//
// | Direction | string | Yes | The probe direction. Valid values:
//
//   - **in**: probes destined for the region specified by RegionNo.
//
//   - **out**: probes originating from the region specified by RegionNo. |
//
// | MetricName | string | Yes | The metric whose trends you want to query. Set the value to **rtt**, which specifies the round-trip time (RTT) of the probe. |
//
// | Dimensions | object[\\] | No | The filter conditions. |
//
// | \\-Name | string | No | The filter condition. Set the value to **DestinationRegionNo**, which specifies the destination region of the probe. This parameter is required. |
//
// | \\-Value | string | No | The ID of the destination region. Example: DestinationRegionNo: cn-shenzhen. |
//
// ### **Response parameters**
//
// | **Name*	- | **Type*	- | **Description*	- |
//
// | --- | --- | --- |
//
// | RequestId | string | The request ID. |
//
// | Data | object | The cloud network metric trends data object. |
//
// | Metrics | array | The metric trends collection. |
//
// | \\-TimeStamp | long | The UNIX timestamp in milliseconds. |
//
// | \\-Value | double | The metric value corresponding to the **MetricName*	- request parameter. |
//
// | Unit | String | The unit of the **Value*	- parameter. |
//
// @param request - GetNisNetworkMetricsRequest
//
// @return GetNisNetworkMetricsResponse
func (client *Client) GetNisNetworkMetrics(request *GetNisNetworkMetricsRequest) (_result *GetNisNetworkMetricsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetNisNetworkMetricsResponse{}
	_body, _err := client.GetNisNetworkMetricsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Ranks and analyzes traffic flowing through different cloud network resources and sorts probing metrics for Alibaba Cloud performance observability by using sorting algorithms and data processing capabilities to help you quickly identify network bottlenecks, optimize resource allocation, and improve overall network efficiency.
//
// Description:
//
// Supported analysis scenarios:
//
// - Internet performance observability dashboard scenario
//
// - Cross-zone internal network performance observability dashboard scenario
//
// - Cross-region internal network performance observability dashboard scenario
//
// ## Internet performance observability dashboard scenario
//
// **Note**
//
// You do not need to specify a time. The latest probing results are queried.
//
// ### **Request parameters**
//
// | **Name*	- | **Type*	- | **Required*	- | **Description*	- |
//
// | --- | --- | --- | --- |
//
// | RegionNo | string | Yes | The Alibaba Cloud region where the probing source is located. |
//
// | ResourceType | string | Yes | Set the value to **InternetProbing**, which indicates querying the Internet performance observability rankings. |
//
// | Direction | string | Yes | Set the value to **out**, which indicates that the probing direction is outbound traffic. |
//
// | GroupBy | string | Yes | The dimension for metric ranking. Valid values: - **Country**: the probed country. - **CountryIsp**: the probed country and ISP. - **Province**: the probed province. - **ProvinceIsp**: the probed province and ISP. |
//
// | OrderBy | string | Yes | The metric to be ranked. Set the value to **rtt**, which indicates the probed round-trip time (RTT). |
//
// | Filter | object[\\] | No | The filter conditions. |
//
// | \\-Name | string | No | The filter condition. Valid values:
//
//   - **Country**: the probed country.
//
//   - **Province**: the probed province.
//
// - **Isp**: the probed ISP. |
//
// | \\-Value | string | No | The value of the filter condition. |
//
// ### **Response parameters**
//
// | **Name*	- | **Type*	- | **Description*	- |
//
// | --- | --- | --- |
//
// | RequestId | string | The request ID. |
//
// | Data | array | The collection of cloud network metric ranking data. |
//
// | Country | string | The probed country. |
//
// | Province | string | The probed province. |
//
// | Isp | string | The probed ISP. |
//
// | RTT | double | The probed RTT. Unit: ms. |
//
// ## Cross-zone internal network performance observability dashboard scenario
//
// **Note**
//
// The maximum query time span is 1 hour.
//
// ### **Request parameters**
//
// | **Name*	- | **Type*	- | **Required*	- | **Description*	- |
//
// | --- | --- | --- | --- |
//
// | RegionNo | string | Yes | The Alibaba Cloud region. |
//
// | ResourceType | string | Yes | Set the value to **IntranetProbing**, which indicates querying the cross-zone performance observability rankings. |
//
// | Direction | string | Yes | Because the probing source or destination must be specified in the **Filter*	- parameter, the direction is already determined. Therefore, specifying **in*	- or **out*	- has no effect. |
//
// | GroupBy | string | Yes | The dimension for metric ranking. Set the value to **ZonePair**, which indicates aggregation and analysis by zone pair. |
//
// | OrderBy | string | Yes | The metric to be ranked. Set the value to **rtt**, which indicates the probed RTT. |
//
// | Filter | object[\\] | Yes | The filter conditions. |
//
// | \\-Name | string | Yes | The filter condition. Valid values:
//
//   - **SourceZone**: the source zone for probing.
//
//   - **DestinationZone**: the destination zone for probing.
//
//     **Note:*	- You must specify at least one of **SourceZone*	- and **DestinationZone**. |
//
// | \\-Value | string | Yes | The value of the filter condition. |
//
// ### **Response parameters**
//
// | **Name*	- | **Type*	- | **Description*	- |
//
// | --- | --- | --- |
//
// | RequestId | string | The request ID. |
//
// | Data | array | The collection of cloud network metric ranking data. |
//
// | SourceZone | string | The source zone for probing. |
//
// | DestinationZone | string | The destination zone for probing. |
//
// | RTT | double | The probed RTT. Unit: ms. |
//
// ## **Cross-region internal network performance observability dashboard scenario**
//
// **Note**
//
// The maximum query time span is 24 hours. If no time span is specified, the data of the last 1 hour is queried by default.
//
// ### **Request parameters**
//
// | **Name*	- | **Type*	- | **Required*	- | **Description*	- |
//
// | --- | --- | --- | --- |
//
// | RegionNo | string | Yes | The Alibaba Cloud region. |
//
// | ResourceType | string | Yes | Set the value to **IntranetProbing**, which indicates querying the cross-region performance observability rankings. |
//
// | Direction | string | Yes | The probing direction. Valid values: - **in**: probing with RegionNo as the destination. - **out**: probing with RegionNo as the source. |
//
// | GroupBy | string | Yes | The dimension for metric ranking. Set the value to **RegionPair**, which indicates aggregation and analysis by region pair. |
//
// | OrderBy | string | Yes | The metric to be ranked. Set the value to **rtt**, which indicates the probed RTT. |
//
// | Filter | object[\\] | No | The filter conditions. |
//
// | \\-Name | string | No | The filter condition. Set the value to **DestinationRegionNo**. When **Direction*	- is set to **out**, you can specify this parameter to indicate the destination region for probing. |
//
// | \\-Value | string | No | The destination region. |
//
// ### **Response parameters**
//
// | **Name*	- | **Type*	- | **Description*	- |
//
// | --- | --- | --- |
//
// | RequestId | string | The request ID. |
//
// | Data | array | The collection of cloud network metric ranking data. |
//
// | RegionNo | string | The source region for probing. |
//
// | DestinationRegionNo | string | The destination region for probing. |
//
// | RTT | double | The probed RTT. Unit: ms. |
//
// @param tmpReq - GetNisNetworkRankingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetNisNetworkRankingResponse
func (client *Client) GetNisNetworkRankingWithOptions(tmpReq *GetNisNetworkRankingRequest, runtime *dara.RuntimeOptions) (_result *GetNisNetworkRankingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetNisNetworkRankingShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Filter) {
		request.FilterShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Filter, dara.String("Filter"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AccountIds) {
		query["AccountIds"] = request.AccountIds
	}

	if !dara.IsNil(request.BeginTime) {
		query["BeginTime"] = request.BeginTime
	}

	if !dara.IsNil(request.Direction) {
		query["Direction"] = request.Direction
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.FilterShrink) {
		query["Filter"] = request.FilterShrink
	}

	if !dara.IsNil(request.GroupBy) {
		query["GroupBy"] = request.GroupBy
	}

	if !dara.IsNil(request.OrderBy) {
		query["OrderBy"] = request.OrderBy
	}

	if !dara.IsNil(request.RegionNo) {
		query["RegionNo"] = request.RegionNo
	}

	if !dara.IsNil(request.ResourceType) {
		query["ResourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.Sort) {
		query["Sort"] = request.Sort
	}

	if !dara.IsNil(request.TopN) {
		query["TopN"] = request.TopN
	}

	if !dara.IsNil(request.UseCrossAccount) {
		query["UseCrossAccount"] = request.UseCrossAccount
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetNisNetworkRanking"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetNisNetworkRankingResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Ranks and analyzes traffic flowing through different cloud network resources and sorts probing metrics for Alibaba Cloud performance observability by using sorting algorithms and data processing capabilities to help you quickly identify network bottlenecks, optimize resource allocation, and improve overall network efficiency.
//
// Description:
//
// Supported analysis scenarios:
//
// - Internet performance observability dashboard scenario
//
// - Cross-zone internal network performance observability dashboard scenario
//
// - Cross-region internal network performance observability dashboard scenario
//
// ## Internet performance observability dashboard scenario
//
// **Note**
//
// You do not need to specify a time. The latest probing results are queried.
//
// ### **Request parameters**
//
// | **Name*	- | **Type*	- | **Required*	- | **Description*	- |
//
// | --- | --- | --- | --- |
//
// | RegionNo | string | Yes | The Alibaba Cloud region where the probing source is located. |
//
// | ResourceType | string | Yes | Set the value to **InternetProbing**, which indicates querying the Internet performance observability rankings. |
//
// | Direction | string | Yes | Set the value to **out**, which indicates that the probing direction is outbound traffic. |
//
// | GroupBy | string | Yes | The dimension for metric ranking. Valid values: - **Country**: the probed country. - **CountryIsp**: the probed country and ISP. - **Province**: the probed province. - **ProvinceIsp**: the probed province and ISP. |
//
// | OrderBy | string | Yes | The metric to be ranked. Set the value to **rtt**, which indicates the probed round-trip time (RTT). |
//
// | Filter | object[\\] | No | The filter conditions. |
//
// | \\-Name | string | No | The filter condition. Valid values:
//
//   - **Country**: the probed country.
//
//   - **Province**: the probed province.
//
// - **Isp**: the probed ISP. |
//
// | \\-Value | string | No | The value of the filter condition. |
//
// ### **Response parameters**
//
// | **Name*	- | **Type*	- | **Description*	- |
//
// | --- | --- | --- |
//
// | RequestId | string | The request ID. |
//
// | Data | array | The collection of cloud network metric ranking data. |
//
// | Country | string | The probed country. |
//
// | Province | string | The probed province. |
//
// | Isp | string | The probed ISP. |
//
// | RTT | double | The probed RTT. Unit: ms. |
//
// ## Cross-zone internal network performance observability dashboard scenario
//
// **Note**
//
// The maximum query time span is 1 hour.
//
// ### **Request parameters**
//
// | **Name*	- | **Type*	- | **Required*	- | **Description*	- |
//
// | --- | --- | --- | --- |
//
// | RegionNo | string | Yes | The Alibaba Cloud region. |
//
// | ResourceType | string | Yes | Set the value to **IntranetProbing**, which indicates querying the cross-zone performance observability rankings. |
//
// | Direction | string | Yes | Because the probing source or destination must be specified in the **Filter*	- parameter, the direction is already determined. Therefore, specifying **in*	- or **out*	- has no effect. |
//
// | GroupBy | string | Yes | The dimension for metric ranking. Set the value to **ZonePair**, which indicates aggregation and analysis by zone pair. |
//
// | OrderBy | string | Yes | The metric to be ranked. Set the value to **rtt**, which indicates the probed RTT. |
//
// | Filter | object[\\] | Yes | The filter conditions. |
//
// | \\-Name | string | Yes | The filter condition. Valid values:
//
//   - **SourceZone**: the source zone for probing.
//
//   - **DestinationZone**: the destination zone for probing.
//
//     **Note:*	- You must specify at least one of **SourceZone*	- and **DestinationZone**. |
//
// | \\-Value | string | Yes | The value of the filter condition. |
//
// ### **Response parameters**
//
// | **Name*	- | **Type*	- | **Description*	- |
//
// | --- | --- | --- |
//
// | RequestId | string | The request ID. |
//
// | Data | array | The collection of cloud network metric ranking data. |
//
// | SourceZone | string | The source zone for probing. |
//
// | DestinationZone | string | The destination zone for probing. |
//
// | RTT | double | The probed RTT. Unit: ms. |
//
// ## **Cross-region internal network performance observability dashboard scenario**
//
// **Note**
//
// The maximum query time span is 24 hours. If no time span is specified, the data of the last 1 hour is queried by default.
//
// ### **Request parameters**
//
// | **Name*	- | **Type*	- | **Required*	- | **Description*	- |
//
// | --- | --- | --- | --- |
//
// | RegionNo | string | Yes | The Alibaba Cloud region. |
//
// | ResourceType | string | Yes | Set the value to **IntranetProbing**, which indicates querying the cross-region performance observability rankings. |
//
// | Direction | string | Yes | The probing direction. Valid values: - **in**: probing with RegionNo as the destination. - **out**: probing with RegionNo as the source. |
//
// | GroupBy | string | Yes | The dimension for metric ranking. Set the value to **RegionPair**, which indicates aggregation and analysis by region pair. |
//
// | OrderBy | string | Yes | The metric to be ranked. Set the value to **rtt**, which indicates the probed RTT. |
//
// | Filter | object[\\] | No | The filter conditions. |
//
// | \\-Name | string | No | The filter condition. Set the value to **DestinationRegionNo**. When **Direction*	- is set to **out**, you can specify this parameter to indicate the destination region for probing. |
//
// | \\-Value | string | No | The destination region. |
//
// ### **Response parameters**
//
// | **Name*	- | **Type*	- | **Description*	- |
//
// | --- | --- | --- |
//
// | RequestId | string | The request ID. |
//
// | Data | array | The collection of cloud network metric ranking data. |
//
// | RegionNo | string | The source region for probing. |
//
// | DestinationRegionNo | string | The destination region for probing. |
//
// | RTT | double | The probed RTT. Unit: ms. |
//
// @param request - GetNisNetworkRankingRequest
//
// @return GetNisNetworkRankingResponse
func (client *Client) GetNisNetworkRanking(request *GetNisNetworkRankingRequest) (_result *GetNisNetworkRankingResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetNisNetworkRankingResponse{}
	_body, _err := client.GetNisNetworkRankingWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the metric trends of network traffic analysis.
//
// @param tmpReq - GetNisTrafficMetricsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetNisTrafficMetricsResponse
func (client *Client) GetNisTrafficMetricsWithOptions(tmpReq *GetNisTrafficMetricsRequest, runtime *dara.RuntimeOptions) (_result *GetNisTrafficMetricsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetNisTrafficMetricsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Filter) {
		request.FilterShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Filter, dara.String("Filter"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.BeginTime) {
		query["BeginTime"] = request.BeginTime
	}

	if !dara.IsNil(request.Direction) {
		query["Direction"] = request.Direction
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.FilterShrink) {
		query["Filter"] = request.FilterShrink
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.MetricName) {
		query["MetricName"] = request.MetricName
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RegionNo) {
		query["RegionNo"] = request.RegionNo
	}

	if !dara.IsNil(request.ScanBy) {
		query["ScanBy"] = request.ScanBy
	}

	if !dara.IsNil(request.StepMinutes) {
		query["StepMinutes"] = request.StepMinutes
	}

	if !dara.IsNil(request.StorageInterval) {
		query["StorageInterval"] = request.StorageInterval
	}

	if !dara.IsNil(request.TrafficAnalyzerId) {
		query["TrafficAnalyzerId"] = request.TrafficAnalyzerId
	}

	if !dara.IsNil(request.TrafficScenario) {
		query["TrafficScenario"] = request.TrafficScenario
	}

	if !dara.IsNil(request.TupleDimension) {
		query["TupleDimension"] = request.TupleDimension
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetNisTrafficMetrics"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetNisTrafficMetricsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the metric trends of network traffic analysis.
//
// @param request - GetNisTrafficMetricsRequest
//
// @return GetNisTrafficMetricsResponse
func (client *Client) GetNisTrafficMetrics(request *GetNisTrafficMetricsRequest) (_result *GetNisTrafficMetricsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetNisTrafficMetricsResponse{}
	_body, _err := client.GetNisTrafficMetricsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Deprecated: OpenAPI GetTransitRouterFlowTopN is deprecated, please use nis::2021-12-16::GetNisNetworkRanking instead.
//
// Summary:
//
// Queries the ranking of cross-region traffic details. The query covers 1-tuple, 2-tuple, and 5-tuple granularities and supports sorting by metrics such as traffic volume and packet count.
//
// @param tmpReq - GetTransitRouterFlowTopNRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTransitRouterFlowTopNResponse
func (client *Client) GetTransitRouterFlowTopNWithOptions(tmpReq *GetTransitRouterFlowTopNRequest, runtime *dara.RuntimeOptions) (_result *GetTransitRouterFlowTopNResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetTransitRouterFlowTopNShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.AccountIds) {
		request.AccountIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.AccountIds, dara.String("AccountIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AccountIdsShrink) {
		query["AccountIds"] = request.AccountIdsShrink
	}

	if !dara.IsNil(request.BandwithPackageId) {
		query["BandwithPackageId"] = request.BandwithPackageId
	}

	if !dara.IsNil(request.BeginTime) {
		query["BeginTime"] = request.BeginTime
	}

	if !dara.IsNil(request.CenId) {
		query["CenId"] = request.CenId
	}

	if !dara.IsNil(request.Direction) {
		query["Direction"] = request.Direction
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.GroupBy) {
		query["GroupBy"] = request.GroupBy
	}

	if !dara.IsNil(request.OrderBy) {
		query["OrderBy"] = request.OrderBy
	}

	if !dara.IsNil(request.OtherIp) {
		query["OtherIp"] = request.OtherIp
	}

	if !dara.IsNil(request.OtherPort) {
		query["OtherPort"] = request.OtherPort
	}

	if !dara.IsNil(request.OtherRegion) {
		query["OtherRegion"] = request.OtherRegion
	}

	if !dara.IsNil(request.Protocol) {
		query["Protocol"] = request.Protocol
	}

	if !dara.IsNil(request.Sort) {
		query["Sort"] = request.Sort
	}

	if !dara.IsNil(request.ThisIp) {
		query["ThisIp"] = request.ThisIp
	}

	if !dara.IsNil(request.ThisPort) {
		query["ThisPort"] = request.ThisPort
	}

	if !dara.IsNil(request.ThisRegion) {
		query["ThisRegion"] = request.ThisRegion
	}

	if !dara.IsNil(request.TopN) {
		query["TopN"] = request.TopN
	}

	if !dara.IsNil(request.UseMultiAccount) {
		query["UseMultiAccount"] = request.UseMultiAccount
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTransitRouterFlowTopN"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTransitRouterFlowTopNResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Deprecated: OpenAPI GetTransitRouterFlowTopN is deprecated, please use nis::2021-12-16::GetNisNetworkRanking instead.
//
// Summary:
//
// Queries the ranking of cross-region traffic details. The query covers 1-tuple, 2-tuple, and 5-tuple granularities and supports sorting by metrics such as traffic volume and packet count.
//
// @param request - GetTransitRouterFlowTopNRequest
//
// @return GetTransitRouterFlowTopNResponse
// Deprecated
func (client *Client) GetTransitRouterFlowTopN(request *GetTransitRouterFlowTopNRequest) (_result *GetTransitRouterFlowTopNResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetTransitRouterFlowTopNResponse{}
	_body, _err := client.GetTransitRouterFlowTopNWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Deprecated: OpenAPI GetVbrFlowTopN is deprecated, please use nis::2021-12-16::GetNisNetworkRanking instead.
//
// Summary:
//
// Queries the ranking of hybrid cloud traffic details. The ranking covers 1-tuple, 2-tuple, and 5-tuple granularities and supports sorting by metrics such as traffic volume and packet count.
//
// @param tmpReq - GetVbrFlowTopNRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetVbrFlowTopNResponse
func (client *Client) GetVbrFlowTopNWithOptions(tmpReq *GetVbrFlowTopNRequest, runtime *dara.RuntimeOptions) (_result *GetVbrFlowTopNResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetVbrFlowTopNShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.AccountIds) {
		request.AccountIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.AccountIds, dara.String("AccountIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AccountIdsShrink) {
		query["AccountIds"] = request.AccountIdsShrink
	}

	if !dara.IsNil(request.AttachmentId) {
		query["AttachmentId"] = request.AttachmentId
	}

	if !dara.IsNil(request.BeginTime) {
		query["BeginTime"] = request.BeginTime
	}

	if !dara.IsNil(request.CenId) {
		query["CenId"] = request.CenId
	}

	if !dara.IsNil(request.CloudIp) {
		query["CloudIp"] = request.CloudIp
	}

	if !dara.IsNil(request.CloudPort) {
		query["CloudPort"] = request.CloudPort
	}

	if !dara.IsNil(request.Direction) {
		query["Direction"] = request.Direction
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.GroupBy) {
		query["GroupBy"] = request.GroupBy
	}

	if !dara.IsNil(request.OrderBy) {
		query["OrderBy"] = request.OrderBy
	}

	if !dara.IsNil(request.OtherIp) {
		query["OtherIp"] = request.OtherIp
	}

	if !dara.IsNil(request.OtherPort) {
		query["OtherPort"] = request.OtherPort
	}

	if !dara.IsNil(request.Protocol) {
		query["Protocol"] = request.Protocol
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Sort) {
		query["Sort"] = request.Sort
	}

	if !dara.IsNil(request.TopN) {
		query["TopN"] = request.TopN
	}

	if !dara.IsNil(request.UseMultiAccount) {
		query["UseMultiAccount"] = request.UseMultiAccount
	}

	if !dara.IsNil(request.VirtualBorderRouterId) {
		query["VirtualBorderRouterId"] = request.VirtualBorderRouterId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetVbrFlowTopN"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetVbrFlowTopNResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Deprecated: OpenAPI GetVbrFlowTopN is deprecated, please use nis::2021-12-16::GetNisNetworkRanking instead.
//
// Summary:
//
// Queries the ranking of hybrid cloud traffic details. The ranking covers 1-tuple, 2-tuple, and 5-tuple granularities and supports sorting by metrics such as traffic volume and packet count.
//
// @param request - GetVbrFlowTopNRequest
//
// @return GetVbrFlowTopNResponse
// Deprecated
func (client *Client) GetVbrFlowTopN(request *GetVbrFlowTopNRequest) (_result *GetVbrFlowTopNResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetVbrFlowTopNResponse{}
	_body, _err := client.GetVbrFlowTopNWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of product types for inspection objects.
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListNisInspectionResourceTypeResponse
func (client *Client) ListNisInspectionResourceTypeWithOptions(runtime *dara.RuntimeOptions) (_result *ListNisInspectionResourceTypeResponse, _err error) {
	req := &openapiutil.OpenApiRequest{}
	params := &openapiutil.Params{
		Action:      dara.String("ListNisInspectionResourceType"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListNisInspectionResourceTypeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of product types for inspection objects.
//
// @return ListNisInspectionResourceTypeResponse
func (client *Client) ListNisInspectionResourceType() (_result *ListNisInspectionResourceTypeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListNisInspectionResourceTypeResponse{}
	_body, _err := client.ListNisInspectionResourceTypeWithOptions(runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries inspection task reports.
//
// @param request - ListNisInspectionTaskReportsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListNisInspectionTaskReportsResponse
func (client *Client) ListNisInspectionTaskReportsWithOptions(request *ListNisInspectionTaskReportsRequest, runtime *dara.RuntimeOptions) (_result *ListNisInspectionTaskReportsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InspectionTaskId) {
		query["InspectionTaskId"] = request.InspectionTaskId
	}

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
		Action:      dara.String("ListNisInspectionTaskReports"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListNisInspectionTaskReportsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries inspection task reports.
//
// @param request - ListNisInspectionTaskReportsRequest
//
// @return ListNisInspectionTaskReportsResponse
func (client *Client) ListNisInspectionTaskReports(request *ListNisInspectionTaskReportsRequest) (_result *ListNisInspectionTaskReportsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListNisInspectionTaskReportsResponse{}
	_body, _err := client.ListNisInspectionTaskReportsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists network inspection tasks.
//
// @param request - ListNisInspectionTasksRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListNisInspectionTasksResponse
func (client *Client) ListNisInspectionTasksWithOptions(request *ListNisInspectionTasksRequest, runtime *dara.RuntimeOptions) (_result *ListNisInspectionTasksResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InspectionName) {
		query["InspectionName"] = request.InspectionName
	}

	if !dara.IsNil(request.InspectionProject) {
		query["InspectionProject"] = request.InspectionProject
	}

	if !dara.IsNil(request.InspectionTaskId) {
		query["InspectionTaskId"] = request.InspectionTaskId
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListNisInspectionTasks"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListNisInspectionTasksResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists network inspection tasks.
//
// @param request - ListNisInspectionTasksRequest
//
// @return ListNisInspectionTasksResponse
func (client *Client) ListNisInspectionTasks(request *ListNisInspectionTasksRequest) (_result *ListNisInspectionTasksResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListNisInspectionTasksResponse{}
	_body, _err := client.ListNisInspectionTasksWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询数据源信息
//
// Description:
//
// 调用本接口，查询当前账号下指定分析器或数据源的映射信息。
//
// `TrafficAnalyzerId` 和 `DataSourceId` 至少填写一个。即使指定了 `MappingId` 或 `MappingName`，也需要满足这一条件。
//
// 多个有效筛选条件按“且”的关系组合，ID、地域、类型及映射名称使用完整值匹配。可选筛选条件不使用时请省略，不要传入空字符串。
//
// 按数据源 ID 查询时，如果该数据源没有映射，可能返回 `ResourceNotFound.DataSourceId`。查询某个分析器下是否存在映射，建议传入分析器 ID，并使用 `MappingId` 进一步筛选。
//
// 首次查询不传 `NextToken`。如响应包含非空令牌，将其原样传入下一次请求并保持查询条件一致，一直查询到不再返回有效令牌。不要仅根据本页记录数量判断是否还有下一页。
//
// @param request - ListNisTrafficAnalyzerDataMappingsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListNisTrafficAnalyzerDataMappingsResponse
func (client *Client) ListNisTrafficAnalyzerDataMappingsWithOptions(request *ListNisTrafficAnalyzerDataMappingsRequest, runtime *dara.RuntimeOptions) (_result *ListNisTrafficAnalyzerDataMappingsResponse, _err error) {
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

	if !dara.IsNil(request.DataSourceRegionId) {
		query["DataSourceRegionId"] = request.DataSourceRegionId
	}

	if !dara.IsNil(request.DataSourceType) {
		query["DataSourceType"] = request.DataSourceType
	}

	if !dara.IsNil(request.MappingId) {
		query["MappingId"] = request.MappingId
	}

	if !dara.IsNil(request.MappingName) {
		query["MappingName"] = request.MappingName
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	if !dara.IsNil(request.TrafficAnalyzerId) {
		query["TrafficAnalyzerId"] = request.TrafficAnalyzerId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListNisTrafficAnalyzerDataMappings"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListNisTrafficAnalyzerDataMappingsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询数据源信息
//
// Description:
//
// 调用本接口，查询当前账号下指定分析器或数据源的映射信息。
//
// `TrafficAnalyzerId` 和 `DataSourceId` 至少填写一个。即使指定了 `MappingId` 或 `MappingName`，也需要满足这一条件。
//
// 多个有效筛选条件按“且”的关系组合，ID、地域、类型及映射名称使用完整值匹配。可选筛选条件不使用时请省略，不要传入空字符串。
//
// 按数据源 ID 查询时，如果该数据源没有映射，可能返回 `ResourceNotFound.DataSourceId`。查询某个分析器下是否存在映射，建议传入分析器 ID，并使用 `MappingId` 进一步筛选。
//
// 首次查询不传 `NextToken`。如响应包含非空令牌，将其原样传入下一次请求并保持查询条件一致，一直查询到不再返回有效令牌。不要仅根据本页记录数量判断是否还有下一页。
//
// @param request - ListNisTrafficAnalyzerDataMappingsRequest
//
// @return ListNisTrafficAnalyzerDataMappingsResponse
func (client *Client) ListNisTrafficAnalyzerDataMappings(request *ListNisTrafficAnalyzerDataMappingsRequest) (_result *ListNisTrafficAnalyzerDataMappingsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListNisTrafficAnalyzerDataMappingsResponse{}
	_body, _err := client.ListNisTrafficAnalyzerDataMappingsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the name of an existing data source mapping.
//
// Description:
//
// Modifies the name of an existing data source mapping.
//
// This operation does not change the analyzer, data source, or region associated with the mapping. If `MappingName` is omitted, is an empty string, or contains only whitespace characters, the original name remains unchanged. You cannot use these values to clear the name.
//
// After the modification, you can call `ListNisTrafficAnalyzerDataMappings` and specify the analyzer ID and mapping ID to verify the new name.
//
// @param request - ModifyNisTrafficAnalyzerDataMappingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyNisTrafficAnalyzerDataMappingResponse
func (client *Client) ModifyNisTrafficAnalyzerDataMappingWithOptions(request *ModifyNisTrafficAnalyzerDataMappingRequest, runtime *dara.RuntimeOptions) (_result *ModifyNisTrafficAnalyzerDataMappingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.MappingId) {
		query["MappingId"] = request.MappingId
	}

	if !dara.IsNil(request.MappingName) {
		query["MappingName"] = request.MappingName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyNisTrafficAnalyzerDataMapping"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyNisTrafficAnalyzerDataMappingResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the name of an existing data source mapping.
//
// Description:
//
// Modifies the name of an existing data source mapping.
//
// This operation does not change the analyzer, data source, or region associated with the mapping. If `MappingName` is omitted, is an empty string, or contains only whitespace characters, the original name remains unchanged. You cannot use these values to clear the name.
//
// After the modification, you can call `ListNisTrafficAnalyzerDataMappings` and specify the analyzer ID and mapping ID to verify the new name.
//
// @param request - ModifyNisTrafficAnalyzerDataMappingRequest
//
// @return ModifyNisTrafficAnalyzerDataMappingResponse
func (client *Client) ModifyNisTrafficAnalyzerDataMapping(request *ModifyNisTrafficAnalyzerDataMappingRequest) (_result *ModifyNisTrafficAnalyzerDataMappingResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyNisTrafficAnalyzerDataMappingResponse{}
	_body, _err := client.ModifyNisTrafficAnalyzerDataMappingWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 解绑数据源信息
//
// Description:
//
// 调用本接口，移除数据源与流量分析器之间的映射。
//
// 本接口操作对象为映射关系，不用于删除流量分析器或原始流日志资源。对于转发路由器流日志，解除关联还涉及数据源侧状态同步，接口成功不代表所有下游同步已即时完成。
//
// 映射不存在或已被移除时，再次调用可能返回 `ResourceNotFound.MappingId`。如需确认映射是否已移除，可调用 `ListNisTrafficAnalyzerDataMappings`，传入原分析器 ID 和映射 ID，检查返回列表。
//
// 执行前可设置 `DryRun=true` 预检查。收到 `DryRunOperation` 表示预检查通过，本次未移除映射；实际移除时设置 `DryRun=false`。
//
// @param request - RemoveNisTrafficAnalyzerDataMappingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveNisTrafficAnalyzerDataMappingResponse
func (client *Client) RemoveNisTrafficAnalyzerDataMappingWithOptions(request *RemoveNisTrafficAnalyzerDataMappingRequest, runtime *dara.RuntimeOptions) (_result *RemoveNisTrafficAnalyzerDataMappingResponse, _err error) {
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

	if !dara.IsNil(request.MappingId) {
		query["MappingId"] = request.MappingId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RemoveNisTrafficAnalyzerDataMapping"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RemoveNisTrafficAnalyzerDataMappingResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 解绑数据源信息
//
// Description:
//
// 调用本接口，移除数据源与流量分析器之间的映射。
//
// 本接口操作对象为映射关系，不用于删除流量分析器或原始流日志资源。对于转发路由器流日志，解除关联还涉及数据源侧状态同步，接口成功不代表所有下游同步已即时完成。
//
// 映射不存在或已被移除时，再次调用可能返回 `ResourceNotFound.MappingId`。如需确认映射是否已移除，可调用 `ListNisTrafficAnalyzerDataMappings`，传入原分析器 ID 和映射 ID，检查返回列表。
//
// 执行前可设置 `DryRun=true` 预检查。收到 `DryRunOperation` 表示预检查通过，本次未移除映射；实际移除时设置 `DryRun=false`。
//
// @param request - RemoveNisTrafficAnalyzerDataMappingRequest
//
// @return RemoveNisTrafficAnalyzerDataMappingResponse
func (client *Client) RemoveNisTrafficAnalyzerDataMapping(request *RemoveNisTrafficAnalyzerDataMappingRequest) (_result *RemoveNisTrafficAnalyzerDataMappingResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RemoveNisTrafficAnalyzerDataMappingResponse{}
	_body, _err := client.RemoveNisTrafficAnalyzerDataMappingWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sends an A2A streaming message.
//
// @param tmpReq - SendNapalStreamMessageRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SendNapalStreamMessageResponse
func (client *Client) SendNapalStreamMessageWithSSE(tmpReq *SendNapalStreamMessageRequest, runtime *dara.RuntimeOptions, _yield chan *SendNapalStreamMessageResponse, _yieldErr chan error) {
	defer close(_yield)
	client.sendNapalStreamMessageWithSSE_opYieldFunc(_yield, _yieldErr, tmpReq, runtime)
	return
}

// Summary:
//
// Sends an A2A streaming message.
//
// @param tmpReq - SendNapalStreamMessageRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SendNapalStreamMessageResponse
func (client *Client) SendNapalStreamMessageWithOptions(tmpReq *SendNapalStreamMessageRequest, runtime *dara.RuntimeOptions) (_result *SendNapalStreamMessageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SendNapalStreamMessageShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Configuration) {
		request.ConfigurationShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Configuration, dara.String("Configuration"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Message) {
		request.MessageShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Message, dara.String("Message"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Metadata) {
		request.MetadataShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Metadata, dara.String("Metadata"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ConfigurationShrink) {
		body["Configuration"] = request.ConfigurationShrink
	}

	if !dara.IsNil(request.MessageShrink) {
		body["Message"] = request.MessageShrink
	}

	if !dara.IsNil(request.MetadataShrink) {
		body["Metadata"] = request.MetadataShrink
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SendNapalStreamMessage"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SendNapalStreamMessageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sends an A2A streaming message.
//
// @param request - SendNapalStreamMessageRequest
//
// @return SendNapalStreamMessageResponse
func (client *Client) SendNapalStreamMessage(request *SendNapalStreamMessageRequest) (_result *SendNapalStreamMessageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SendNapalStreamMessageResponse{}
	_body, _err := client.SendNapalStreamMessageWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Triggers an inspection task to generate an inspection report.
//
// @param request - StartNisInspectionTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StartNisInspectionTaskResponse
func (client *Client) StartNisInspectionTaskWithOptions(request *StartNisInspectionTaskRequest, runtime *dara.RuntimeOptions) (_result *StartNisInspectionTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InspectionTaskId) {
		query["InspectionTaskId"] = request.InspectionTaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StartNisInspectionTask"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &StartNisInspectionTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Triggers an inspection task to generate an inspection report.
//
// @param request - StartNisInspectionTaskRequest
//
// @return StartNisInspectionTaskResponse
func (client *Client) StartNisInspectionTask(request *StartNisInspectionTaskRequest) (_result *StartNisInspectionTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &StartNisInspectionTaskResponse{}
	_body, _err := client.StartNisInspectionTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Triggers Network Intelligence Service (NIS) network traffic analysis to execute a traffic sorting node within a specified scope.
//
// Description:
//
// [Make sure that you fully understand the billing methods and pricing of NIS Traffic Analyzer before you call this operation.](https://www.alibabacloud.com/help/en/nis/product-overview/billing-method-new-version)
//
// Before you call this operation, you must create a traffic analyzer and add a data source.
//
// [Create a traffic analyzer](https://www.alibabacloud.com/help/en/nis/user-guide/traffic-analyzer-management#39d1693bce6yp)
//
// [Add a data source](https://www.alibabacloud.com/help/en/nis/user-guide/data-source-management#73845748bfstv)
//
// Supported analysis scenarios:
//
// - All VPC network traffic analysis
//
// - Internet VPC network traffic analysis
//
// - All transit router network traffic analysis
//
// - Internet Shared Bandwidth metric analysis
//
// ## All VPC flow log analysis.
//
// ### Request parameters
//
// | Name              | Type     | Required | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | Example                                     | Valid values                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
//
// |-------------------|----------|------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
//
// | RegionNo          | string   | Yes   | The region where the resource is located.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | cn-shanghai                              | -                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
//
// | TrafficAnalyzerId | string   | Yes   | The network traffic analysis ID.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | nta-262****ca07f                         | -                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
//
// | TrafficScenario   | string   | Yes   | The supported analysis scenario:
//
// ● All VPC flow log analysis                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | Fixed value: VpcFlowLogAll                    | VpcFlowLogAll                                                                                                                                                                                                                                                                                                                                                                                                                                         |
//
// | Direction         | string   | Yes   | The network traffic direction based on Alibaba Cloud resources. ● In: inbound traffic to the elastic network interface (ENI).
//
// ● Out: outbound traffic from the ENI.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | In                         |  - In
//
// - Out                                                                                                                                                                                                                                                                                                                                                                                                                                            |
//
// | TupleDimension    | string   | Yes   | The aggregation dimension for traffic storage.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | Tuple1                 | - Tuple1
//
// - Tuple2
//
// - Tuple5                                                                                                                                                                                                                                                                                                                                                                                                                              |
//
// | GroupBy           | array    | No   | The dimensions for traffic aggregation and sorting.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |  | -                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
//
// |                   | string   | No   | Specifies the traffic aggregation dimension based on the TupleDimension field. Valid values:
//
// When TupleDimension is set to Tuple1, the following values are supported:
//
//	VpcId: the VPC ID.
//
//	VSwitchId: the vSwitch (branch) ID.
//
//	NetworkInterfaceId: the elastic network interface controller (NIC) ID.
//
//	EcsId: the cloud server ECS ID.
//
//	CloudIp: the cloud IP address.
//
// When TupleDimension is set to Tuple2, the following values are supported:
//
//	VpcId: the VPC ID.
//
//	VSwitchId: the vSwitch (branch) ID.
//
//	NetworkInterfaceId: the elastic network interface controller (NIC) ID.
//
//	EcsId: the cloud server ECS ID.
//
//	SourceIp: the source IP address.
//
//	DestinationIp: the destination IP address.
//
//	TrafficPath: the traffic path.
//
// When TupleDimension is set to Tuple5, the following values are supported:
//
//	VpcId: the VPC ID.
//
//	VSwitchId: the vSwitch (branch) ID.
//
//	NetworkInterfaceId: the elastic network interface controller (NIC) ID.
//
//	EcsId: the cloud server ECS ID.
//
//	SourceIp: the source IP address.
//
//	DestinationIp: the destination IP address.
//
//	TrafficPath: the traffic path.
//
//	SourcePort: the source port.
//
//	DestinationPort: the destination port.
//
//	Protocol: the network protocol. | ["VpcId"]                                | - VpcId
//
// - VSwitchId
//
// - CloudIp
//
// - SourceIp
//
// - DestinationIp
//
// - Protocol
//
// - SourcePort
//
// - DestinationPort
//
// - TrafficPath
//
// - Country
//
// - Province
//
// - City
//
// - Isp
//
// - Asn                                                                                                                                                                                                                                          |
//
// | OrderBy           | string   | Yes   | Specifies the metric for sorting traffic based on the TrafficScenario field. Valid values:
//
// When TrafficScenario is set to VpcFlowLogAll or VpcFlowLogInternet (VPC flow log scenario):
//
// Bytes: the bandwidth.
//
// Packets: the number of packets.
//
// RoundTripTime: the TCP round-trip time (RTT).                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | Bytes                                    | - Bytes
//
// - Packets
//
// - RoundTripTime                                                                                                                                                                                                                                                                                                                                                                                                                     |
//
// | Filter            | array    | No   | Specifies the conditional filters for traffic to perform focused network traffic analysis.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |                                          | -                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
//
// |                   | object   | No   | The key-value-operator object that specifies the conditional filters for traffic.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |                                          | -                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
//
// | key               | string   | No   | The conditional label key for filtering. Valid values:
//
// When TupleDimension is set to a 1-tuple:
//
//	FlowAction: the action type to execute on the traffic after it matches a rule or policy. (**Required**. Only one value is supported.)
//
//	VpcId: the VPC ID. (Multiple values are supported.)
//
//	VSwitchId: the vSwitch (branch) ID. (Multiple values are supported.)
//
//	NetworkInterfaceId: the elastic network interface controller (NIC) ID. (Multiple values are supported.)
//
//	EcsId: the cloud server ECS ID. (Multiple values are supported.)
//
//	CloudIp: the cloud IP address. (Multiple values are supported.)
//
// When TupleDimension is set to a 2-tuple:
//
//	FlowAction: the action type to execute on the traffic after it matches a rule or policy. (**Required**. Only one value is supported.)
//
//	VpcId: the VPC ID. (Multiple values are supported.)
//
//	VSwitchId: the vSwitch (branch) ID. (Multiple values are supported.)
//
//	NetworkInterfaceId: the elastic network interface controller (NIC) ID. (Multiple values are supported.)
//
//	EcsId: the cloud server ECS ID. (Multiple values are supported.)
//
//	SourceIp: the source IP address. (Multiple values are supported.)
//
//	DestinationIp: the destination IP address. (Multiple values are supported.)
//
//	TrafficPath: the traffic path. (Multiple values are supported.)
//
// When TupleDimension is set to a 5-tuple:
//
//	FlowAction: the action type to execute on the traffic after it matches a rule or policy. (**Required**. Only one value is supported.)
//
//	VpcId: the VPC ID. (Multiple values are supported.)
//
//	VSwitchId: the vSwitch (branch) ID. (Multiple values are supported.)
//
//	NetworkInterfaceId: the elastic network interface controller (NIC) ID. (Multiple values are supported.)
//
//	EcsId: the cloud server ECS ID. (Multiple values are supported.)
//
//	SourceIp: the source IP address.
//
//	DestinationIp: the destination IP address.
//
//	TrafficPath: the traffic path. (Multiple values are supported.)
//
//	SourcePort: the source port. (Multiple values are supported.)
//
//	DestinationPort: the destination port. (Multiple values are supported.)
//
//	Protocol: the network protocol. (Multiple values are supported.)
//
// In VPC scenarios, you can also filter by traffic metrics:
//
//	MinBytes: the minimum traffic volume for sorting, in bytes. (Only one value is supported.)
//
//	MaxBytes: the maximum traffic volume for sorting, in bytes. (Only one value is supported.)
//
//	MinRoundTripTime: the minimum RTT for sorting, in milliseconds. (Only one value is supported.)
//
//	MaxRoundTripTime: the maximum RTT for sorting, in milliseconds. (Only one value is supported.)
//
//	MinPackages: the minimum number of packets for sorting. (Only one value is supported.)
//
//	MaxPackages: the maximum number of packets for sorting. (Only one value is supported.) | FlowAction                               | - FlowAction
//
// - VpcId
//
// - VSwitchId
//
// - NetworkInterfaceId
//
// - CloudIp
//
// - DestinationIp
//
// - SourceIp
//
// - EcsId
//
// - TrafficPath
//
// - SourcePort
//
// - DestinationPort
//
// - Protocol
//
// - MinBytes
//
// - MaxBytes
//
// - MinRoundTripTime
//
// - MaxRoundTripTime
//
// - MinPackages
//
// - MaxPackages                                                                                                                |
//
// | value             | array    | No   | The values of the conditional filter.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |                                          | -                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
//
// |                   | string   | No   | The conditional filter value corresponding to the key type.
//
// When the key is FlowAction, valid values are:
//
//	ACCEPT (default value: Accept): the traffic allowed by security groups and network ACLs.
//
//	REJECT: traffic that security groups and network ACLs deny.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | Accept                                   | When the key is FlowAction: ACCEPT or REJECT.                                                                                                                                                                                                                                                                                                                                                                                                              |
//
// | Operator          | string   | No   | The operator used for character string matching on the specified value based on the key type. Default value: in. Valid values:
//
// in: equal to.
//
// not in: not equal to.
//
// like: contains.
//
// The support for the like operator depends on the TupleDimension and TrafficScenario fields:
//
// When TrafficScenario is set to VpcFlowLogAll or VpcFlowLogInternet (VPC flow log scenario):
//
// The like operator is supported when the key is set to one of the following fields:
//
//	CloudIp
//
//	SourceIp
//
//	DestinationIp
//
// For other fields, only the in and not in operators are supported.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | in                                       | - not in
//
// - in
//
// - like                                                                                                                                                                                                                                                                                                                                                                                                                                   |
//
// | BeginTime         | long     | Yes   | The start time of the query. The value is a UNIX timestamp in milliseconds.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | 1638239092000                            | -                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
//
// | EndTime           | long     | Yes   | The millisecond timestamp of the end time of the query.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | 1684373700099                            | -                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
//
// | Sort              | string   | No   | The sorting method for traffic analysis. Valid values:
//
// ● ASC: sorts in ascending order.
//
// ● DESC: sorts in descending order.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | Desc                                     | - Desc
//
// - Asc                                                                                                                                                                                                                                                                                                                                                                                                                                           |
//
// | TopN              | integer  | No   | The number of entries to return for the traffic sorting query.
//
// You can specify a custom number. If you do not specify this parameter, all traffic data is sorted and analyzed based on the specified conditions within the performance limits of network traffic analysis data.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | 10                                       | -                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
//
// | Language          | string   | No   | The language. Valid values: zh-CN and en-US.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | zh-CN                                    | - zh-CN
//
// - en-US                                                                                                                                                                                                                                                                                                                                                                                                                                        |
//
// | NextToken         | string   | No   | The token used to start the next query. Leave this parameter empty for the first query or when no subsequent query is required. For subsequent queries, set this parameter to the NextToken value returned by the previous API call.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | 2A07PfBPlzmmNi/75Qca9SK73UfY48/+WBiREjfVfXqMQxtV8XckOg5lk7F2bhC+ | -                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
//
// | MaxResults        | integer  | No   | The number of entries per page. Valid values: 1 to 100. Default value: 20.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | 20                                       |                                                                                                                                                                                                                                                                                                                                                                                                                                         |
//
// | StorageInterval   | integer  | No   | The precision of the storage bucket.
//
// The storage bucket precision is used to query data for a specified storage aggregation period. It supports high precision (such as 1 minute) or long periods (such as 1 day). The specific precision is determined by network traffic analysis sampling interval for high-precision traffic statistics or long-period traffic statistics when you create or edit a traffic analyzer.
//
// - The storage precision supported by the tuples of the traffic analyzer includes:
//
//   - `1`: 1 minute
//
//   - `10`: 10 minutes
//
//   - `60`: 60 minutes (1 hour)
//
//   - `1440`: 1440 minutes (1 day)
//
// - The storage bucket precision can be used for two typical purposes:
//
//   - High-precision traffic statistics: such as 1-minute, 10-minute, or 60-minute aggregation.
//
//   - Long-period traffic statistics: such as 1440-minute (1-day) aggregation.
//
// - Specify a value for this parameter in a query to specify the storage aggregation period. Examples:
//
//   - Set to `10`: queries short-period data aggregated at a 10-minute granularity.
//
//   - Set to `1440`: queries long-period data aggregated at a 1-day granularity. | 10                                       | - 1
//
// - 10
//
// - 60
//
// - 1440                                                                                                                                                                                                                                                                                                                                                                                                                                   |
//
// ### Response parameters
//
// | Parameter           | Type   | Description                                                                                       | Example                    | Valid values |
//
// |---------------------|--------|--------------------------------------------------------------------------------------------|---------------------------|--------|
//
// |       | object | RpcResponse <ArrayList>                                                                    |                           | -      |
//
// | RequestId           | string | The request ID.                                                                                   | 4DAC4BE1-BEEA-5D84-BE06-E1B796F3B941 | -      |
//
// | NisTrafficRankingId | string | The ID of the result for the current traffic sorting analysis. You must call the DescribeNisTrafficRanking operation to obtain the final analysis result.    | task-6462a7b4c4a54b***	- | -      |
//
// ## Internet VPC flow log analysis.
//
// ### Request parameters
//
// | Name | Type | Required | Description | Example | Valid values |
//
// |---|---|---|---|---|---|
//
// | RegionNo | string | Yes | The region where the resource is located. | cn-shanghai | - |
//
// | TrafficAnalyzerId | string | Yes | The network traffic analysis ID. | nta-262****ca07f | - |
//
// | TrafficScenario | string | Yes | The supported analysis scenario:
//
// ● VPC flow log analysis for the Internet | Fixed value: VpcFlowLogInternet | VpcFlowLogInternet |
//
// | Direction | string | Yes | The traffic direction based on Alibaba Cloud resources.
//
// ● In: inbound traffic to the ENI.
//
// ● Out: outbound traffic from the ENI. | In | - In
//
// - Out |
//
// | TupleDimension | string | Yes | The aggregation dimension for traffic storage. | Tuple1 | - Tuple1
//
// - Tuple2
//
// - Tuple5 |
//
// | GroupBy | array | No | The traffic dimensions used for aggregation and sorting. | | - |
//
// | | string | No | The aggregation dimensions for traffic. The valid values vary based on the TupleDimension parameter:
//
// ● If TupleDimension is set to Tuple1, valid values are:
//
//	■ VpcId: the VPC ID.
//
//	■ VSwitchId: the vSwitch ID.
//
//	■ NetworkInterfaceId: the ID of the elastic network interface controller (NIC).
//
//	■ EcsId: the ECS server ID.
//
//	■ CloudIp: the cloud IP address.
//
// ● If TupleDimension is set to Tuple2, valid values are:
//
//	■ VpcId: the VPC ID.
//
//	■ VSwitchId: the vSwitch ID.
//
//	■ NetworkInterfaceId: the ID of the elastic network interface controller (NIC).
//
//	■ EcsId: the ECS server ID.
//
//	■ SourceIp: the source IP address.
//
//	■ DestinationIp: the destination IP address.
//
//	■ TrafficPath: the traffic path.
//
//	■ `Country`: the country of the client.
//
//	■ `Province`: the province of the client.
//
//	■ `City`: the city of the client.
//
//	■ `Isp`: the ISP.
//
//	■ `Asn`: the autonomous system number.
//
// ● If TupleDimension is set to Tuple5, valid values are:
//
//	■ VpcId: the VPC ID.
//
//	■ VSwitchId: the vSwitch ID.
//
//	■ NetworkInterfaceId: the ID of the elastic network interface controller (NIC).
//
//	■ EcsId: the ECS server ID.
//
//	■ SourceIp: the source IP address.
//
//	■ DestinationIp: the destination IP address.
//
//	■ TrafficPath: the traffic path.
//
//	■ SourcePort: the source port.
//
//	■ DestinationPort: the destination port.
//
//	■ Protocol: the network protocol.
//
//	■ Country: the country of the client.
//
//	■ Province: the province of the client.
//
//	■ City: the city of the client.
//
//	■ Isp: the ISP.
//
//	■ Asn: the autonomous system number. | ["VpcId"] | - VpcId
//
// - VSwitchId
//
// - CloudIp
//
// - SourceIp
//
// - DestinationIp
//
// - Protocol
//
// - SourcePort
//
// - DestinationPort
//
// - TrafficPath
//
// - Country
//
// - Province
//
// - City
//
// - Isp
//
// - Asn |
//
// | OrderBy | string | Yes | The metric used to rank traffic. Valid values: Bytes, Packets, and RoundTripTime. | Bytes | - Bytes
//
// - Packets
//
// - RoundTripTime |
//
// | Filter            | array   | No   | The filters for focused network traffic analysis.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |                                          | -                                                                                                                                                                                                                                                                                                                |
//
// |                   | object  | No   | The Key-Value-Operator object that specifies the filtering criteria for traffic.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |                                          | -                                                                                                                                                                                                                                                                                                                |
//
// | key               | string  | No   | The condition label key for filtering. Valid values:
//
// - When `TupleDimension` is 1-tuple:
//
//   - `FlowAction`: the action type to execute on the traffic after it matches the corresponding rule or policy. This parameter is required and does not support multiple values.
//
//   - `VpcId`: the VPC ID. Multiple values are supported.
//
//   - `VSwitchId`: the vSwitch ID. Multiple values are supported.
//
//   - `NetworkInterfaceId`: the ID of the ENI. Multiple values are supported.
//
//   - `EcsId`: the cloud server ECS ID. Multiple values are supported.
//
//   - `CloudIp`: the cloud IP address. Multiple values are supported.
//
// - When `TupleDimension` is 2-tuple:
//
//   - `FlowAction`: the action type to execute on the traffic after it matches the corresponding rule or policy. This parameter is required and does not support multiple values.
//
//   - `VpcId`: the VPC ID. Multiple values are supported.
//
//   - `VSwitchId`: the vSwitch ID. Multiple values are supported.
//
//   - `NetworkInterfaceId`: the ID of the ENI. Multiple values are supported.
//
//   - `EcsId`: the cloud server ECS ID. Multiple values are supported.
//
//   - `SourceIp`: the source IP address. Multiple values are supported.
//
//   - `DestinationIp`: the destination IP address. Multiple values are supported.
//
//   - `TrafficPath`: the traffic path. Multiple values are supported.
//
//   - `ClientCountry`: filters network traffic analysis scope by country. Multiple values are supported.
//
//   - `ClientCity`: filters network traffic analysis scope by city. Multiple values are supported.
//
//   - `ClientAsn`: filters network traffic analysis scope by ASN. Multiple values are supported.
//
//   - `ClientIsp`: filters network traffic analysis scope by client ISP. Multiple values are supported.
//
// - When `TupleDimension` is 5-tuple:
//
//   - `FlowAction`: the action type to execute on the traffic after it matches the corresponding rule or policy. This parameter is required and does not support multiple values.
//
//   - `VpcId`: the VPC ID. Multiple values are supported.
//
//   - `VSwitchId`: the vSwitch ID. Multiple values are supported.
//
//   - `NetworkInterfaceId`: the ID of the ENI. Multiple values are supported.
//
//   - `EcsId`: the cloud server ECS ID. Multiple values are supported.
//
//   - `SourceIp`: the source IP address.
//
//   - `DestinationIp`: the destination IP address.
//
//   - `TrafficPath`: the traffic path. Multiple values are supported.
//
//   - `SourcePort`: the source port. Multiple values are supported.
//
//   - `DestinationPort`: the destination port. Multiple values are supported.
//
//   - `Protocol`: the network protocol. Multiple values are supported.
//
//   - `ClientCountry`: filters network traffic analysis scope by country. Multiple values are supported.
//
//   - `ClientCity`: filters network traffic analysis scope by city. Multiple values are supported.
//
//   - `ClientAsn`: filters network traffic analysis scope by ASN. Multiple values are supported.
//
//   - `ClientIsp`: filters network traffic analysis scope by client ISP. Multiple values are supported.
//
// - In VPC scenarios, you can also filter by traffic metrics:
//
//   - `MinBytes`: the minimum traffic volume for sorting, in bytes. Does not support multiple values.
//
//   - `MaxBytes`: the maximum traffic volume for sorting, in bytes. Does not support multiple values.
//
//   - `MinRoundTripTime`: the minimum RTT for sorting, in milliseconds. Does not support multiple values.
//
//   - `MaxRoundTripTime`: the maximum RTT for sorting, in milliseconds. Does not support multiple values.
//
//   - `MinPackages`: the minimum number of packets for sorting. Does not support multiple values.
//
//   - `MaxPackages`: the maximum number of packets for sorting. Does not support multiple values. | FlowAction                               | - FlowAction
//
// - VpcId
//
// - VSwitchId
//
// - NetworkInterfaceId
//
// - CloudIp
//
// - DestinationIp
//
// - SourceIp
//
// - EcsId
//
// - TrafficPath
//
// - ClientCountry
//
// - ClientCity
//
// - ClientAsn
//
// - ClientIsp
//
// - SourcePort
//
// - DestinationPort
//
// - Protocol
//
// - MinBytes
//
// - MaxBytes
//
// - MinRoundTripTime
//
// - MaxRoundTripTime
//
// - MinPackages
//
// - MaxPackages |
//
// | value             | array   | No   | The values of the filter.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |                                          | -                                                                                                                                                                                                                                                                                                                |
//
// |                   | string  | No   | The filter value corresponding to the filter key type.
//
//   - When the key is `FlowAction`, valid values are:
//
//   - `ACCEPT` (default value is `Accept`): traffic allowed by security groups and network ACLs.
//
//   - `REJECT`: traffic that security groups and network ACLs deny.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | Accept                                   | -                                                                                                                                                                                                                                                                                                                |
//
// | Operator          | string  | No   | The operator used for character string matching on the specified value based on the key type. Valid values (default value: in):
//
// ● in: equal to.
//
// ● not in: not equal to.
//
// ● like: contains.
//
// ● The `like` operator is supported only when the key is one of the following fields:
//
//	○ CloudIp
//
//	○ SourceIp
//
//	○ DestinationIp
//
// Other fields support only the `in` and `not in` operators.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | in                                       | -  not in
//
//   - in
//
//   - like                                                                                                                                                                                                                                                                                                     |
//
// | BeginTime         | long    | Yes  | The start time of the query. The value is a UNIX timestamp in milliseconds.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | 1638239092000                            | -                                                                                                                                                                                                                                                                                                                |
//
// | EndTime           | long    | Yes  | The end time of the query. The value is a UNIX timestamp in milliseconds.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | 1684373700099                            | -                                                                                                                                                                                                                                                                                                                |
//
// | Sort              | string  | No   | The sorting method for network traffic analysis. Valid values:
//
// ● ASC: ascending order.
//
// ● DESC: descending order.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | Desc                                     | - Desc
//
// - Asc                                                                                                                                                                                                                                                                                                   |
//
// | TopN              | integer | No   | The number of entries to return for the traffic sorting query. You can specify a custom number. If this parameter is not specified, all traffic data that meets the specified conditions is sorted and analyzed within the performance limits of the network traffic analysis feature.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | 10                                       | -                                                                                                                                                                                                                                                                                                                |
//
// | Language          | string  | No   | The language. Valid values: zh-CN and en-US.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | zh-CN                                    | - zh-CN
//
// - en-US                                                                                                                                                                                                                                                                                               |
//
// | NextToken         | string  | No   | The token for the next query. If this is the first query or no subsequent query is required, you do not need to specify this parameter. If a subsequent query is required, set this parameter to the NextToken value returned from the previous API call.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | 2A07PfBPlzmmNi/75Qca9SK73UfY48/+WBiREjfVfXqMQxtV8XckOg5lk7F2bhC+ | -                                                                                                                                                                                                                                                                                                                |
//
// | MaxResults        | integer | No   | The paging size. Valid values: 1 to 100. Default value: 20.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | 20                                       | -                                                                                                                                                                                                                                                                                                                |
//
// | StorageInterval   | integer | No   | The storage bucket precision property.
//
// The storage bucket precision is used to query the specified storage aggregation epoch. It supports high precision (such as 1 minute) or long epochs (such as 1 day). The specific precision is determined by the traffic analysis sampling interval for high-precision traffic statistics or long-epoch traffic statistics when you create or edit a network traffic analysis analyzer.
//
// - The storage precisions supported by the tuples of the network traffic analysis analyzer are:
//
//   - `1`: 1 minute.
//
//   - `10`: 10 minutes.
//
//   - `60`: 60 minutes (1 hour).
//
//   - `1440`: 1440 minutes (1 day).
//
// - The storage bucket precision can be used for two typical purposes:
//
//   - High-precision traffic statistics: such as 1-minute, 10-minute, or 60-minute aggregation.
//
//   - Long-epoch traffic statistics: such as 1440-minute (1-day) aggregation.
//
// - You can specify a value for this parameter during a query to specify the storage aggregation epoch to query. Examples:
//
//   - Set the value to `10` to query short-epoch data aggregated at a 10-minute granularity.
//
//   - Set the value to `1440` to query long-epoch data aggregated at a 1-day granularity. | 10                                       | - 1
//
// - 10
//
// - 60
//
// - 1440                                                                                                                                                                                                                                                                                       |
//
// ### Response elements
//
// | Name                | Type   | Description                                                                                   | Example                    | Enum values |
//
// |---------------------|--------|-----------------------------------------------------------------------------------------------|----------------------------|-------------|
//
// |                     | object | RpcResponse<ArrayList>                                                                        |                            | -           |
//
// | RequestId           | string | The request ID.                                                                               |                            | -           |
//
// | NisTrafficRankingId | string | The ID of the result for the current traffic ranking analysis. You must call the DescribeNisTrafficRanking operation to obtain the final analysis result. | task-6462a7b4c4a54b***	- | -           |
//
// ## All TR flow log analysis - cross-region TR.
//
// ### Request parameters
//
// | Name              | Type    | Required | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | Example                                     | Enum values                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
//
// |-------------------|---------|----------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|---------------------------------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
//
// | RegionNo          | string  | Yes      | The region where the resource resides.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | cn-shanghai                                 | -                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
//
// | TrafficAnalyzerId | string  | Yes      | The ID of the network traffic analysis.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | nta-262****ca07f                            | -                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
//
// | TrafficScenario   | string  | Yes      | The supported analysis scenario:
//
// ● All TR flow log analysis                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | Fixed value: TRFlowLog                      | TRFlowLog                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
//
// | Direction         | string  | Yes      | The traffic direction based on Alibaba Cloud resources. Valid values:
//
// ● In: inbound traffic to the transit router (TR).
//
// ● Out: outbound traffic from the TR.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | In                                          | - In
//
// - Out                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
//
// | TupleDimension    | string  | No       | The aggregation dimension for traffic storage.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | Tuple2                                      | - Tuple2
//
// - Tuple5                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
//
// | GroupBy           | array   | No   | Specifies the traffic dimensions for aggregation and sorting.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |                                          | -                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
//
// |                   | string  | No   | (In the forwarding router (TR) flow log scenario with adaptive tuples, `TupleDimension` is not required.) Valid values:
//
// - `TransitRouterAttachmentId`: the ID of the network instance connection. This parameter is required.
//
//   - `TransitRouterId`: the ID of the forwarding router instance.
//
//   - `SourceIp`: the source IP address.
//
//   - `DestinationIp`: the destination IP address.
//
//   - `Dscp`: the Differentiated Services Code Point (DSCP).
//
//   - `Protocol`: the network protocol.
//
//   - `SourcePort`: the source port.
//
//   - `DestinationPort`: the destination port.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | ["TransitRouterAttachmentId"]            |  - TransitRouterAttachmentId
//
//   - TransitRouterId
//
//   - SourceIp
//
//   - DestinationIp
//
//   - Dscp
//
//   - Protocol
//
//   - SourcePort
//
//   - DestinationPort                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
//
// | OrderBy           | string  | Yes   | Specifies the metric used to rank traffic. Valid values:
//
//   - `Bytes`: bandwidth.
//
//   - `Packets`: number of packets.
//
//   - `PacketsLostNoRoute`: packet loss due to no route.
//
//   - `PacketsLostBlackhole`: packet loss due to blackhole route.
//
//   - `PacketsLostTTLExpired`: packet loss due to TTL timeout.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | Bytes                                    | - Bytes
//
// - Packets
//
// - PacketsLostNoRoute
//
// - PacketsLostBlackhole
//
// - PacketsLostTTLExpired                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
//
// | Filter            | array   | No   | Specifies the filter conditions for traffic to perform focused network traffic analysis.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |                                          | -                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
//
// |                   | object  | No   | Specifies the filter conditions for traffic as a Key-Value-Operator object.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |                                          | -                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
//
// | key               | string  | No   | The conditional label key used for filtering. Valid values:
//
// - When querying 2-tuples or when adaptive tuples resolve to 2-tuples, the following keys are supported:
//
//   - `TransitRouterAttachmentId`: the ID of the network instance connection. This parameter is required. Multiple values are not supported.
//
//   - `TransitRouterPairAttachmentId`: the ID of the peer forwarding router connection. Multiple values are supported.
//
//   - `TransitRouterId`: the ID of the forwarding router instance. Multiple values are supported.
//
//   - `SourceIp`: the source IP address. If Operator is set to like, multiple values are not supported. If Operator is not set to like, multiple values are supported.
//
//   - `DestinationIp`: the destination IP address. If Operator is set to like, multiple values are not supported. If Operator is not set to like, multiple values are supported.
//
//   - `Dscp`: the Differentiated Services Code Point (DSCP). Multiple values are supported.
//
//   - When querying 5-tuples or when adaptive tuples resolve to 5-tuples, the following keys are supported in addition to the 2-tuple keys:
//
//   - `Protocol`: the network protocol. Multiple values are supported.
//
//   - `SourcePort`: the source port. Multiple values are supported.
//
//   - `DestinationPort`: the destination port. Multiple values are supported.
//
//   - In the forwarding router scenario, you can also filter by traffic metrics:
//
//   - `MinBytes`: the minimum traffic volume for sorting, in bytes. Multiple values are not supported.
//
//   - `MaxBytes`: the maximum traffic volume for sorting, in bytes. Multiple values are not supported.
//
//   - `MinPackages`: the minimum number of packets for sorting. Multiple values are not supported.
//
//   - `MaxPackages`: the maximum number of packets for sorting. Multiple values are not supported.
//
//   - `MinPacketsLostNoRoute`: minimum packet loss due to no route. Multiple values are not supported.
//
//   - `MinPacketsLostBlackhole`: minimum packet loss due to blackhole route. Multiple values are not supported.
//
//   - `MinPacketsLostTTLExpired`: minimum packet loss due to TTL timeout. Multiple values are not supported.
//
//   - `MaxPacketsLostNoRoute`: maximum packet loss due to no route. Multiple values are not supported.
//
//   - `MaxPacketsLostBlackhole`: maximum packet loss due to blackhole route. Multiple values are not supported.
//
//   - `MaxPacketsLostTTLExpired`: maximum packet loss due to TTL timeout. Multiple values are not supported. | TransitRouterAttachmentId                | - TransitRouterAttachmentId
//
// - TransitRouterPairAttachmentId
//
// - TransitRouterId
//
// - SourceIp
//
// - DestinationIp
//
// - Dscp
//
// - Protocol
//
// - SourcePort
//
// - DestinationPort
//
// - MinBytes
//
// - MaxBytes
//
// - MinPackages
//
// - MaxPackages
//
// - MinPacketsLostBlackhole
//
// - MaxPacketsLostBlackhole
//
// - MinPacketsLostNoRoute
//
// - MaxPacketsLostNoRoute
//
// - MinPacketsLostTTLExpired
//
// - MaxPacketsLostTTLExpired |
//
// | value             | array   | No   | The conditional value.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |                                          | -                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
//
// |                   | string  | No   | The filter value corresponding to the filter key.
//
// If the key is set to TransitRouterAttachmentId, this parameter is required, and the corresponding value is also required.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | tr-attach-dsvbe32hr**	- | -                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
//
// | Operator          | string  | No   | Specifies the operator used for character string matching on the specified value based on the key type. Some keys support operators. Valid values (default value: in):
//
// ● in: equal to
//
// ● not in: not equal to
//
// ● like: contains
//
// ● The like operator is supported only when the key is one of the following fields:
//
//	○ SourceIp
//
//	○ DestinationIp
//
// Other fields support only the in and not in operators.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | in                                       | - not in
//
// - in
//
// - like                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
//
// | BeginTime         | long    | Yes   | The millisecond UNIX timestamp of the start time for the query.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | 1638239092000                            | -                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
//
// | EndTime           | long    | Yes   | The millisecond UNIX timestamp of the end time for the query.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | 1684373700099                            | -                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
//
// | Sort              | string  | No   | Specifies the sorting order for network traffic analysis.
//
// ● ASC: ascending order.
//
// ● DESC: descending order.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | Desc                                     | - Desc
//
// - Asc                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
//
// | TopN              | integer | No   | Specifies the number of entries to return for the traffic sorting query.
//
// You can specify a custom number. If this parameter is not specified, all traffic data that meets the specified conditions is sorted and analyzed within the performance limits of the network traffic analysis feature.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | 10                                       | -                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
//
// | Language          | string  | No   | The language. Valid values: zh-CN and en-US.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | zh-CN                                    | - zh-CN
//
// - en-US                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
//
// | NextToken         | string  | No   | The token for the next query. If this is the first query or no subsequent query is required, you do not need to specify this parameter. If a subsequent query is required, set this parameter to the NextToken value returned in the previous API call.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | 2A07PfBPlzmmNi/75Qca9SK73UfY48/+WBiREjfVfXqMQxtV8XckOg5lk7F2bhC+ | -                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
//
// | MaxResults        | integer | No   | The paging size. Valid values: 1 to 100. Default value: 20.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | 20                                       | -                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
//
// | StorageInterval   | integer | No   | The storage bucket precision property.
//
// The storage bucket precision is used to query data aggregated over a specified storage epoch. Two precision levels are supported: high precision (for example, 1 minute) and long epoch (for example, 1 day). The specific precision is determined by the network traffic analysis sampling interval configured for high-precision or long-epoch traffic statistics when you create or edit a traffic analyzer.
//
// - The storage precisions supported by the tuples of a traffic analyzer are:
//
//   - `1`: 1 minute
//
//   - `10`: 10 minutes
//
//   - `60`: 60 minutes (1 hour)
//
//   - `1440`: 1440 minutes (1 day)
//
// - The storage bucket precision is active for two typical purposes:
//
//   - High-precision traffic statistics: aggregation over 1 minute, 10 minutes, or 60 minutes.
//
//   - Long-epoch traffic statistics: aggregation over 1440 minutes (1 day).
//
// - You can specify a value for this parameter in a query to define the storage aggregation epoch. Examples:
//
//   - Set the value to `10` to query short-epoch data aggregated at a 10-minute granularity.
//
//   - Set the value to `1440` to query long-epoch data aggregated at a 1-day granularity. | 10                                       | - 1
//
// - 10
//
// - 60
//
// - 1440                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
//
// ### Response parameters
//
// | Name                | Type   | Description                                                                                   | Example                    | Valid values |
//
// |---------------------|--------|----------------------------------------------------------------------------------------|---------------------------|--------|
//
// |       | object | RpcResponse<ArrayList>                                                                |                           | -      |
//
// | RequestId           | string | The request ID.                                                                              |                           | -      |
//
// | NisTrafficRankingId | string | The ID of the traffic sorting analysis result. You must call the DescribeNisTrafficRanking operation to obtain the final analysis result. | task-6462a7b4c4a54b***	- | -      |
//
// ## Internet Shared Bandwidth metric analysis.
//
// ### Request parameters
//
// | Name              | Type    | Required | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | Example                                     | Valid values                                                                                                                                                                  |
//
// |-------------------|---------|------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
//
// | RegionNo          | string  | Yes   | The region where the resource is located.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | cn-shanghai                              | -                                                                                                                                                                       |
//
// | TrafficAnalyzerId | string  | Yes   | The ID of the traffic analyzer.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | nta-262****ca07f                         | -                                                                                                                                                                       |
//
// | TrafficScenario   | string  | Yes   | The supported analysis scenarios:
//
// ● Shared bandwidth metric analysis.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | Fixed value: CbwpMetric                       | CbwpMetric                                                                                                                                                              |
//
// | Direction         | string  | Yes   | The traffic direction based on Alibaba Cloud resources.
//
// ● In: inbound traffic to the EIP.
//
// ● Out: outbound traffic from the EIP.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | In                                       | -In
//
// -Out                                                                                                                                                            |
//
// | TupleDimension    | string  | No   | The traffic storage aggregation dimension.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | Tuple1                                   | -Tuple1                                                                                                                                                                 |
//
// | GroupBy           | array   | No   | Supports aggregation and sorting based on multiple specified traffic dimensions.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |                                          | -                                                                                                                                                                       |
//
// |                   | string  | No   | In the CBWP metric analysis scenario (where `TupleDimension` is not required), the following dimensions are supported:
//
//   - `PublicIpAddress`: the public IP address of the attached EIP.
//
//   - `BindingResourceType`: the type of the instance resource attached to the EIP.
//
//   - `BindingResourceId`: the ID of the instance resource attached to the EIP.
//
//   - `CbwpId`: the ID of the Internet Shared Bandwidth instance.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | ["BindingResourceId"]                    | - BindingResourceId
//
// - BindingResourceType
//
// - CbwpId
//
// - PublicIpAddress                                                                                           |
//
// | OrderBy           | string  | Yes   | Supports ranking traffic by the following metrics:
//
//   - `Bytes`: bandwidth
//
//   - `Packets`: number of packets                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | Bytes                                    | - Bytes
//
// - Packets                                                                                                                                                    |
//
// | Filter            | array   | No   | Specifies further filtering conditions for traffic to perform focused network traffic analysis.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |                                          | -                                                                                                                                                                       |
//
// |                   | object  | No   | The filtering conditions for traffic, which is a Key-Value-Operator object.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |                                          | -                                                                                                                                                                       |
//
// | key               | string  | No   | The supported condition label keys for filtering are as follows:
//
//   - Filter by condition. Supported keys:
//
//   - `PublicIpAddress`: the public IP address of the attached EIP. If Operator is set to like, you can specify only one value. If Operator is not set to like, you can specify multiple values.
//
//   - `BindingResourceType`: the type of the instance resource attached to the EIP. You can specify multiple values.
//
//   - `BindingResourceId`: the ID of the instance resource attached to the EIP. You can specify multiple values.
//
//   - `CbwpId`: the ID of the Internet Shared Bandwidth instance. This key is required. You can specify only one value.
//
//   - `InstanceId`: the ID of the EIP attached to the Internet Shared Bandwidth instance. You can specify multiple values.
//
//   - In the CBWP scenario, you can also filter by traffic metrics:
//
//   - `MinBytes`: the minimum traffic volume for sorting, in bytes. You can specify only one value.
//
//   - `MaxBytes`: the maximum traffic volume for sorting, in bytes. You can specify only one value.
//
//   - `MinPackages`: the minimum number of packets for sorting. You can specify only one value.
//
//   - `MaxPackages`: the maximum number of packets for sorting. You can specify only one value. | CbwpId                                   | - PublicIpAddress
//
// - InstanceId
//
// - BindingResourceType
//
// - BindingResourceId
//
// - CbwpId
//
// - MinBytes
//
// - MaxBytes
//
// - MinPackages
//
// - MaxPackages             |
//
// | value             | array   | No   | The values of the filter condition.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |                                          | -                                                                                                                                                                       |
//
// |                   | string  | No   | The filter value that corresponds to the filter key.
//
//	This parameter is required when the key is `CbwpId`. In this case, the value is also required and specifies the ID of a specific Internet Shared Bandwidth instance.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | cbwp-advb35j2jn3**	- | -                                                                                                                                                                       |
//
// | Operator          | string  | No   | The operator used for string matching on the specified value based on the key type. Some keys support specific operators. Default value: in.
//
// ● in: equal to
//
// ● not in: not equal to
//
// ● like: contains
//
// ● The `like` operator is supported only when the key is one of the following fields:
//
//   - `PublicIpAddress`
//
// Other fields support only the `in` and `not in` operators.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | in                                       | - not in
//
// - in
//
// - like                                                                                                                                              |
//
// | BeginTime         | long    | Yes  | The start time of the query. The value is a UNIX timestamp in milliseconds.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | 1638239092000                            | -                                                                                                                                                                       |
//
// | EndTime           | long    | Yes  | The end time of the query. The value is a UNIX timestamp in milliseconds.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | 1684373700099                            | -                                                                                                                                                                       |
//
// | Sort              | string  | No   | The sorting order for traffic analysis.
//
// ● ASC: ascending order.
//
// ● DESC: descending order.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | Desc                                     | - Desc
//
// - Asc                                                                                                                                                         |
//
// | TopN              | integer | No   | The number of entries to return for the traffic sorting query.
//
// You can specify a custom number. If this parameter is not specified, all traffic data that meets the specified conditions is sorted and analyzed within the performance limits of network traffic analysis feature.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | 10                                       | -                                                                                                                                                                       |
//
// | Language          | string  | No   | The language. Valid values: zh-CN and en-US.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | zh-CN                                    | - zh-CN
//
// - en-US                                                                                                                                                      |
//
// | NextToken         | string  | No   | The token for the next query. If this is the first query or no subsequent query is required, you do not need to specify this parameter. If a subsequent query is required, set this parameter to the NextToken value returned by the previous API call.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | 2A07PfBPlzmmNi/75Qca9SK73UfY48/+WBiREjfVfXqMQxtV8XckOg5lk7F2bhC+ | -                                                                                                                                                                       |
//
// | MaxResults        | integer | No   | The number of entries per page. Valid values: 1 to 100. Default value: 20.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | 20                                       | -                                                                                                                                                                       |
//
// | StorageInterval   | integer | No   | The storage bucket precision.
//
// The storage bucket precision is used to query data within a specified storage aggregation period. Two precision levels are supported: high precision (for example, 1 minute) and long period (for example, 1 day). The specific precision is determined by network traffic analysis sampling interval configured for high-precision or long-period traffic statistics when you create or modify a traffic analyzer.
//
// - The supported storage precisions for the tuples of a traffic analyzer are:
//
//   - `1`: 1 minute
//
//   - `10`: 10 minutes
//
//   - `60`: 60 minutes (1 hour)
//
//   - `1440`: 1440 minutes (1 day)
//
// - The storage bucket precision is typically used in the following two scenarios:
//
//   - High-precision traffic statistics: aggregation by 1 minute, 10 minutes, or 60 minutes.
//
//   - Long-period traffic statistics: aggregation by 1440 minutes (1 day).
//
// - You can specify a value for this parameter in a query to define the storage aggregation period. Examples:
//
//   - Set the value to `10` to query short-period data aggregated by 10 minutes.
//
//   - Set the value to `1440` to query long-period data aggregated by 1 day. | 10                                       | - 1
//
// - 10
//
// - 60
//
// - 1440                                                                                                                                        |
//
// ### Response parameters
//
// | Name                | Type   | Description                                                                            | Example                   | Valid values |
//
// |---------------------|--------|----------------------------------------------------------------------------------------|---------------------------|--------|
//
// |       | object | RpcResponse<ArrayList>                                                                |                           | -      |
//
// | RequestId           | string | The request ID.                                                                       |                           | -      |
//
// | NisTrafficRankingId | string | The ID of the traffic ranking analysis result. You must call the DescribeNisTrafficRanking operation to obtain the final analysis result. | task-6462a7b4c4a54b***	- | -      |
//
// @param tmpReq - StartNisTrafficRankingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StartNisTrafficRankingResponse
func (client *Client) StartNisTrafficRankingWithOptions(tmpReq *StartNisTrafficRankingRequest, runtime *dara.RuntimeOptions) (_result *StartNisTrafficRankingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &StartNisTrafficRankingShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Filter) {
		request.FilterShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Filter, dara.String("Filter"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.GroupBy) {
		request.GroupByShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.GroupBy, dara.String("GroupBy"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.BeginTime) {
		query["BeginTime"] = request.BeginTime
	}

	if !dara.IsNil(request.Direction) {
		query["Direction"] = request.Direction
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.FilterShrink) {
		query["Filter"] = request.FilterShrink
	}

	if !dara.IsNil(request.GroupByShrink) {
		query["GroupBy"] = request.GroupByShrink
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

	if !dara.IsNil(request.OrderBy) {
		query["OrderBy"] = request.OrderBy
	}

	if !dara.IsNil(request.RegionNo) {
		query["RegionNo"] = request.RegionNo
	}

	if !dara.IsNil(request.Sort) {
		query["Sort"] = request.Sort
	}

	if !dara.IsNil(request.StorageInterval) {
		query["StorageInterval"] = request.StorageInterval
	}

	if !dara.IsNil(request.TopN) {
		query["TopN"] = request.TopN
	}

	if !dara.IsNil(request.TrafficAnalyzerId) {
		query["TrafficAnalyzerId"] = request.TrafficAnalyzerId
	}

	if !dara.IsNil(request.TrafficScenario) {
		query["TrafficScenario"] = request.TrafficScenario
	}

	if !dara.IsNil(request.TupleDimension) {
		query["TupleDimension"] = request.TupleDimension
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StartNisTrafficRanking"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &StartNisTrafficRankingResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Triggers Network Intelligence Service (NIS) network traffic analysis to execute a traffic sorting node within a specified scope.
//
// Description:
//
// [Make sure that you fully understand the billing methods and pricing of NIS Traffic Analyzer before you call this operation.](https://www.alibabacloud.com/help/en/nis/product-overview/billing-method-new-version)
//
// Before you call this operation, you must create a traffic analyzer and add a data source.
//
// [Create a traffic analyzer](https://www.alibabacloud.com/help/en/nis/user-guide/traffic-analyzer-management#39d1693bce6yp)
//
// [Add a data source](https://www.alibabacloud.com/help/en/nis/user-guide/data-source-management#73845748bfstv)
//
// Supported analysis scenarios:
//
// - All VPC network traffic analysis
//
// - Internet VPC network traffic analysis
//
// - All transit router network traffic analysis
//
// - Internet Shared Bandwidth metric analysis
//
// ## All VPC flow log analysis.
//
// ### Request parameters
//
// | Name              | Type     | Required | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | Example                                     | Valid values                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
//
// |-------------------|----------|------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
//
// | RegionNo          | string   | Yes   | The region where the resource is located.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | cn-shanghai                              | -                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
//
// | TrafficAnalyzerId | string   | Yes   | The network traffic analysis ID.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | nta-262****ca07f                         | -                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
//
// | TrafficScenario   | string   | Yes   | The supported analysis scenario:
//
// ● All VPC flow log analysis                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | Fixed value: VpcFlowLogAll                    | VpcFlowLogAll                                                                                                                                                                                                                                                                                                                                                                                                                                         |
//
// | Direction         | string   | Yes   | The network traffic direction based on Alibaba Cloud resources. ● In: inbound traffic to the elastic network interface (ENI).
//
// ● Out: outbound traffic from the ENI.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | In                         |  - In
//
// - Out                                                                                                                                                                                                                                                                                                                                                                                                                                            |
//
// | TupleDimension    | string   | Yes   | The aggregation dimension for traffic storage.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | Tuple1                 | - Tuple1
//
// - Tuple2
//
// - Tuple5                                                                                                                                                                                                                                                                                                                                                                                                                              |
//
// | GroupBy           | array    | No   | The dimensions for traffic aggregation and sorting.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |  | -                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
//
// |                   | string   | No   | Specifies the traffic aggregation dimension based on the TupleDimension field. Valid values:
//
// When TupleDimension is set to Tuple1, the following values are supported:
//
//	VpcId: the VPC ID.
//
//	VSwitchId: the vSwitch (branch) ID.
//
//	NetworkInterfaceId: the elastic network interface controller (NIC) ID.
//
//	EcsId: the cloud server ECS ID.
//
//	CloudIp: the cloud IP address.
//
// When TupleDimension is set to Tuple2, the following values are supported:
//
//	VpcId: the VPC ID.
//
//	VSwitchId: the vSwitch (branch) ID.
//
//	NetworkInterfaceId: the elastic network interface controller (NIC) ID.
//
//	EcsId: the cloud server ECS ID.
//
//	SourceIp: the source IP address.
//
//	DestinationIp: the destination IP address.
//
//	TrafficPath: the traffic path.
//
// When TupleDimension is set to Tuple5, the following values are supported:
//
//	VpcId: the VPC ID.
//
//	VSwitchId: the vSwitch (branch) ID.
//
//	NetworkInterfaceId: the elastic network interface controller (NIC) ID.
//
//	EcsId: the cloud server ECS ID.
//
//	SourceIp: the source IP address.
//
//	DestinationIp: the destination IP address.
//
//	TrafficPath: the traffic path.
//
//	SourcePort: the source port.
//
//	DestinationPort: the destination port.
//
//	Protocol: the network protocol. | ["VpcId"]                                | - VpcId
//
// - VSwitchId
//
// - CloudIp
//
// - SourceIp
//
// - DestinationIp
//
// - Protocol
//
// - SourcePort
//
// - DestinationPort
//
// - TrafficPath
//
// - Country
//
// - Province
//
// - City
//
// - Isp
//
// - Asn                                                                                                                                                                                                                                          |
//
// | OrderBy           | string   | Yes   | Specifies the metric for sorting traffic based on the TrafficScenario field. Valid values:
//
// When TrafficScenario is set to VpcFlowLogAll or VpcFlowLogInternet (VPC flow log scenario):
//
// Bytes: the bandwidth.
//
// Packets: the number of packets.
//
// RoundTripTime: the TCP round-trip time (RTT).                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | Bytes                                    | - Bytes
//
// - Packets
//
// - RoundTripTime                                                                                                                                                                                                                                                                                                                                                                                                                     |
//
// | Filter            | array    | No   | Specifies the conditional filters for traffic to perform focused network traffic analysis.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |                                          | -                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
//
// |                   | object   | No   | The key-value-operator object that specifies the conditional filters for traffic.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |                                          | -                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
//
// | key               | string   | No   | The conditional label key for filtering. Valid values:
//
// When TupleDimension is set to a 1-tuple:
//
//	FlowAction: the action type to execute on the traffic after it matches a rule or policy. (**Required**. Only one value is supported.)
//
//	VpcId: the VPC ID. (Multiple values are supported.)
//
//	VSwitchId: the vSwitch (branch) ID. (Multiple values are supported.)
//
//	NetworkInterfaceId: the elastic network interface controller (NIC) ID. (Multiple values are supported.)
//
//	EcsId: the cloud server ECS ID. (Multiple values are supported.)
//
//	CloudIp: the cloud IP address. (Multiple values are supported.)
//
// When TupleDimension is set to a 2-tuple:
//
//	FlowAction: the action type to execute on the traffic after it matches a rule or policy. (**Required**. Only one value is supported.)
//
//	VpcId: the VPC ID. (Multiple values are supported.)
//
//	VSwitchId: the vSwitch (branch) ID. (Multiple values are supported.)
//
//	NetworkInterfaceId: the elastic network interface controller (NIC) ID. (Multiple values are supported.)
//
//	EcsId: the cloud server ECS ID. (Multiple values are supported.)
//
//	SourceIp: the source IP address. (Multiple values are supported.)
//
//	DestinationIp: the destination IP address. (Multiple values are supported.)
//
//	TrafficPath: the traffic path. (Multiple values are supported.)
//
// When TupleDimension is set to a 5-tuple:
//
//	FlowAction: the action type to execute on the traffic after it matches a rule or policy. (**Required**. Only one value is supported.)
//
//	VpcId: the VPC ID. (Multiple values are supported.)
//
//	VSwitchId: the vSwitch (branch) ID. (Multiple values are supported.)
//
//	NetworkInterfaceId: the elastic network interface controller (NIC) ID. (Multiple values are supported.)
//
//	EcsId: the cloud server ECS ID. (Multiple values are supported.)
//
//	SourceIp: the source IP address.
//
//	DestinationIp: the destination IP address.
//
//	TrafficPath: the traffic path. (Multiple values are supported.)
//
//	SourcePort: the source port. (Multiple values are supported.)
//
//	DestinationPort: the destination port. (Multiple values are supported.)
//
//	Protocol: the network protocol. (Multiple values are supported.)
//
// In VPC scenarios, you can also filter by traffic metrics:
//
//	MinBytes: the minimum traffic volume for sorting, in bytes. (Only one value is supported.)
//
//	MaxBytes: the maximum traffic volume for sorting, in bytes. (Only one value is supported.)
//
//	MinRoundTripTime: the minimum RTT for sorting, in milliseconds. (Only one value is supported.)
//
//	MaxRoundTripTime: the maximum RTT for sorting, in milliseconds. (Only one value is supported.)
//
//	MinPackages: the minimum number of packets for sorting. (Only one value is supported.)
//
//	MaxPackages: the maximum number of packets for sorting. (Only one value is supported.) | FlowAction                               | - FlowAction
//
// - VpcId
//
// - VSwitchId
//
// - NetworkInterfaceId
//
// - CloudIp
//
// - DestinationIp
//
// - SourceIp
//
// - EcsId
//
// - TrafficPath
//
// - SourcePort
//
// - DestinationPort
//
// - Protocol
//
// - MinBytes
//
// - MaxBytes
//
// - MinRoundTripTime
//
// - MaxRoundTripTime
//
// - MinPackages
//
// - MaxPackages                                                                                                                |
//
// | value             | array    | No   | The values of the conditional filter.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |                                          | -                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
//
// |                   | string   | No   | The conditional filter value corresponding to the key type.
//
// When the key is FlowAction, valid values are:
//
//	ACCEPT (default value: Accept): the traffic allowed by security groups and network ACLs.
//
//	REJECT: traffic that security groups and network ACLs deny.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | Accept                                   | When the key is FlowAction: ACCEPT or REJECT.                                                                                                                                                                                                                                                                                                                                                                                                              |
//
// | Operator          | string   | No   | The operator used for character string matching on the specified value based on the key type. Default value: in. Valid values:
//
// in: equal to.
//
// not in: not equal to.
//
// like: contains.
//
// The support for the like operator depends on the TupleDimension and TrafficScenario fields:
//
// When TrafficScenario is set to VpcFlowLogAll or VpcFlowLogInternet (VPC flow log scenario):
//
// The like operator is supported when the key is set to one of the following fields:
//
//	CloudIp
//
//	SourceIp
//
//	DestinationIp
//
// For other fields, only the in and not in operators are supported.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | in                                       | - not in
//
// - in
//
// - like                                                                                                                                                                                                                                                                                                                                                                                                                                   |
//
// | BeginTime         | long     | Yes   | The start time of the query. The value is a UNIX timestamp in milliseconds.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | 1638239092000                            | -                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
//
// | EndTime           | long     | Yes   | The millisecond timestamp of the end time of the query.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | 1684373700099                            | -                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
//
// | Sort              | string   | No   | The sorting method for traffic analysis. Valid values:
//
// ● ASC: sorts in ascending order.
//
// ● DESC: sorts in descending order.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | Desc                                     | - Desc
//
// - Asc                                                                                                                                                                                                                                                                                                                                                                                                                                           |
//
// | TopN              | integer  | No   | The number of entries to return for the traffic sorting query.
//
// You can specify a custom number. If you do not specify this parameter, all traffic data is sorted and analyzed based on the specified conditions within the performance limits of network traffic analysis data.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | 10                                       | -                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
//
// | Language          | string   | No   | The language. Valid values: zh-CN and en-US.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | zh-CN                                    | - zh-CN
//
// - en-US                                                                                                                                                                                                                                                                                                                                                                                                                                        |
//
// | NextToken         | string   | No   | The token used to start the next query. Leave this parameter empty for the first query or when no subsequent query is required. For subsequent queries, set this parameter to the NextToken value returned by the previous API call.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | 2A07PfBPlzmmNi/75Qca9SK73UfY48/+WBiREjfVfXqMQxtV8XckOg5lk7F2bhC+ | -                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
//
// | MaxResults        | integer  | No   | The number of entries per page. Valid values: 1 to 100. Default value: 20.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | 20                                       |                                                                                                                                                                                                                                                                                                                                                                                                                                         |
//
// | StorageInterval   | integer  | No   | The precision of the storage bucket.
//
// The storage bucket precision is used to query data for a specified storage aggregation period. It supports high precision (such as 1 minute) or long periods (such as 1 day). The specific precision is determined by network traffic analysis sampling interval for high-precision traffic statistics or long-period traffic statistics when you create or edit a traffic analyzer.
//
// - The storage precision supported by the tuples of the traffic analyzer includes:
//
//   - `1`: 1 minute
//
//   - `10`: 10 minutes
//
//   - `60`: 60 minutes (1 hour)
//
//   - `1440`: 1440 minutes (1 day)
//
// - The storage bucket precision can be used for two typical purposes:
//
//   - High-precision traffic statistics: such as 1-minute, 10-minute, or 60-minute aggregation.
//
//   - Long-period traffic statistics: such as 1440-minute (1-day) aggregation.
//
// - Specify a value for this parameter in a query to specify the storage aggregation period. Examples:
//
//   - Set to `10`: queries short-period data aggregated at a 10-minute granularity.
//
//   - Set to `1440`: queries long-period data aggregated at a 1-day granularity. | 10                                       | - 1
//
// - 10
//
// - 60
//
// - 1440                                                                                                                                                                                                                                                                                                                                                                                                                                   |
//
// ### Response parameters
//
// | Parameter           | Type   | Description                                                                                       | Example                    | Valid values |
//
// |---------------------|--------|--------------------------------------------------------------------------------------------|---------------------------|--------|
//
// |       | object | RpcResponse <ArrayList>                                                                    |                           | -      |
//
// | RequestId           | string | The request ID.                                                                                   | 4DAC4BE1-BEEA-5D84-BE06-E1B796F3B941 | -      |
//
// | NisTrafficRankingId | string | The ID of the result for the current traffic sorting analysis. You must call the DescribeNisTrafficRanking operation to obtain the final analysis result.    | task-6462a7b4c4a54b***	- | -      |
//
// ## Internet VPC flow log analysis.
//
// ### Request parameters
//
// | Name | Type | Required | Description | Example | Valid values |
//
// |---|---|---|---|---|---|
//
// | RegionNo | string | Yes | The region where the resource is located. | cn-shanghai | - |
//
// | TrafficAnalyzerId | string | Yes | The network traffic analysis ID. | nta-262****ca07f | - |
//
// | TrafficScenario | string | Yes | The supported analysis scenario:
//
// ● VPC flow log analysis for the Internet | Fixed value: VpcFlowLogInternet | VpcFlowLogInternet |
//
// | Direction | string | Yes | The traffic direction based on Alibaba Cloud resources.
//
// ● In: inbound traffic to the ENI.
//
// ● Out: outbound traffic from the ENI. | In | - In
//
// - Out |
//
// | TupleDimension | string | Yes | The aggregation dimension for traffic storage. | Tuple1 | - Tuple1
//
// - Tuple2
//
// - Tuple5 |
//
// | GroupBy | array | No | The traffic dimensions used for aggregation and sorting. | | - |
//
// | | string | No | The aggregation dimensions for traffic. The valid values vary based on the TupleDimension parameter:
//
// ● If TupleDimension is set to Tuple1, valid values are:
//
//	■ VpcId: the VPC ID.
//
//	■ VSwitchId: the vSwitch ID.
//
//	■ NetworkInterfaceId: the ID of the elastic network interface controller (NIC).
//
//	■ EcsId: the ECS server ID.
//
//	■ CloudIp: the cloud IP address.
//
// ● If TupleDimension is set to Tuple2, valid values are:
//
//	■ VpcId: the VPC ID.
//
//	■ VSwitchId: the vSwitch ID.
//
//	■ NetworkInterfaceId: the ID of the elastic network interface controller (NIC).
//
//	■ EcsId: the ECS server ID.
//
//	■ SourceIp: the source IP address.
//
//	■ DestinationIp: the destination IP address.
//
//	■ TrafficPath: the traffic path.
//
//	■ `Country`: the country of the client.
//
//	■ `Province`: the province of the client.
//
//	■ `City`: the city of the client.
//
//	■ `Isp`: the ISP.
//
//	■ `Asn`: the autonomous system number.
//
// ● If TupleDimension is set to Tuple5, valid values are:
//
//	■ VpcId: the VPC ID.
//
//	■ VSwitchId: the vSwitch ID.
//
//	■ NetworkInterfaceId: the ID of the elastic network interface controller (NIC).
//
//	■ EcsId: the ECS server ID.
//
//	■ SourceIp: the source IP address.
//
//	■ DestinationIp: the destination IP address.
//
//	■ TrafficPath: the traffic path.
//
//	■ SourcePort: the source port.
//
//	■ DestinationPort: the destination port.
//
//	■ Protocol: the network protocol.
//
//	■ Country: the country of the client.
//
//	■ Province: the province of the client.
//
//	■ City: the city of the client.
//
//	■ Isp: the ISP.
//
//	■ Asn: the autonomous system number. | ["VpcId"] | - VpcId
//
// - VSwitchId
//
// - CloudIp
//
// - SourceIp
//
// - DestinationIp
//
// - Protocol
//
// - SourcePort
//
// - DestinationPort
//
// - TrafficPath
//
// - Country
//
// - Province
//
// - City
//
// - Isp
//
// - Asn |
//
// | OrderBy | string | Yes | The metric used to rank traffic. Valid values: Bytes, Packets, and RoundTripTime. | Bytes | - Bytes
//
// - Packets
//
// - RoundTripTime |
//
// | Filter            | array   | No   | The filters for focused network traffic analysis.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |                                          | -                                                                                                                                                                                                                                                                                                                |
//
// |                   | object  | No   | The Key-Value-Operator object that specifies the filtering criteria for traffic.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |                                          | -                                                                                                                                                                                                                                                                                                                |
//
// | key               | string  | No   | The condition label key for filtering. Valid values:
//
// - When `TupleDimension` is 1-tuple:
//
//   - `FlowAction`: the action type to execute on the traffic after it matches the corresponding rule or policy. This parameter is required and does not support multiple values.
//
//   - `VpcId`: the VPC ID. Multiple values are supported.
//
//   - `VSwitchId`: the vSwitch ID. Multiple values are supported.
//
//   - `NetworkInterfaceId`: the ID of the ENI. Multiple values are supported.
//
//   - `EcsId`: the cloud server ECS ID. Multiple values are supported.
//
//   - `CloudIp`: the cloud IP address. Multiple values are supported.
//
// - When `TupleDimension` is 2-tuple:
//
//   - `FlowAction`: the action type to execute on the traffic after it matches the corresponding rule or policy. This parameter is required and does not support multiple values.
//
//   - `VpcId`: the VPC ID. Multiple values are supported.
//
//   - `VSwitchId`: the vSwitch ID. Multiple values are supported.
//
//   - `NetworkInterfaceId`: the ID of the ENI. Multiple values are supported.
//
//   - `EcsId`: the cloud server ECS ID. Multiple values are supported.
//
//   - `SourceIp`: the source IP address. Multiple values are supported.
//
//   - `DestinationIp`: the destination IP address. Multiple values are supported.
//
//   - `TrafficPath`: the traffic path. Multiple values are supported.
//
//   - `ClientCountry`: filters network traffic analysis scope by country. Multiple values are supported.
//
//   - `ClientCity`: filters network traffic analysis scope by city. Multiple values are supported.
//
//   - `ClientAsn`: filters network traffic analysis scope by ASN. Multiple values are supported.
//
//   - `ClientIsp`: filters network traffic analysis scope by client ISP. Multiple values are supported.
//
// - When `TupleDimension` is 5-tuple:
//
//   - `FlowAction`: the action type to execute on the traffic after it matches the corresponding rule or policy. This parameter is required and does not support multiple values.
//
//   - `VpcId`: the VPC ID. Multiple values are supported.
//
//   - `VSwitchId`: the vSwitch ID. Multiple values are supported.
//
//   - `NetworkInterfaceId`: the ID of the ENI. Multiple values are supported.
//
//   - `EcsId`: the cloud server ECS ID. Multiple values are supported.
//
//   - `SourceIp`: the source IP address.
//
//   - `DestinationIp`: the destination IP address.
//
//   - `TrafficPath`: the traffic path. Multiple values are supported.
//
//   - `SourcePort`: the source port. Multiple values are supported.
//
//   - `DestinationPort`: the destination port. Multiple values are supported.
//
//   - `Protocol`: the network protocol. Multiple values are supported.
//
//   - `ClientCountry`: filters network traffic analysis scope by country. Multiple values are supported.
//
//   - `ClientCity`: filters network traffic analysis scope by city. Multiple values are supported.
//
//   - `ClientAsn`: filters network traffic analysis scope by ASN. Multiple values are supported.
//
//   - `ClientIsp`: filters network traffic analysis scope by client ISP. Multiple values are supported.
//
// - In VPC scenarios, you can also filter by traffic metrics:
//
//   - `MinBytes`: the minimum traffic volume for sorting, in bytes. Does not support multiple values.
//
//   - `MaxBytes`: the maximum traffic volume for sorting, in bytes. Does not support multiple values.
//
//   - `MinRoundTripTime`: the minimum RTT for sorting, in milliseconds. Does not support multiple values.
//
//   - `MaxRoundTripTime`: the maximum RTT for sorting, in milliseconds. Does not support multiple values.
//
//   - `MinPackages`: the minimum number of packets for sorting. Does not support multiple values.
//
//   - `MaxPackages`: the maximum number of packets for sorting. Does not support multiple values. | FlowAction                               | - FlowAction
//
// - VpcId
//
// - VSwitchId
//
// - NetworkInterfaceId
//
// - CloudIp
//
// - DestinationIp
//
// - SourceIp
//
// - EcsId
//
// - TrafficPath
//
// - ClientCountry
//
// - ClientCity
//
// - ClientAsn
//
// - ClientIsp
//
// - SourcePort
//
// - DestinationPort
//
// - Protocol
//
// - MinBytes
//
// - MaxBytes
//
// - MinRoundTripTime
//
// - MaxRoundTripTime
//
// - MinPackages
//
// - MaxPackages |
//
// | value             | array   | No   | The values of the filter.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |                                          | -                                                                                                                                                                                                                                                                                                                |
//
// |                   | string  | No   | The filter value corresponding to the filter key type.
//
//   - When the key is `FlowAction`, valid values are:
//
//   - `ACCEPT` (default value is `Accept`): traffic allowed by security groups and network ACLs.
//
//   - `REJECT`: traffic that security groups and network ACLs deny.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | Accept                                   | -                                                                                                                                                                                                                                                                                                                |
//
// | Operator          | string  | No   | The operator used for character string matching on the specified value based on the key type. Valid values (default value: in):
//
// ● in: equal to.
//
// ● not in: not equal to.
//
// ● like: contains.
//
// ● The `like` operator is supported only when the key is one of the following fields:
//
//	○ CloudIp
//
//	○ SourceIp
//
//	○ DestinationIp
//
// Other fields support only the `in` and `not in` operators.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | in                                       | -  not in
//
//   - in
//
//   - like                                                                                                                                                                                                                                                                                                     |
//
// | BeginTime         | long    | Yes  | The start time of the query. The value is a UNIX timestamp in milliseconds.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | 1638239092000                            | -                                                                                                                                                                                                                                                                                                                |
//
// | EndTime           | long    | Yes  | The end time of the query. The value is a UNIX timestamp in milliseconds.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | 1684373700099                            | -                                                                                                                                                                                                                                                                                                                |
//
// | Sort              | string  | No   | The sorting method for network traffic analysis. Valid values:
//
// ● ASC: ascending order.
//
// ● DESC: descending order.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | Desc                                     | - Desc
//
// - Asc                                                                                                                                                                                                                                                                                                   |
//
// | TopN              | integer | No   | The number of entries to return for the traffic sorting query. You can specify a custom number. If this parameter is not specified, all traffic data that meets the specified conditions is sorted and analyzed within the performance limits of the network traffic analysis feature.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | 10                                       | -                                                                                                                                                                                                                                                                                                                |
//
// | Language          | string  | No   | The language. Valid values: zh-CN and en-US.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | zh-CN                                    | - zh-CN
//
// - en-US                                                                                                                                                                                                                                                                                               |
//
// | NextToken         | string  | No   | The token for the next query. If this is the first query or no subsequent query is required, you do not need to specify this parameter. If a subsequent query is required, set this parameter to the NextToken value returned from the previous API call.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | 2A07PfBPlzmmNi/75Qca9SK73UfY48/+WBiREjfVfXqMQxtV8XckOg5lk7F2bhC+ | -                                                                                                                                                                                                                                                                                                                |
//
// | MaxResults        | integer | No   | The paging size. Valid values: 1 to 100. Default value: 20.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | 20                                       | -                                                                                                                                                                                                                                                                                                                |
//
// | StorageInterval   | integer | No   | The storage bucket precision property.
//
// The storage bucket precision is used to query the specified storage aggregation epoch. It supports high precision (such as 1 minute) or long epochs (such as 1 day). The specific precision is determined by the traffic analysis sampling interval for high-precision traffic statistics or long-epoch traffic statistics when you create or edit a network traffic analysis analyzer.
//
// - The storage precisions supported by the tuples of the network traffic analysis analyzer are:
//
//   - `1`: 1 minute.
//
//   - `10`: 10 minutes.
//
//   - `60`: 60 minutes (1 hour).
//
//   - `1440`: 1440 minutes (1 day).
//
// - The storage bucket precision can be used for two typical purposes:
//
//   - High-precision traffic statistics: such as 1-minute, 10-minute, or 60-minute aggregation.
//
//   - Long-epoch traffic statistics: such as 1440-minute (1-day) aggregation.
//
// - You can specify a value for this parameter during a query to specify the storage aggregation epoch to query. Examples:
//
//   - Set the value to `10` to query short-epoch data aggregated at a 10-minute granularity.
//
//   - Set the value to `1440` to query long-epoch data aggregated at a 1-day granularity. | 10                                       | - 1
//
// - 10
//
// - 60
//
// - 1440                                                                                                                                                                                                                                                                                       |
//
// ### Response elements
//
// | Name                | Type   | Description                                                                                   | Example                    | Enum values |
//
// |---------------------|--------|-----------------------------------------------------------------------------------------------|----------------------------|-------------|
//
// |                     | object | RpcResponse<ArrayList>                                                                        |                            | -           |
//
// | RequestId           | string | The request ID.                                                                               |                            | -           |
//
// | NisTrafficRankingId | string | The ID of the result for the current traffic ranking analysis. You must call the DescribeNisTrafficRanking operation to obtain the final analysis result. | task-6462a7b4c4a54b***	- | -           |
//
// ## All TR flow log analysis - cross-region TR.
//
// ### Request parameters
//
// | Name              | Type    | Required | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | Example                                     | Enum values                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                  |
//
// |-------------------|---------|----------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|---------------------------------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
//
// | RegionNo          | string  | Yes      | The region where the resource resides.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | cn-shanghai                                 | -                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
//
// | TrafficAnalyzerId | string  | Yes      | The ID of the network traffic analysis.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | nta-262****ca07f                            | -                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |
//
// | TrafficScenario   | string  | Yes      | The supported analysis scenario:
//
// ● All TR flow log analysis                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | Fixed value: TRFlowLog                      | TRFlowLog                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
//
// | Direction         | string  | Yes      | The traffic direction based on Alibaba Cloud resources. Valid values:
//
// ● In: inbound traffic to the transit router (TR).
//
// ● Out: outbound traffic from the TR.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | In                                          | - In
//
// - Out                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |
//
// | TupleDimension    | string  | No       | The aggregation dimension for traffic storage.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | Tuple2                                      | - Tuple2
//
// - Tuple5                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
//
// | GroupBy           | array   | No   | Specifies the traffic dimensions for aggregation and sorting.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |                                          | -                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
//
// |                   | string  | No   | (In the forwarding router (TR) flow log scenario with adaptive tuples, `TupleDimension` is not required.) Valid values:
//
// - `TransitRouterAttachmentId`: the ID of the network instance connection. This parameter is required.
//
//   - `TransitRouterId`: the ID of the forwarding router instance.
//
//   - `SourceIp`: the source IP address.
//
//   - `DestinationIp`: the destination IP address.
//
//   - `Dscp`: the Differentiated Services Code Point (DSCP).
//
//   - `Protocol`: the network protocol.
//
//   - `SourcePort`: the source port.
//
//   - `DestinationPort`: the destination port.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | ["TransitRouterAttachmentId"]            |  - TransitRouterAttachmentId
//
//   - TransitRouterId
//
//   - SourceIp
//
//   - DestinationIp
//
//   - Dscp
//
//   - Protocol
//
//   - SourcePort
//
//   - DestinationPort                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
//
// | OrderBy           | string  | Yes   | Specifies the metric used to rank traffic. Valid values:
//
//   - `Bytes`: bandwidth.
//
//   - `Packets`: number of packets.
//
//   - `PacketsLostNoRoute`: packet loss due to no route.
//
//   - `PacketsLostBlackhole`: packet loss due to blackhole route.
//
//   - `PacketsLostTTLExpired`: packet loss due to TTL timeout.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | Bytes                                    | - Bytes
//
// - Packets
//
// - PacketsLostNoRoute
//
// - PacketsLostBlackhole
//
// - PacketsLostTTLExpired                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
//
// | Filter            | array   | No   | Specifies the filter conditions for traffic to perform focused network traffic analysis.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |                                          | -                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
//
// |                   | object  | No   | Specifies the filter conditions for traffic as a Key-Value-Operator object.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |                                          | -                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
//
// | key               | string  | No   | The conditional label key used for filtering. Valid values:
//
// - When querying 2-tuples or when adaptive tuples resolve to 2-tuples, the following keys are supported:
//
//   - `TransitRouterAttachmentId`: the ID of the network instance connection. This parameter is required. Multiple values are not supported.
//
//   - `TransitRouterPairAttachmentId`: the ID of the peer forwarding router connection. Multiple values are supported.
//
//   - `TransitRouterId`: the ID of the forwarding router instance. Multiple values are supported.
//
//   - `SourceIp`: the source IP address. If Operator is set to like, multiple values are not supported. If Operator is not set to like, multiple values are supported.
//
//   - `DestinationIp`: the destination IP address. If Operator is set to like, multiple values are not supported. If Operator is not set to like, multiple values are supported.
//
//   - `Dscp`: the Differentiated Services Code Point (DSCP). Multiple values are supported.
//
//   - When querying 5-tuples or when adaptive tuples resolve to 5-tuples, the following keys are supported in addition to the 2-tuple keys:
//
//   - `Protocol`: the network protocol. Multiple values are supported.
//
//   - `SourcePort`: the source port. Multiple values are supported.
//
//   - `DestinationPort`: the destination port. Multiple values are supported.
//
//   - In the forwarding router scenario, you can also filter by traffic metrics:
//
//   - `MinBytes`: the minimum traffic volume for sorting, in bytes. Multiple values are not supported.
//
//   - `MaxBytes`: the maximum traffic volume for sorting, in bytes. Multiple values are not supported.
//
//   - `MinPackages`: the minimum number of packets for sorting. Multiple values are not supported.
//
//   - `MaxPackages`: the maximum number of packets for sorting. Multiple values are not supported.
//
//   - `MinPacketsLostNoRoute`: minimum packet loss due to no route. Multiple values are not supported.
//
//   - `MinPacketsLostBlackhole`: minimum packet loss due to blackhole route. Multiple values are not supported.
//
//   - `MinPacketsLostTTLExpired`: minimum packet loss due to TTL timeout. Multiple values are not supported.
//
//   - `MaxPacketsLostNoRoute`: maximum packet loss due to no route. Multiple values are not supported.
//
//   - `MaxPacketsLostBlackhole`: maximum packet loss due to blackhole route. Multiple values are not supported.
//
//   - `MaxPacketsLostTTLExpired`: maximum packet loss due to TTL timeout. Multiple values are not supported. | TransitRouterAttachmentId                | - TransitRouterAttachmentId
//
// - TransitRouterPairAttachmentId
//
// - TransitRouterId
//
// - SourceIp
//
// - DestinationIp
//
// - Dscp
//
// - Protocol
//
// - SourcePort
//
// - DestinationPort
//
// - MinBytes
//
// - MaxBytes
//
// - MinPackages
//
// - MaxPackages
//
// - MinPacketsLostBlackhole
//
// - MaxPacketsLostBlackhole
//
// - MinPacketsLostNoRoute
//
// - MaxPacketsLostNoRoute
//
// - MinPacketsLostTTLExpired
//
// - MaxPacketsLostTTLExpired |
//
// | value             | array   | No   | The conditional value.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 |                                          | -                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
//
// |                   | string  | No   | The filter value corresponding to the filter key.
//
// If the key is set to TransitRouterAttachmentId, this parameter is required, and the corresponding value is also required.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | tr-attach-dsvbe32hr**	- | -                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
//
// | Operator          | string  | No   | Specifies the operator used for character string matching on the specified value based on the key type. Some keys support operators. Valid values (default value: in):
//
// ● in: equal to
//
// ● not in: not equal to
//
// ● like: contains
//
// ● The like operator is supported only when the key is one of the following fields:
//
//	○ SourceIp
//
//	○ DestinationIp
//
// Other fields support only the in and not in operators.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | in                                       | - not in
//
// - in
//
// - like                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             |
//
// | BeginTime         | long    | Yes   | The millisecond UNIX timestamp of the start time for the query.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | 1638239092000                            | -                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
//
// | EndTime           | long    | Yes   | The millisecond UNIX timestamp of the end time for the query.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | 1684373700099                            | -                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
//
// | Sort              | string  | No   | Specifies the sorting order for network traffic analysis.
//
// ● ASC: ascending order.
//
// ● DESC: descending order.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | Desc                                     | - Desc
//
// - Asc                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        |
//
// | TopN              | integer | No   | Specifies the number of entries to return for the traffic sorting query.
//
// You can specify a custom number. If this parameter is not specified, all traffic data that meets the specified conditions is sorted and analyzed within the performance limits of the network traffic analysis feature.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   | 10                                       | -                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
//
// | Language          | string  | No   | The language. Valid values: zh-CN and en-US.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | zh-CN                                    | - zh-CN
//
// - en-US                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     |
//
// | NextToken         | string  | No   | The token for the next query. If this is the first query or no subsequent query is required, you do not need to specify this parameter. If a subsequent query is required, set this parameter to the NextToken value returned in the previous API call.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | 2A07PfBPlzmmNi/75Qca9SK73UfY48/+WBiREjfVfXqMQxtV8XckOg5lk7F2bhC+ | -                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
//
// | MaxResults        | integer | No   | The paging size. Valid values: 1 to 100. Default value: 20.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | 20                                       | -                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      |
//
// | StorageInterval   | integer | No   | The storage bucket precision property.
//
// The storage bucket precision is used to query data aggregated over a specified storage epoch. Two precision levels are supported: high precision (for example, 1 minute) and long epoch (for example, 1 day). The specific precision is determined by the network traffic analysis sampling interval configured for high-precision or long-epoch traffic statistics when you create or edit a traffic analyzer.
//
// - The storage precisions supported by the tuples of a traffic analyzer are:
//
//   - `1`: 1 minute
//
//   - `10`: 10 minutes
//
//   - `60`: 60 minutes (1 hour)
//
//   - `1440`: 1440 minutes (1 day)
//
// - The storage bucket precision is active for two typical purposes:
//
//   - High-precision traffic statistics: aggregation over 1 minute, 10 minutes, or 60 minutes.
//
//   - Long-epoch traffic statistics: aggregation over 1440 minutes (1 day).
//
// - You can specify a value for this parameter in a query to define the storage aggregation epoch. Examples:
//
//   - Set the value to `10` to query short-epoch data aggregated at a 10-minute granularity.
//
//   - Set the value to `1440` to query long-epoch data aggregated at a 1-day granularity. | 10                                       | - 1
//
// - 10
//
// - 60
//
// - 1440                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            |
//
// ### Response parameters
//
// | Name                | Type   | Description                                                                                   | Example                    | Valid values |
//
// |---------------------|--------|----------------------------------------------------------------------------------------|---------------------------|--------|
//
// |       | object | RpcResponse<ArrayList>                                                                |                           | -      |
//
// | RequestId           | string | The request ID.                                                                              |                           | -      |
//
// | NisTrafficRankingId | string | The ID of the traffic sorting analysis result. You must call the DescribeNisTrafficRanking operation to obtain the final analysis result. | task-6462a7b4c4a54b***	- | -      |
//
// ## Internet Shared Bandwidth metric analysis.
//
// ### Request parameters
//
// | Name              | Type    | Required | Description                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | Example                                     | Valid values                                                                                                                                                                  |
//
// |-------------------|---------|------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
//
// | RegionNo          | string  | Yes   | The region where the resource is located.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                | cn-shanghai                              | -                                                                                                                                                                       |
//
// | TrafficAnalyzerId | string  | Yes   | The ID of the traffic analyzer.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | nta-262****ca07f                         | -                                                                                                                                                                       |
//
// | TrafficScenario   | string  | Yes   | The supported analysis scenarios:
//
// ● Shared bandwidth metric analysis.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | Fixed value: CbwpMetric                       | CbwpMetric                                                                                                                                                              |
//
// | Direction         | string  | Yes   | The traffic direction based on Alibaba Cloud resources.
//
// ● In: inbound traffic to the EIP.
//
// ● Out: outbound traffic from the EIP.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              | In                                       | -In
//
// -Out                                                                                                                                                            |
//
// | TupleDimension    | string  | No   | The traffic storage aggregation dimension.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                           | Tuple1                                   | -Tuple1                                                                                                                                                                 |
//
// | GroupBy           | array   | No   | Supports aggregation and sorting based on multiple specified traffic dimensions.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    |                                          | -                                                                                                                                                                       |
//
// |                   | string  | No   | In the CBWP metric analysis scenario (where `TupleDimension` is not required), the following dimensions are supported:
//
//   - `PublicIpAddress`: the public IP address of the attached EIP.
//
//   - `BindingResourceType`: the type of the instance resource attached to the EIP.
//
//   - `BindingResourceId`: the ID of the instance resource attached to the EIP.
//
//   - `CbwpId`: the ID of the Internet Shared Bandwidth instance.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                     | ["BindingResourceId"]                    | - BindingResourceId
//
// - BindingResourceType
//
// - CbwpId
//
// - PublicIpAddress                                                                                           |
//
// | OrderBy           | string  | Yes   | Supports ranking traffic by the following metrics:
//
//   - `Bytes`: bandwidth
//
//   - `Packets`: number of packets                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | Bytes                                    | - Bytes
//
// - Packets                                                                                                                                                    |
//
// | Filter            | array   | No   | Specifies further filtering conditions for traffic to perform focused network traffic analysis.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |                                          | -                                                                                                                                                                       |
//
// |                   | object  | No   | The filtering conditions for traffic, which is a Key-Value-Operator object.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              |                                          | -                                                                                                                                                                       |
//
// | key               | string  | No   | The supported condition label keys for filtering are as follows:
//
//   - Filter by condition. Supported keys:
//
//   - `PublicIpAddress`: the public IP address of the attached EIP. If Operator is set to like, you can specify only one value. If Operator is not set to like, you can specify multiple values.
//
//   - `BindingResourceType`: the type of the instance resource attached to the EIP. You can specify multiple values.
//
//   - `BindingResourceId`: the ID of the instance resource attached to the EIP. You can specify multiple values.
//
//   - `CbwpId`: the ID of the Internet Shared Bandwidth instance. This key is required. You can specify only one value.
//
//   - `InstanceId`: the ID of the EIP attached to the Internet Shared Bandwidth instance. You can specify multiple values.
//
//   - In the CBWP scenario, you can also filter by traffic metrics:
//
//   - `MinBytes`: the minimum traffic volume for sorting, in bytes. You can specify only one value.
//
//   - `MaxBytes`: the maximum traffic volume for sorting, in bytes. You can specify only one value.
//
//   - `MinPackages`: the minimum number of packets for sorting. You can specify only one value.
//
//   - `MaxPackages`: the maximum number of packets for sorting. You can specify only one value. | CbwpId                                   | - PublicIpAddress
//
// - InstanceId
//
// - BindingResourceType
//
// - BindingResourceId
//
// - CbwpId
//
// - MinBytes
//
// - MaxBytes
//
// - MinPackages
//
// - MaxPackages             |
//
// | value             | array   | No   | The values of the filter condition.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |                                          | -                                                                                                                                                                       |
//
// |                   | string  | No   | The filter value that corresponds to the filter key.
//
//	This parameter is required when the key is `CbwpId`. In this case, the value is also required and specifies the ID of a specific Internet Shared Bandwidth instance.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | cbwp-advb35j2jn3**	- | -                                                                                                                                                                       |
//
// | Operator          | string  | No   | The operator used for string matching on the specified value based on the key type. Some keys support specific operators. Default value: in.
//
// ● in: equal to
//
// ● not in: not equal to
//
// ● like: contains
//
// ● The `like` operator is supported only when the key is one of the following fields:
//
//   - `PublicIpAddress`
//
// Other fields support only the `in` and `not in` operators.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               | in                                       | - not in
//
// - in
//
// - like                                                                                                                                              |
//
// | BeginTime         | long    | Yes  | The start time of the query. The value is a UNIX timestamp in milliseconds.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                        | 1638239092000                            | -                                                                                                                                                                       |
//
// | EndTime           | long    | Yes  | The end time of the query. The value is a UNIX timestamp in milliseconds.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          | 1684373700099                            | -                                                                                                                                                                       |
//
// | Sort              | string  | No   | The sorting order for traffic analysis.
//
// ● ASC: ascending order.
//
// ● DESC: descending order.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                    | Desc                                     | - Desc
//
// - Asc                                                                                                                                                         |
//
// | TopN              | integer | No   | The number of entries to return for the traffic sorting query.
//
// You can specify a custom number. If this parameter is not specified, all traffic data that meets the specified conditions is sorted and analyzed within the performance limits of network traffic analysis feature.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                 | 10                                       | -                                                                                                                                                                       |
//
// | Language          | string  | No   | The language. Valid values: zh-CN and en-US.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       | zh-CN                                    | - zh-CN
//
// - en-US                                                                                                                                                      |
//
// | NextToken         | string  | No   | The token for the next query. If this is the first query or no subsequent query is required, you do not need to specify this parameter. If a subsequent query is required, set this parameter to the NextToken value returned by the previous API call.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             | 2A07PfBPlzmmNi/75Qca9SK73UfY48/+WBiREjfVfXqMQxtV8XckOg5lk7F2bhC+ | -                                                                                                                                                                       |
//
// | MaxResults        | integer | No   | The number of entries per page. Valid values: 1 to 100. Default value: 20.                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         | 20                                       | -                                                                                                                                                                       |
//
// | StorageInterval   | integer | No   | The storage bucket precision.
//
// The storage bucket precision is used to query data within a specified storage aggregation period. Two precision levels are supported: high precision (for example, 1 minute) and long period (for example, 1 day). The specific precision is determined by network traffic analysis sampling interval configured for high-precision or long-period traffic statistics when you create or modify a traffic analyzer.
//
// - The supported storage precisions for the tuples of a traffic analyzer are:
//
//   - `1`: 1 minute
//
//   - `10`: 10 minutes
//
//   - `60`: 60 minutes (1 hour)
//
//   - `1440`: 1440 minutes (1 day)
//
// - The storage bucket precision is typically used in the following two scenarios:
//
//   - High-precision traffic statistics: aggregation by 1 minute, 10 minutes, or 60 minutes.
//
//   - Long-period traffic statistics: aggregation by 1440 minutes (1 day).
//
// - You can specify a value for this parameter in a query to define the storage aggregation period. Examples:
//
//   - Set the value to `10` to query short-period data aggregated by 10 minutes.
//
//   - Set the value to `1440` to query long-period data aggregated by 1 day. | 10                                       | - 1
//
// - 10
//
// - 60
//
// - 1440                                                                                                                                        |
//
// ### Response parameters
//
// | Name                | Type   | Description                                                                            | Example                   | Valid values |
//
// |---------------------|--------|----------------------------------------------------------------------------------------|---------------------------|--------|
//
// |       | object | RpcResponse<ArrayList>                                                                |                           | -      |
//
// | RequestId           | string | The request ID.                                                                       |                           | -      |
//
// | NisTrafficRankingId | string | The ID of the traffic ranking analysis result. You must call the DescribeNisTrafficRanking operation to obtain the final analysis result. | task-6462a7b4c4a54b***	- | -      |
//
// @param request - StartNisTrafficRankingRequest
//
// @return StartNisTrafficRankingResponse
func (client *Client) StartNisTrafficRanking(request *StartNisTrafficRankingRequest) (_result *StartNisTrafficRankingResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &StartNisTrafficRankingResponse{}
	_body, _err := client.StartNisTrafficRankingWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates an inspection task.
//
// @param request - UpdateNisInspectionTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateNisInspectionTaskResponse
func (client *Client) UpdateNisInspectionTaskWithOptions(request *UpdateNisInspectionTaskRequest, runtime *dara.RuntimeOptions) (_result *UpdateNisInspectionTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InspectionTaskId) {
		query["InspectionTaskId"] = request.InspectionTaskId
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateNisInspectionTask"),
		Version:     dara.String("2021-12-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateNisInspectionTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates an inspection task.
//
// @param request - UpdateNisInspectionTaskRequest
//
// @return UpdateNisInspectionTaskResponse
func (client *Client) UpdateNisInspectionTask(request *UpdateNisInspectionTaskRequest) (_result *UpdateNisInspectionTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateNisInspectionTaskResponse{}
	_body, _err := client.UpdateNisInspectionTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) sendNapalStreamMessageWithSSE_opYieldFunc(_yield chan *SendNapalStreamMessageResponse, _yieldErr chan error, tmpReq *SendNapalStreamMessageRequest, runtime *dara.RuntimeOptions) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err := tmpReq.Validate()
		if _err != nil {
			_yieldErr <- _err
			return
		}
	}
	request := &SendNapalStreamMessageShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Configuration) {
		request.ConfigurationShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Configuration, dara.String("Configuration"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Message) {
		request.MessageShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Message, dara.String("Message"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Metadata) {
		request.MetadataShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Metadata, dara.String("Metadata"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ConfigurationShrink) {
		body["Configuration"] = request.ConfigurationShrink
	}

	if !dara.IsNil(request.MessageShrink) {
		body["Message"] = request.MessageShrink
	}

	if !dara.IsNil(request.MetadataShrink) {
		body["Metadata"] = request.MetadataShrink
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SendNapalStreamMessage"),
		Version:     dara.String("2021-12-16"),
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
