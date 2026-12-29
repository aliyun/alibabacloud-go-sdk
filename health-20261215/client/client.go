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
	client.ProductId = dara.String("Health")
	gatewayClient, _err := gatewayclient.NewClient()
	if _err != nil {
		return _err
	}

	client.Spi = gatewayClient
	client.EndpointRule = dara.String("central")
	client.EndpointMap = map[string]*string{
		"cn-hangzhou": dara.String("health-vpc.cn-hangzhou.aliyuncs.com"),
	}
	_err = client.CheckConfig(config)
	if _err != nil {
		return _err
	}
	client.Endpoint, _err = client.GetEndpoint(dara.String("health"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// 查询服务事件基础信息
//
// @param request - GetIncidentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetIncidentResponse
func (client *Client) GetIncidentWithOptions(request *GetIncidentRequest, runtime *dara.RuntimeOptions) (_result *GetIncidentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IncidentId) {
		query["IncidentId"] = request.IncidentId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetIncident"),
		Version:     dara.String("2026-12-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetIncidentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询服务事件基础信息
//
// @param request - GetIncidentRequest
//
// @return GetIncidentResponse
func (client *Client) GetIncident(request *GetIncidentRequest) (_result *GetIncidentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetIncidentResponse{}
	_body, _err := client.GetIncidentWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询当前用户的服务事件OpenAPI灰度状态
//
// @param request - GetIncidentApiGrayStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetIncidentApiGrayStatusResponse
func (client *Client) GetIncidentApiGrayStatusWithOptions(request *GetIncidentApiGrayStatusRequest, runtime *dara.RuntimeOptions) (_result *GetIncidentApiGrayStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{}
	params := &openapiutil.Params{
		Action:      dara.String("GetIncidentApiGrayStatus"),
		Version:     dara.String("2026-12-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetIncidentApiGrayStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询当前用户的服务事件OpenAPI灰度状态
//
// @param request - GetIncidentApiGrayStatusRequest
//
// @return GetIncidentApiGrayStatusResponse
func (client *Client) GetIncidentApiGrayStatus(request *GetIncidentApiGrayStatusRequest) (_result *GetIncidentApiGrayStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetIncidentApiGrayStatusResponse{}
	_body, _err := client.GetIncidentApiGrayStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询服务事件影响产品
//
// @param request - ListIncidentImpactProductsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListIncidentImpactProductsResponse
func (client *Client) ListIncidentImpactProductsWithOptions(request *ListIncidentImpactProductsRequest, runtime *dara.RuntimeOptions) (_result *ListIncidentImpactProductsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IncidentId) {
		query["IncidentId"] = request.IncidentId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListIncidentImpactProducts"),
		Version:     dara.String("2026-12-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListIncidentImpactProductsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询服务事件影响产品
//
// @param request - ListIncidentImpactProductsRequest
//
// @return ListIncidentImpactProductsResponse
func (client *Client) ListIncidentImpactProducts(request *ListIncidentImpactProductsRequest) (_result *ListIncidentImpactProductsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListIncidentImpactProductsResponse{}
	_body, _err := client.ListIncidentImpactProductsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询服务事件影响地域
//
// @param request - ListIncidentImpactRegionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListIncidentImpactRegionsResponse
func (client *Client) ListIncidentImpactRegionsWithOptions(request *ListIncidentImpactRegionsRequest, runtime *dara.RuntimeOptions) (_result *ListIncidentImpactRegionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IncidentId) {
		query["IncidentId"] = request.IncidentId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListIncidentImpactRegions"),
		Version:     dara.String("2026-12-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListIncidentImpactRegionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询服务事件影响地域
//
// @param request - ListIncidentImpactRegionsRequest
//
// @return ListIncidentImpactRegionsResponse
func (client *Client) ListIncidentImpactRegions(request *ListIncidentImpactRegionsRequest) (_result *ListIncidentImpactRegionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListIncidentImpactRegionsResponse{}
	_body, _err := client.ListIncidentImpactRegionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 分页查询服务事件影响资源
//
// @param request - ListIncidentImpactResourcesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListIncidentImpactResourcesResponse
func (client *Client) ListIncidentImpactResourcesWithOptions(request *ListIncidentImpactResourcesRequest, runtime *dara.RuntimeOptions) (_result *ListIncidentImpactResourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IncidentId) {
		query["IncidentId"] = request.IncidentId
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListIncidentImpactResources"),
		Version:     dara.String("2026-12-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListIncidentImpactResourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 分页查询服务事件影响资源
//
// @param request - ListIncidentImpactResourcesRequest
//
// @return ListIncidentImpactResourcesResponse
func (client *Client) ListIncidentImpactResources(request *ListIncidentImpactResourcesRequest) (_result *ListIncidentImpactResourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListIncidentImpactResourcesResponse{}
	_body, _err := client.ListIncidentImpactResourcesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询服务事件处理进展
//
// @param request - ListIncidentProgressRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListIncidentProgressResponse
func (client *Client) ListIncidentProgressWithOptions(request *ListIncidentProgressRequest, runtime *dara.RuntimeOptions) (_result *ListIncidentProgressResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IncidentId) {
		query["IncidentId"] = request.IncidentId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListIncidentProgress"),
		Version:     dara.String("2026-12-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListIncidentProgressResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询服务事件处理进展
//
// @param request - ListIncidentProgressRequest
//
// @return ListIncidentProgressResponse
func (client *Client) ListIncidentProgress(request *ListIncidentProgressRequest) (_result *ListIncidentProgressResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListIncidentProgressResponse{}
	_body, _err := client.ListIncidentProgressWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 分页查询服务事件列表（含已完成）
//
// @param request - ListIncidentsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListIncidentsResponse
func (client *Client) ListIncidentsWithOptions(request *ListIncidentsRequest, runtime *dara.RuntimeOptions) (_result *ListIncidentsResponse, _err error) {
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

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.RegionCode) {
		query["RegionCode"] = request.RegionCode
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListIncidents"),
		Version:     dara.String("2026-12-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListIncidentsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 分页查询服务事件列表（含已完成）
//
// @param request - ListIncidentsRequest
//
// @return ListIncidentsResponse
func (client *Client) ListIncidents(request *ListIncidentsRequest) (_result *ListIncidentsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListIncidentsResponse{}
	_body, _err := client.ListIncidentsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询进行中的服务异常事件列表
//
// @param request - ListServiceIncidentsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListServiceIncidentsResponse
func (client *Client) ListServiceIncidentsWithOptions(request *ListServiceIncidentsRequest, runtime *dara.RuntimeOptions) (_result *ListServiceIncidentsResponse, _err error) {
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

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.RegionCode) {
		query["RegionCode"] = request.RegionCode
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListServiceIncidents"),
		Version:     dara.String("2026-12-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListServiceIncidentsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询进行中的服务异常事件列表
//
// @param request - ListServiceIncidentsRequest
//
// @return ListServiceIncidentsResponse
func (client *Client) ListServiceIncidents(request *ListServiceIncidentsRequest) (_result *ListServiceIncidentsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListServiceIncidentsResponse{}
	_body, _err := client.ListServiceIncidentsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询服务事件支持的产品数据集
//
// @param request - ListSupportedProductsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSupportedProductsResponse
func (client *Client) ListSupportedProductsWithOptions(request *ListSupportedProductsRequest, runtime *dara.RuntimeOptions) (_result *ListSupportedProductsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{}
	params := &openapiutil.Params{
		Action:      dara.String("ListSupportedProducts"),
		Version:     dara.String("2026-12-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSupportedProductsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询服务事件支持的产品数据集
//
// @param request - ListSupportedProductsRequest
//
// @return ListSupportedProductsResponse
func (client *Client) ListSupportedProducts(request *ListSupportedProductsRequest) (_result *ListSupportedProductsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListSupportedProductsResponse{}
	_body, _err := client.ListSupportedProductsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 查询服务事件支持的地域数据集
//
// @param request - ListSupportedRegionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSupportedRegionsResponse
func (client *Client) ListSupportedRegionsWithOptions(request *ListSupportedRegionsRequest, runtime *dara.RuntimeOptions) (_result *ListSupportedRegionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{}
	params := &openapiutil.Params{
		Action:      dara.String("ListSupportedRegions"),
		Version:     dara.String("2026-12-15"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSupportedRegionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 查询服务事件支持的地域数据集
//
// @param request - ListSupportedRegionsRequest
//
// @return ListSupportedRegionsResponse
func (client *Client) ListSupportedRegions(request *ListSupportedRegionsRequest) (_result *ListSupportedRegionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListSupportedRegionsResponse{}
	_body, _err := client.ListSupportedRegionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}
