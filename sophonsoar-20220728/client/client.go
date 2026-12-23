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
	client.ProductId = dara.String("sophonsoar")
	gatewayClient, _err := gatewayclient.NewClient()
	if _err != nil {
		return _err
	}

	client.Spi = gatewayClient
	client.EndpointRule = dara.String("regional")
	client.EndpointMap = map[string]*string{
		"public": dara.String("sophonsoar.aliyuncs.com"),
	}
	_err = client.CheckConfig(config)
	if _err != nil {
		return _err
	}
	client.Endpoint, _err = client.GetEndpoint(dara.String("sophonsoar"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// Compares the configuration information of two published versions of a playbook.
//
// @param request - ComparePlaybooksRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ComparePlaybooksResponse
func (client *Client) ComparePlaybooksWithOptions(request *ComparePlaybooksRequest, runtime *dara.RuntimeOptions) (_result *ComparePlaybooksResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.NewPlaybookReleaseId) {
		query["NewPlaybookReleaseId"] = request.NewPlaybookReleaseId
	}

	if !dara.IsNil(request.OldPlaybookReleaseId) {
		query["OldPlaybookReleaseId"] = request.OldPlaybookReleaseId
	}

	if !dara.IsNil(request.PlaybookUuid) {
		query["PlaybookUuid"] = request.PlaybookUuid
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ComparePlaybooks"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ComparePlaybooksResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Compares the configuration information of two published versions of a playbook.
//
// @param request - ComparePlaybooksRequest
//
// @return ComparePlaybooksResponse
func (client *Client) ComparePlaybooks(request *ComparePlaybooksRequest) (_result *ComparePlaybooksResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ComparePlaybooksResponse{}
	_body, _err := client.ComparePlaybooksWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Converts the playbook flowchart configuration format from XML to X6. This operation is used for backward compatibility with historical data. Earlier versions used the XML format for playbook configuration, which was later changed to the X6 format.
//
// Description:
//
// Before you use this operation, make sure that you fully understand the billing method <props="china">and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas) of the Security Orchestration Automation Response (SOAR) product (threat analysis and response log ingestion traffic).
//
// @param request - ConvertPlaybookRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ConvertPlaybookResponse
func (client *Client) ConvertPlaybookWithOptions(request *ConvertPlaybookRequest, runtime *dara.RuntimeOptions) (_result *ConvertPlaybookResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RoleFor) {
		query["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.RoleType) {
		query["RoleType"] = request.RoleType
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Taskflow) {
		body["Taskflow"] = request.Taskflow
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ConvertPlaybook"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ConvertPlaybookResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Converts the playbook flowchart configuration format from XML to X6. This operation is used for backward compatibility with historical data. Earlier versions used the XML format for playbook configuration, which was later changed to the X6 format.
//
// Description:
//
// Before you use this operation, make sure that you fully understand the billing method <props="china">and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas) of the Security Orchestration Automation Response (SOAR) product (threat analysis and response log ingestion traffic).
//
// @param request - ConvertPlaybookRequest
//
// @return ConvertPlaybookResponse
func (client *Client) ConvertPlaybook(request *ConvertPlaybookRequest) (_result *ConvertPlaybookResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ConvertPlaybookResponse{}
	_body, _err := client.ConvertPlaybookWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Copies a playbook.
//
// Description:
//
// Before using this operation, make sure that you fully understand the billing method <props="china">and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas) of the response orchestration product (threat analysis and response log ingestion traffic).
//
// @param request - CopyPlaybookRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CopyPlaybookResponse
func (client *Client) CopyPlaybookWithOptions(request *CopyPlaybookRequest, runtime *dara.RuntimeOptions) (_result *CopyPlaybookResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RoleFor) {
		query["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.RoleType) {
		query["RoleType"] = request.RoleType
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["Description"] = request.Description
	}

	if !dara.IsNil(request.DisplayName) {
		body["DisplayName"] = request.DisplayName
	}

	if !dara.IsNil(request.ReleaseVersion) {
		body["ReleaseVersion"] = request.ReleaseVersion
	}

	if !dara.IsNil(request.SourcePlaybookUuid) {
		body["SourcePlaybookUuid"] = request.SourcePlaybookUuid
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CopyPlaybook"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CopyPlaybookResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Copies a playbook.
//
// Description:
//
// Before using this operation, make sure that you fully understand the billing method <props="china">and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas) of the response orchestration product (threat analysis and response log ingestion traffic).
//
// @param request - CopyPlaybookRequest
//
// @return CopyPlaybookResponse
func (client *Client) CopyPlaybook(request *CopyPlaybookRequest) (_result *CopyPlaybookResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CopyPlaybookResponse{}
	_body, _err := client.CopyPlaybookWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an initialized playbook.
//
// @param request - CreatePlaybookRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreatePlaybookResponse
func (client *Client) CreatePlaybookWithOptions(request *CreatePlaybookRequest, runtime *dara.RuntimeOptions) (_result *CreatePlaybookResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["Description"] = request.Description
	}

	if !dara.IsNil(request.DisplayName) {
		body["DisplayName"] = request.DisplayName
	}

	if !dara.IsNil(request.InputParams) {
		body["InputParams"] = request.InputParams
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.OutputParams) {
		body["OutputParams"] = request.OutputParams
	}

	if !dara.IsNil(request.TaskflowType) {
		body["TaskflowType"] = request.TaskflowType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreatePlaybook"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreatePlaybookResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an initialized playbook.
//
// @param request - CreatePlaybookRequest
//
// @return CreatePlaybookResponse
func (client *Client) CreatePlaybook(request *CreatePlaybookRequest) (_result *CreatePlaybookResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreatePlaybookResponse{}
	_body, _err := client.CreatePlaybookWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Debugs a playbook.
//
// @param request - DebugPlaybookRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DebugPlaybookResponse
func (client *Client) DebugPlaybookWithOptions(request *DebugPlaybookRequest, runtime *dara.RuntimeOptions) (_result *DebugPlaybookResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.PlaybookUuid) {
		body["PlaybookUuid"] = request.PlaybookUuid
	}

	if !dara.IsNil(request.Record) {
		body["Record"] = request.Record
	}

	if !dara.IsNil(request.Taskflow) {
		body["Taskflow"] = request.Taskflow
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DebugPlaybook"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DebugPlaybookResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Debugs a playbook.
//
// @param request - DebugPlaybookRequest
//
// @return DebugPlaybookResponse
func (client *Client) DebugPlaybook(request *DebugPlaybookRequest) (_result *DebugPlaybookResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DebugPlaybookResponse{}
	_body, _err := client.DebugPlaybookWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes the asset information of a component configuration.
//
// @param request - DeleteComponentAssetRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteComponentAssetResponse
func (client *Client) DeleteComponentAssetWithOptions(request *DeleteComponentAssetRequest, runtime *dara.RuntimeOptions) (_result *DeleteComponentAssetResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AssetId) {
		query["AssetId"] = request.AssetId
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteComponentAsset"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteComponentAssetResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes the asset information of a component configuration.
//
// @param request - DeleteComponentAssetRequest
//
// @return DeleteComponentAssetResponse
func (client *Client) DeleteComponentAsset(request *DeleteComponentAssetRequest) (_result *DeleteComponentAssetResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteComponentAssetResponse{}
	_body, _err := client.DeleteComponentAssetWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a specified custom playbook.
//
// @param request - DeletePlaybookRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeletePlaybookResponse
func (client *Client) DeletePlaybookWithOptions(request *DeletePlaybookRequest, runtime *dara.RuntimeOptions) (_result *DeletePlaybookResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.PlaybookUuid) {
		body["PlaybookUuid"] = request.PlaybookUuid
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeletePlaybook"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeletePlaybookResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a specified custom playbook.
//
// @param request - DeletePlaybookRequest
//
// @return DeletePlaybookResponse
func (client *Client) DeletePlaybook(request *DeletePlaybookRequest) (_result *DeletePlaybookResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeletePlaybookResponse{}
	_body, _err := client.DeletePlaybookWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the API operations of the cloud service.
//
// Description:
//
// 请确保在使用该接口前，已充分了解响应编排产品（即威胁分析与响应日志接入流量）的收费方式和[价格](https://www.aliyun.com/price/product#/sas/detail/sas)。
//
// @param request - DescribeApiListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeApiListResponse
func (client *Client) DescribeApiListWithOptions(request *DescribeApiListRequest, runtime *dara.RuntimeOptions) (_result *DescribeApiListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RoleFor) {
		query["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.RoleType) {
		query["RoleType"] = request.RoleType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeApiList"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeApiListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the API operations of the cloud service.
//
// Description:
//
// 请确保在使用该接口前，已充分了解响应编排产品（即威胁分析与响应日志接入流量）的收费方式和[价格](https://www.aliyun.com/price/product#/sas/detail/sas)。
//
// @param request - DescribeApiListRequest
//
// @return DescribeApiListResponse
func (client *Client) DescribeApiList(request *DescribeApiListRequest) (_result *DescribeApiListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeApiListResponse{}
	_body, _err := client.DescribeApiListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the asset metadata of a component, which specifies the fields that constitute the asset information.
//
// Description:
//
// Before you call this operation, you must activate the Cloud Threat Detection and Response (CTDR) service in Security Center. You can obtain the component name by calling the DescribeComponentList operation. When you call this operation, you must provide the PlaybookUuid of the playbook.
//
// @param request - DescribeComponentAssetFormRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeComponentAssetFormResponse
func (client *Client) DescribeComponentAssetFormWithOptions(request *DescribeComponentAssetFormRequest, runtime *dara.RuntimeOptions) (_result *DescribeComponentAssetFormResponse, _err error) {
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
		Action:      dara.String("DescribeComponentAssetForm"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeComponentAssetFormResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the asset metadata of a component, which specifies the fields that constitute the asset information.
//
// Description:
//
// Before you call this operation, you must activate the Cloud Threat Detection and Response (CTDR) service in Security Center. You can obtain the component name by calling the DescribeComponentList operation. When you call this operation, you must provide the PlaybookUuid of the playbook.
//
// @param request - DescribeComponentAssetFormRequest
//
// @return DescribeComponentAssetFormResponse
func (client *Client) DescribeComponentAssetForm(request *DescribeComponentAssetFormRequest) (_result *DescribeComponentAssetFormResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeComponentAssetFormResponse{}
	_body, _err := client.DescribeComponentAssetFormWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the list of assets for a specified component.
//
// @param request - DescribeComponentAssetsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeComponentAssetsResponse
func (client *Client) DescribeComponentAssetsWithOptions(request *DescribeComponentAssetsRequest, runtime *dara.RuntimeOptions) (_result *DescribeComponentAssetsResponse, _err error) {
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
		Action:      dara.String("DescribeComponentAssets"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeComponentAssetsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the list of assets for a specified component.
//
// @param request - DescribeComponentAssetsRequest
//
// @return DescribeComponentAssetsResponse
func (client *Client) DescribeComponentAssets(request *DescribeComponentAssetsRequest) (_result *DescribeComponentAssetsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeComponentAssetsResponse{}
	_body, _err := client.DescribeComponentAssetsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the list of common components available to the user.
//
// @param request - DescribeComponentListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeComponentListResponse
func (client *Client) DescribeComponentListWithOptions(request *DescribeComponentListRequest, runtime *dara.RuntimeOptions) (_result *DescribeComponentListResponse, _err error) {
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
		Action:      dara.String("DescribeComponentList"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeComponentListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the list of common components available to the user.
//
// @param request - DescribeComponentListRequest
//
// @return DescribeComponentListResponse
func (client *Client) DescribeComponentList(request *DescribeComponentListRequest) (_result *DescribeComponentListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeComponentListResponse{}
	_body, _err := client.DescribeComponentListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the list of predefined components available to the user.
//
// @param request - DescribeComponentPlaybookRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeComponentPlaybookResponse
func (client *Client) DescribeComponentPlaybookWithOptions(request *DescribeComponentPlaybookRequest, runtime *dara.RuntimeOptions) (_result *DescribeComponentPlaybookResponse, _err error) {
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
		Action:      dara.String("DescribeComponentPlaybook"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeComponentPlaybookResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the list of predefined components available to the user.
//
// @param request - DescribeComponentPlaybookRequest
//
// @return DescribeComponentPlaybookResponse
func (client *Client) DescribeComponentPlaybook(request *DescribeComponentPlaybookRequest) (_result *DescribeComponentPlaybookResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeComponentPlaybookResponse{}
	_body, _err := client.DescribeComponentPlaybookWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the JavaScript file of a component for page rendering.
//
// Description:
//
// When you call this operation, include the view type parameter RoleType in the request to specify the account scope of the query. A value of **0*	- indicates the current Alibaba Cloud account view, and **1*	- indicates the view of all accounts in the enterprise. This parameter is not listed in the request parameters. Explicitly pass this parameter with the values described above.
//
// @param request - DescribeComponentsJsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeComponentsJsResponse
func (client *Client) DescribeComponentsJsWithOptions(request *DescribeComponentsJsRequest, runtime *dara.RuntimeOptions) (_result *DescribeComponentsJsResponse, _err error) {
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
		Action:      dara.String("DescribeComponentsJs"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeComponentsJsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the JavaScript file of a component for page rendering.
//
// Description:
//
// When you call this operation, include the view type parameter RoleType in the request to specify the account scope of the query. A value of **0*	- indicates the current Alibaba Cloud account view, and **1*	- indicates the view of all accounts in the enterprise. This parameter is not listed in the request parameters. Explicitly pass this parameter with the values described above.
//
// @param request - DescribeComponentsJsRequest
//
// @return DescribeComponentsJsResponse
func (client *Client) DescribeComponentsJs(request *DescribeComponentsJsRequest) (_result *DescribeComponentsJsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeComponentsJsResponse{}
	_body, _err := client.DescribeComponentsJsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of deduplicated published playbook versions.
//
// Description:
//
// When you call this operation, the request must include the RoleType parameter to specify the account scope for the query: **0*	- indicates the current Alibaba Cloud account view, and **1*	- indicates the view of all accounts in the enterprise. This parameter is not listed in the request parameters. Explicitly pass this parameter with one of the preceding values.
//
// @param request - DescribeDistinctReleasesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDistinctReleasesResponse
func (client *Client) DescribeDistinctReleasesWithOptions(request *DescribeDistinctReleasesRequest, runtime *dara.RuntimeOptions) (_result *DescribeDistinctReleasesResponse, _err error) {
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
		Action:      dara.String("DescribeDistinctReleases"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDistinctReleasesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of deduplicated published playbook versions.
//
// Description:
//
// When you call this operation, the request must include the RoleType parameter to specify the account scope for the query: **0*	- indicates the current Alibaba Cloud account view, and **1*	- indicates the view of all accounts in the enterprise. This parameter is not listed in the request parameters. Explicitly pass this parameter with one of the preceding values.
//
// @param request - DescribeDistinctReleasesRequest
//
// @return DescribeDistinctReleasesResponse
func (client *Client) DescribeDistinctReleases(request *DescribeDistinctReleasesRequest) (_result *DescribeDistinctReleasesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDistinctReleasesResponse{}
	_body, _err := client.DescribeDistinctReleasesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the enumeration information required by the product.
//
// @param request - DescribeEnumItemsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeEnumItemsResponse
func (client *Client) DescribeEnumItemsWithOptions(request *DescribeEnumItemsRequest, runtime *dara.RuntimeOptions) (_result *DescribeEnumItemsResponse, _err error) {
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
		Action:      dara.String("DescribeEnumItems"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeEnumItemsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the enumeration information required by the product.
//
// @param request - DescribeEnumItemsRequest
//
// @return DescribeEnumItemsResponse
func (client *Client) DescribeEnumItems(request *DescribeEnumItemsRequest) (_result *DescribeEnumItemsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeEnumItemsResponse{}
	_body, _err := client.DescribeEnumItemsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of executable playbooks for configuring an automatic response plan.
//
// @param request - DescribeExecutePlaybooksRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeExecutePlaybooksResponse
func (client *Client) DescribeExecutePlaybooksWithOptions(request *DescribeExecutePlaybooksRequest, runtime *dara.RuntimeOptions) (_result *DescribeExecutePlaybooksResponse, _err error) {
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
		Action:      dara.String("DescribeExecutePlaybooks"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeExecutePlaybooksResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of executable playbooks for configuring an automatic response plan.
//
// @param request - DescribeExecutePlaybooksRequest
//
// @return DescribeExecutePlaybooksResponse
func (client *Client) DescribeExecutePlaybooks(request *DescribeExecutePlaybooksRequest) (_result *DescribeExecutePlaybooksResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeExecutePlaybooksResponse{}
	_body, _err := client.DescribeExecutePlaybooksWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the global and general configuration information for the service.
//
// Description:
//
// When you call this operation, the request must include the RoleType parameter to specify the account scope covered by the query. A value of **0*	- indicates the view of the current Alibaba Cloud account, and a value of **1*	- indicates the view of all accounts in the enterprise. This parameter is not listed separately in the request parameter list. Explicitly pass this parameter with the preceding values.
//
// @param request - DescribeFieldRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeFieldResponse
func (client *Client) DescribeFieldWithOptions(request *DescribeFieldRequest, runtime *dara.RuntimeOptions) (_result *DescribeFieldResponse, _err error) {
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
		Action:      dara.String("DescribeField"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeFieldResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the global and general configuration information for the service.
//
// Description:
//
// When you call this operation, the request must include the RoleType parameter to specify the account scope covered by the query. A value of **0*	- indicates the view of the current Alibaba Cloud account, and a value of **1*	- indicates the view of all accounts in the enterprise. This parameter is not listed separately in the request parameter list. Explicitly pass this parameter with the preceding values.
//
// @param request - DescribeFieldRequest
//
// @return DescribeFieldResponse
func (client *Client) DescribeField(request *DescribeFieldRequest) (_result *DescribeFieldResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeFieldResponse{}
	_body, _err := client.DescribeFieldWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the group list of Alibaba Cloud products.
//
// Description:
//
// Before using this operation, make sure that you fully understand the billing method <props="china">and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas) of the response orchestration product (threat analysis and response log ingestion traffic).
//
// @param request - DescribeGroupProductionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeGroupProductionsResponse
func (client *Client) DescribeGroupProductionsWithOptions(request *DescribeGroupProductionsRequest, runtime *dara.RuntimeOptions) (_result *DescribeGroupProductionsResponse, _err error) {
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
		Action:      dara.String("DescribeGroupProductions"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeGroupProductionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the group list of Alibaba Cloud products.
//
// Description:
//
// Before using this operation, make sure that you fully understand the billing method <props="china">and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas) of the response orchestration product (threat analysis and response log ingestion traffic).
//
// @param request - DescribeGroupProductionsRequest
//
// @return DescribeGroupProductionsResponse
func (client *Client) DescribeGroupProductions(request *DescribeGroupProductionsRequest) (_result *DescribeGroupProductionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeGroupProductionsResponse{}
	_body, _err := client.DescribeGroupProductionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Dynamically generates the output schema information for each node of a playbook based on the latest execution record.
//
// @param request - DescribeLatestRecordSchemaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeLatestRecordSchemaResponse
func (client *Client) DescribeLatestRecordSchemaWithOptions(request *DescribeLatestRecordSchemaRequest, runtime *dara.RuntimeOptions) (_result *DescribeLatestRecordSchemaResponse, _err error) {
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
		Action:      dara.String("DescribeLatestRecordSchema"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeLatestRecordSchemaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Dynamically generates the output schema information for each node of a playbook based on the latest execution record.
//
// @param request - DescribeLatestRecordSchemaRequest
//
// @return DescribeLatestRecordSchemaResponse
func (client *Client) DescribeLatestRecordSchema(request *DescribeLatestRecordSchemaRequest) (_result *DescribeLatestRecordSchemaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeLatestRecordSchemaResponse{}
	_body, _err := client.DescribeLatestRecordSchemaWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Returns the reference paths for component inputs in a playbook orchestration.
//
// @param request - DescribeNodeParamTagsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeNodeParamTagsResponse
func (client *Client) DescribeNodeParamTagsWithOptions(request *DescribeNodeParamTagsRequest, runtime *dara.RuntimeOptions) (_result *DescribeNodeParamTagsResponse, _err error) {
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
		Action:      dara.String("DescribeNodeParamTags"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeNodeParamTagsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Returns the reference paths for component inputs in a playbook orchestration.
//
// @param request - DescribeNodeParamTagsRequest
//
// @return DescribeNodeParamTagsResponse
func (client *Client) DescribeNodeParamTags(request *DescribeNodeParamTagsRequest) (_result *DescribeNodeParamTagsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeNodeParamTagsResponse{}
	_body, _err := client.DescribeNodeParamTagsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of notification message templates.
//
// Description:
//
// Before using this operation, make sure that you fully understand the billing method <props="china">and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas) of the response orchestration product (threat analysis and response log ingestion traffic).
//
// @param request - DescribeNotifyTemplateListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeNotifyTemplateListResponse
func (client *Client) DescribeNotifyTemplateListWithOptions(request *DescribeNotifyTemplateListRequest, runtime *dara.RuntimeOptions) (_result *DescribeNotifyTemplateListResponse, _err error) {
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
		Action:      dara.String("DescribeNotifyTemplateList"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeNotifyTemplateListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of notification message templates.
//
// Description:
//
// Before using this operation, make sure that you fully understand the billing method <props="china">and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas) of the response orchestration product (threat analysis and response log ingestion traffic).
//
// @param request - DescribeNotifyTemplateListRequest
//
// @return DescribeNotifyTemplateListResponse
func (client *Client) DescribeNotifyTemplateList(request *DescribeNotifyTemplateListRequest) (_result *DescribeNotifyTemplateListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeNotifyTemplateListResponse{}
	_body, _err := client.DescribeNotifyTemplateListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of a product API.
//
// Description:
//
// Before using this operation, make sure that you fully understand the billing method <props="china">and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas) of the response orchestration product (threat analysis and response log ingestion traffic).
//
// @param request - DescribeOpenApiInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeOpenApiInfoResponse
func (client *Client) DescribeOpenApiInfoWithOptions(request *DescribeOpenApiInfoRequest, runtime *dara.RuntimeOptions) (_result *DescribeOpenApiInfoResponse, _err error) {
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
		Action:      dara.String("DescribeOpenApiInfo"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeOpenApiInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a product API.
//
// Description:
//
// Before using this operation, make sure that you fully understand the billing method <props="china">and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas) of the response orchestration product (threat analysis and response log ingestion traffic).
//
// @param request - DescribeOpenApiInfoRequest
//
// @return DescribeOpenApiInfoResponse
func (client *Client) DescribeOpenApiInfo(request *DescribeOpenApiInfoRequest) (_result *DescribeOpenApiInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeOpenApiInfoResponse{}
	_body, _err := client.DescribeOpenApiInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the list of API operations for a product.
//
// Description:
//
// Before using this operation, make sure that you fully understand the billing method <props="china">and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas) of the response orchestration product (threat analysis and response log ingestion traffic).
//
// @param request - DescribeOpenApiListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeOpenApiListResponse
func (client *Client) DescribeOpenApiListWithOptions(request *DescribeOpenApiListRequest, runtime *dara.RuntimeOptions) (_result *DescribeOpenApiListResponse, _err error) {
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
		Action:      dara.String("DescribeOpenApiList"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeOpenApiListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the list of API operations for a product.
//
// Description:
//
// Before using this operation, make sure that you fully understand the billing method <props="china">and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas) of the response orchestration product (threat analysis and response log ingestion traffic).
//
// @param request - DescribeOpenApiListRequest
//
// @return DescribeOpenApiListResponse
func (client *Client) DescribeOpenApiList(request *DescribeOpenApiListRequest) (_result *DescribeOpenApiListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeOpenApiListResponse{}
	_body, _err := client.DescribeOpenApiListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the XML configuration information of a playbook.
//
// @param request - DescribePlaybookRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribePlaybookResponse
func (client *Client) DescribePlaybookWithOptions(request *DescribePlaybookRequest, runtime *dara.RuntimeOptions) (_result *DescribePlaybookResponse, _err error) {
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
		Action:      dara.String("DescribePlaybook"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribePlaybookResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the XML configuration information of a playbook.
//
// @param request - DescribePlaybookRequest
//
// @return DescribePlaybookResponse
func (client *Client) DescribePlaybook(request *DescribePlaybookRequest) (_result *DescribePlaybookResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribePlaybookResponse{}
	_body, _err := client.DescribePlaybookWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the configuration information of the input and output parameters for a playbook.
//
// @param request - DescribePlaybookInputOutputRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribePlaybookInputOutputResponse
func (client *Client) DescribePlaybookInputOutputWithOptions(request *DescribePlaybookInputOutputRequest, runtime *dara.RuntimeOptions) (_result *DescribePlaybookInputOutputResponse, _err error) {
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
		Action:      dara.String("DescribePlaybookInputOutput"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribePlaybookInputOutputResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the configuration information of the input and output parameters for a playbook.
//
// @param request - DescribePlaybookInputOutputRequest
//
// @return DescribePlaybookInputOutputResponse
func (client *Client) DescribePlaybookInputOutput(request *DescribePlaybookInputOutputRequest) (_result *DescribePlaybookInputOutputResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribePlaybookInputOutputResponse{}
	_body, _err := client.DescribePlaybookInputOutputWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries playbook metadata, including its name, description, number of runs, and failure rate.
//
// @param request - DescribePlaybookMetricsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribePlaybookMetricsResponse
func (client *Client) DescribePlaybookMetricsWithOptions(request *DescribePlaybookMetricsRequest, runtime *dara.RuntimeOptions) (_result *DescribePlaybookMetricsResponse, _err error) {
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
		Action:      dara.String("DescribePlaybookMetrics"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribePlaybookMetricsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries playbook metadata, including its name, description, number of runs, and failure rate.
//
// @param request - DescribePlaybookMetricsRequest
//
// @return DescribePlaybookMetricsResponse
func (client *Client) DescribePlaybookMetrics(request *DescribePlaybookMetricsRequest) (_result *DescribePlaybookMetricsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribePlaybookMetricsResponse{}
	_body, _err := client.DescribePlaybookMetricsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the historical output data of a component.
//
// @param request - DescribePlaybookNodesOutputRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribePlaybookNodesOutputResponse
func (client *Client) DescribePlaybookNodesOutputWithOptions(request *DescribePlaybookNodesOutputRequest, runtime *dara.RuntimeOptions) (_result *DescribePlaybookNodesOutputResponse, _err error) {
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
		Action:      dara.String("DescribePlaybookNodesOutput"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribePlaybookNodesOutputResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the historical output data of a component.
//
// @param request - DescribePlaybookNodesOutputRequest
//
// @return DescribePlaybookNodesOutputResponse
func (client *Client) DescribePlaybookNodesOutput(request *DescribePlaybookNodesOutputRequest) (_result *DescribePlaybookNodesOutputResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribePlaybookNodesOutputResponse{}
	_body, _err := client.DescribePlaybookNodesOutputWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves metrics for the response orchestration product, including the total number of playbooks and the number of enabled playbooks.
//
// @param request - DescribePlaybookNumberMetricsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribePlaybookNumberMetricsResponse
func (client *Client) DescribePlaybookNumberMetricsWithOptions(request *DescribePlaybookNumberMetricsRequest, runtime *dara.RuntimeOptions) (_result *DescribePlaybookNumberMetricsResponse, _err error) {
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
		Action:      dara.String("DescribePlaybookNumberMetrics"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribePlaybookNumberMetricsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves metrics for the response orchestration product, including the total number of playbooks and the number of enabled playbooks.
//
// @param request - DescribePlaybookNumberMetricsRequest
//
// @return DescribePlaybookNumberMetricsResponse
func (client *Client) DescribePlaybookNumberMetrics(request *DescribePlaybookNumberMetricsRequest) (_result *DescribePlaybookNumberMetricsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribePlaybookNumberMetricsResponse{}
	_body, _err := client.DescribePlaybookNumberMetricsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of published versions of a playbook.
//
// @param request - DescribePlaybookReleasesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribePlaybookReleasesResponse
func (client *Client) DescribePlaybookReleasesWithOptions(request *DescribePlaybookReleasesRequest, runtime *dara.RuntimeOptions) (_result *DescribePlaybookReleasesResponse, _err error) {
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
		Action:      dara.String("DescribePlaybookReleases"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribePlaybookReleasesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of published versions of a playbook.
//
// @param request - DescribePlaybookReleasesRequest
//
// @return DescribePlaybookReleasesResponse
func (client *Client) DescribePlaybookReleases(request *DescribePlaybookReleasesRequest) (_result *DescribePlaybookReleasesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribePlaybookReleasesResponse{}
	_body, _err := client.DescribePlaybookReleasesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of playbooks.
//
// Description:
//
// Before you call this operation, make sure that you fully understand the billing methods of the response orchestration feature (specifically, the log ingestion traffic of Cloud Threat Detection and Response (CTDR))<props="china"> and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas).
//
// @param request - DescribePlaybooksRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribePlaybooksResponse
func (client *Client) DescribePlaybooksWithOptions(request *DescribePlaybooksRequest, runtime *dara.RuntimeOptions) (_result *DescribePlaybooksResponse, _err error) {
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
		Action:      dara.String("DescribePlaybooks"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribePlaybooksResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of playbooks.
//
// Description:
//
// Before you call this operation, make sure that you fully understand the billing methods of the response orchestration feature (specifically, the log ingestion traffic of Cloud Threat Detection and Response (CTDR))<props="china"> and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas).
//
// @param request - DescribePlaybooksRequest
//
// @return DescribePlaybooksResponse
func (client *Client) DescribePlaybooks(request *DescribePlaybooksRequest) (_result *DescribePlaybooksResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribePlaybooksResponse{}
	_body, _err := client.DescribePlaybooksWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of an OpenAPI.
//
// @param request - DescribePopApiRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribePopApiResponse
func (client *Client) DescribePopApiWithOptions(request *DescribePopApiRequest, runtime *dara.RuntimeOptions) (_result *DescribePopApiResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApiName) {
		query["ApiName"] = request.ApiName
	}

	if !dara.IsNil(request.ApiVersion) {
		query["ApiVersion"] = request.ApiVersion
	}

	if !dara.IsNil(request.PopCode) {
		query["PopCode"] = request.PopCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribePopApi"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribePopApiResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of an OpenAPI.
//
// @param request - DescribePopApiRequest
//
// @return DescribePopApiResponse
func (client *Client) DescribePopApi(request *DescribePopApiRequest) (_result *DescribePopApiResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribePopApiResponse{}
	_body, _err := client.DescribePopApiWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves statistics information.
//
// Description:
//
// Before using this operation, make sure that you fully understand the billing method <props="china">and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas) of the response orchestration product (threat analysis and response log ingestion traffic).
//
// @param request - DescribeProcessStatisticsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeProcessStatisticsResponse
func (client *Client) DescribeProcessStatisticsWithOptions(request *DescribeProcessStatisticsRequest, runtime *dara.RuntimeOptions) (_result *DescribeProcessStatisticsResponse, _err error) {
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
		Action:      dara.String("DescribeProcessStatistics"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeProcessStatisticsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves statistics information.
//
// Description:
//
// Before using this operation, make sure that you fully understand the billing method <props="china">and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas) of the response orchestration product (threat analysis and response log ingestion traffic).
//
// @param request - DescribeProcessStatisticsRequest
//
// @return DescribeProcessStatisticsResponse
func (client *Client) DescribeProcessStatistics(request *DescribeProcessStatisticsRequest) (_result *DescribeProcessStatisticsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeProcessStatisticsResponse{}
	_body, _err := client.DescribeProcessStatisticsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the count of response tasks associated with an entity UUID.
//
// @param request - DescribeProcessTaskCountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeProcessTaskCountResponse
func (client *Client) DescribeProcessTaskCountWithOptions(request *DescribeProcessTaskCountRequest, runtime *dara.RuntimeOptions) (_result *DescribeProcessTaskCountResponse, _err error) {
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
		Action:      dara.String("DescribeProcessTaskCount"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeProcessTaskCountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the count of response tasks associated with an entity UUID.
//
// @param request - DescribeProcessTaskCountRequest
//
// @return DescribeProcessTaskCountResponse
func (client *Client) DescribeProcessTaskCount(request *DescribeProcessTaskCountRequest) (_result *DescribeProcessTaskCountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeProcessTaskCountResponse{}
	_body, _err := client.DescribeProcessTaskCountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of response tasks.
//
// Description:
//
// Queries the list of response tasks in Security Orchestration, Automation, and Response (SOAR). You can filter the results by entity, task status, response source, cloud service, and response scenario. The results are paginated.
//
// Before calling this operation, make sure that you fully understand the billing methods <props="china">and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas) of the SOAR feature (specifically, the log ingestion traffic of Cloud Threat Detection and Response).
//
// @param request - DescribeProcessTasksRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeProcessTasksResponse
func (client *Client) DescribeProcessTasksWithOptions(request *DescribeProcessTasksRequest, runtime *dara.RuntimeOptions) (_result *DescribeProcessTasksResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AlertId) {
		query["AlertId"] = request.AlertId
	}

	if !dara.IsNil(request.Direction) {
		query["Direction"] = request.Direction
	}

	if !dara.IsNil(request.EntityName) {
		query["EntityName"] = request.EntityName
	}

	if !dara.IsNil(request.EntityType) {
		query["EntityType"] = request.EntityType
	}

	if !dara.IsNil(request.EntityUuid) {
		query["EntityUuid"] = request.EntityUuid
	}

	if !dara.IsNil(request.EventUuid) {
		query["EventUuid"] = request.EventUuid
	}

	if !dara.IsNil(request.ExecuteUuid) {
		query["ExecuteUuid"] = request.ExecuteUuid
	}

	if !dara.IsNil(request.OrderField) {
		query["OrderField"] = request.OrderField
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ParamContent) {
		query["ParamContent"] = request.ParamContent
	}

	if !dara.IsNil(request.ProcessActionEnd) {
		query["ProcessActionEnd"] = request.ProcessActionEnd
	}

	if !dara.IsNil(request.ProcessActionStart) {
		query["ProcessActionStart"] = request.ProcessActionStart
	}

	if !dara.IsNil(request.ProcessRemoveEnd) {
		query["ProcessRemoveEnd"] = request.ProcessRemoveEnd
	}

	if !dara.IsNil(request.ProcessRemoveStart) {
		query["ProcessRemoveStart"] = request.ProcessRemoveStart
	}

	if !dara.IsNil(request.ProcessStrategyUuid) {
		query["ProcessStrategyUuid"] = request.ProcessStrategyUuid
	}

	if !dara.IsNil(request.ReqUuid) {
		query["ReqUuid"] = request.ReqUuid
	}

	if !dara.IsNil(request.ResponseRuleId) {
		query["ResponseRuleId"] = request.ResponseRuleId
	}

	if !dara.IsNil(request.SceneCode) {
		query["SceneCode"] = request.SceneCode
	}

	if !dara.IsNil(request.Scope) {
		query["Scope"] = request.Scope
	}

	if !dara.IsNil(request.Source) {
		query["Source"] = request.Source
	}

	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	if !dara.IsNil(request.TaskStatus) {
		query["TaskStatus"] = request.TaskStatus
	}

	if !dara.IsNil(request.TriggerSource) {
		query["TriggerSource"] = request.TriggerSource
	}

	if !dara.IsNil(request.YunCode) {
		query["YunCode"] = request.YunCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeProcessTasks"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeProcessTasksResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of response tasks.
//
// Description:
//
// Queries the list of response tasks in Security Orchestration, Automation, and Response (SOAR). You can filter the results by entity, task status, response source, cloud service, and response scenario. The results are paginated.
//
// Before calling this operation, make sure that you fully understand the billing methods <props="china">and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas) of the SOAR feature (specifically, the log ingestion traffic of Cloud Threat Detection and Response).
//
// @param request - DescribeProcessTasksRequest
//
// @return DescribeProcessTasksResponse
func (client *Client) DescribeProcessTasks(request *DescribeProcessTasksRequest) (_result *DescribeProcessTasksResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeProcessTasksResponse{}
	_body, _err := client.DescribeProcessTasksWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the output data generated by a component for an action in a playbook task.
//
// @param request - DescribeSoarRecordActionOutputListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSoarRecordActionOutputListResponse
func (client *Client) DescribeSoarRecordActionOutputListWithOptions(request *DescribeSoarRecordActionOutputListRequest, runtime *dara.RuntimeOptions) (_result *DescribeSoarRecordActionOutputListResponse, _err error) {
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
		Action:      dara.String("DescribeSoarRecordActionOutputList"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSoarRecordActionOutputListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the output data generated by a component for an action in a playbook task.
//
// @param request - DescribeSoarRecordActionOutputListRequest
//
// @return DescribeSoarRecordActionOutputListResponse
func (client *Client) DescribeSoarRecordActionOutputList(request *DescribeSoarRecordActionOutputListRequest) (_result *DescribeSoarRecordActionOutputListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSoarRecordActionOutputListResponse{}
	_body, _err := client.DescribeSoarRecordActionOutputListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the input and output data of a component action after a playbook task is executed.
//
// @param request - DescribeSoarRecordInOutputRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSoarRecordInOutputResponse
func (client *Client) DescribeSoarRecordInOutputWithOptions(request *DescribeSoarRecordInOutputRequest, runtime *dara.RuntimeOptions) (_result *DescribeSoarRecordInOutputResponse, _err error) {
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
		Action:      dara.String("DescribeSoarRecordInOutput"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSoarRecordInOutputResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the input and output data of a component action after a playbook task is executed.
//
// @param request - DescribeSoarRecordInOutputRequest
//
// @return DescribeSoarRecordInOutputResponse
func (client *Client) DescribeSoarRecordInOutput(request *DescribeSoarRecordInOutputRequest) (_result *DescribeSoarRecordInOutputResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSoarRecordInOutputResponse{}
	_body, _err := client.DescribeSoarRecordInOutputWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the execution records for a playbook.
//
// @param request - DescribeSoarRecordsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSoarRecordsResponse
func (client *Client) DescribeSoarRecordsWithOptions(request *DescribeSoarRecordsRequest, runtime *dara.RuntimeOptions) (_result *DescribeSoarRecordsResponse, _err error) {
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
		Action:      dara.String("DescribeSoarRecords"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSoarRecordsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the execution records for a playbook.
//
// @param request - DescribeSoarRecordsRequest
//
// @return DescribeSoarRecordsResponse
func (client *Client) DescribeSoarRecords(request *DescribeSoarRecordsRequest) (_result *DescribeSoarRecordsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSoarRecordsResponse{}
	_body, _err := client.DescribeSoarRecordsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the component execution records for a single playbook run.
//
// @param request - DescribeSoarTaskAndActionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSoarTaskAndActionsResponse
func (client *Client) DescribeSoarTaskAndActionsWithOptions(request *DescribeSoarTaskAndActionsRequest, runtime *dara.RuntimeOptions) (_result *DescribeSoarTaskAndActionsResponse, _err error) {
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
		Action:      dara.String("DescribeSoarTaskAndActions"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSoarTaskAndActionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the component execution records for a single playbook run.
//
// @param request - DescribeSoarTaskAndActionsRequest
//
// @return DescribeSoarTaskAndActionsResponse
func (client *Client) DescribeSoarTaskAndActions(request *DescribeSoarTaskAndActionsRequest) (_result *DescribeSoarTaskAndActionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSoarTaskAndActionsResponse{}
	_body, _err := client.DescribeSoarTaskAndActionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the commands that are used to manage entities.
//
// @param request - DescribeSophonCommandsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSophonCommandsResponse
func (client *Client) DescribeSophonCommandsWithOptions(request *DescribeSophonCommandsRequest, runtime *dara.RuntimeOptions) (_result *DescribeSophonCommandsResponse, _err error) {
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

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSophonCommands"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSophonCommandsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the commands that are used to manage entities.
//
// @param request - DescribeSophonCommandsRequest
//
// @return DescribeSophonCommandsResponse
func (client *Client) DescribeSophonCommands(request *DescribeSophonCommandsRequest) (_result *DescribeSophonCommandsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSophonCommandsResponse{}
	_body, _err := client.DescribeSophonCommandsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of OpenAPIs from cloud vendors.
//
// Description:
//
// Before using this operation, make sure that you fully understand the billing method <props="china">and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas) of the response orchestration product (threat analysis and response log ingestion traffic).
//
// @param request - DescribeVendorApiListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeVendorApiListResponse
func (client *Client) DescribeVendorApiListWithOptions(request *DescribeVendorApiListRequest, runtime *dara.RuntimeOptions) (_result *DescribeVendorApiListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ApiName) {
		query["ApiName"] = request.ApiName
	}

	if !dara.IsNil(request.KeyWord) {
		query["KeyWord"] = request.KeyWord
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.VendorCode) {
		query["VendorCode"] = request.VendorCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeVendorApiList"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeVendorApiListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of OpenAPIs from cloud vendors.
//
// Description:
//
// Before using this operation, make sure that you fully understand the billing method <props="china">and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas) of the response orchestration product (threat analysis and response log ingestion traffic).
//
// @param request - DescribeVendorApiListRequest
//
// @return DescribeVendorApiListResponse
func (client *Client) DescribeVendorApiList(request *DescribeVendorApiListRequest) (_result *DescribeVendorApiListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeVendorApiListResponse{}
	_body, _err := client.DescribeVendorApiListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// After you submit a task for a Python 3 script, use the returned requestUuid to retrieve the operational logs.
//
// @param request - DescriberPython3ScriptLogsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescriberPython3ScriptLogsResponse
func (client *Client) DescriberPython3ScriptLogsWithOptions(request *DescriberPython3ScriptLogsRequest, runtime *dara.RuntimeOptions) (_result *DescriberPython3ScriptLogsResponse, _err error) {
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
		Action:      dara.String("DescriberPython3ScriptLogs"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescriberPython3ScriptLogsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// After you submit a task for a Python 3 script, use the returned requestUuid to retrieve the operational logs.
//
// @param request - DescriberPython3ScriptLogsRequest
//
// @return DescriberPython3ScriptLogsResponse
func (client *Client) DescriberPython3ScriptLogs(request *DescriberPython3ScriptLogsRequest) (_result *DescriberPython3ScriptLogsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescriberPython3ScriptLogsResponse{}
	_body, _err := client.DescriberPython3ScriptLogsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// You can call this operation to modify the asset information for a component.
//
// @param request - ModifyComponentAssetRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyComponentAssetResponse
func (client *Client) ModifyComponentAssetWithOptions(request *ModifyComponentAssetRequest, runtime *dara.RuntimeOptions) (_result *ModifyComponentAssetResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AssetConfig) {
		query["AssetConfig"] = request.AssetConfig
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyComponentAsset"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyComponentAssetResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// You can call this operation to modify the asset information for a component.
//
// @param request - ModifyComponentAssetRequest
//
// @return ModifyComponentAssetResponse
func (client *Client) ModifyComponentAsset(request *ModifyComponentAssetRequest) (_result *ModifyComponentAssetResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyComponentAssetResponse{}
	_body, _err := client.ModifyComponentAssetWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the configuration of a playbook.
//
// @param request - ModifyPlaybookRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyPlaybookResponse
func (client *Client) ModifyPlaybookWithOptions(request *ModifyPlaybookRequest, runtime *dara.RuntimeOptions) (_result *ModifyPlaybookResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["Description"] = request.Description
	}

	if !dara.IsNil(request.DisplayName) {
		body["DisplayName"] = request.DisplayName
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.PlaybookUuid) {
		body["PlaybookUuid"] = request.PlaybookUuid
	}

	if !dara.IsNil(request.Taskflow) {
		body["Taskflow"] = request.Taskflow
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyPlaybook"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyPlaybookResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the configuration of a playbook.
//
// @param request - ModifyPlaybookRequest
//
// @return ModifyPlaybookResponse
func (client *Client) ModifyPlaybook(request *ModifyPlaybookRequest) (_result *ModifyPlaybookResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyPlaybookResponse{}
	_body, _err := client.ModifyPlaybookWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the input and output parameters of a playbook.
//
// @param request - ModifyPlaybookInputOutputRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyPlaybookInputOutputResponse
func (client *Client) ModifyPlaybookInputOutputWithOptions(request *ModifyPlaybookInputOutputRequest, runtime *dara.RuntimeOptions) (_result *ModifyPlaybookInputOutputResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ExeConfig) {
		body["ExeConfig"] = request.ExeConfig
	}

	if !dara.IsNil(request.InputParams) {
		body["InputParams"] = request.InputParams
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.OutputParams) {
		body["OutputParams"] = request.OutputParams
	}

	if !dara.IsNil(request.ParamType) {
		body["ParamType"] = request.ParamType
	}

	if !dara.IsNil(request.PlaybookUuid) {
		body["PlaybookUuid"] = request.PlaybookUuid
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyPlaybookInputOutput"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyPlaybookInputOutputResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the input and output parameters of a playbook.
//
// @param request - ModifyPlaybookInputOutputRequest
//
// @return ModifyPlaybookInputOutputResponse
func (client *Client) ModifyPlaybookInputOutput(request *ModifyPlaybookInputOutputRequest) (_result *ModifyPlaybookInputOutputResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyPlaybookInputOutputResponse{}
	_body, _err := client.ModifyPlaybookInputOutputWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Publishes a playbook. Once published, the playbook runs with the new logic.
//
// @param request - PublishPlaybookRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return PublishPlaybookResponse
func (client *Client) PublishPlaybookWithOptions(request *PublishPlaybookRequest, runtime *dara.RuntimeOptions) (_result *PublishPlaybookResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["Description"] = request.Description
	}

	if !dara.IsNil(request.PlaybookUuid) {
		body["PlaybookUuid"] = request.PlaybookUuid
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("PublishPlaybook"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &PublishPlaybookResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Publishes a playbook. Once published, the playbook runs with the new logic.
//
// @param request - PublishPlaybookRequest
//
// @return PublishPlaybookResponse
func (client *Client) PublishPlaybook(request *PublishPlaybookRequest) (_result *PublishPlaybookResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &PublishPlaybookResponse{}
	_body, _err := client.PublishPlaybookWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of all playbooks.
//
// Description:
//
// When you call this operation, the request must include the RoleType parameter to specify the account scope of the query. A value of **0*	- specifies the current Alibaba Cloud account view, and **1*	- specifies the view of all accounts in the enterprise. This parameter is not listed in the request parameters. Explicitly pass this parameter with the specified values.
//
// @param request - QueryTreeDataRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryTreeDataResponse
func (client *Client) QueryTreeDataWithOptions(request *QueryTreeDataRequest, runtime *dara.RuntimeOptions) (_result *QueryTreeDataResponse, _err error) {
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
		Action:      dara.String("QueryTreeData"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryTreeDataResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of all playbooks.
//
// Description:
//
// When you call this operation, the request must include the RoleType parameter to specify the account scope of the query. A value of **0*	- specifies the current Alibaba Cloud account view, and **1*	- specifies the view of all accounts in the enterprise. This parameter is not listed in the request parameters. Explicitly pass this parameter with the specified values.
//
// @param request - QueryTreeDataRequest
//
// @return QueryTreeDataResponse
func (client *Client) QueryTreeData(request *QueryTreeDataRequest) (_result *QueryTreeDataResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &QueryTreeDataResponse{}
	_body, _err := client.QueryTreeDataWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Rolls back a playbook to a specified version. You can also specify whether to publish the version during the rollback.
//
// Description:
//
// This operation is valid only for user-defined (user) playbooks. System preset (preset) playbooks do not support rollback operations.
//
// @param request - RevertPlaybookReleaseRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RevertPlaybookReleaseResponse
func (client *Client) RevertPlaybookReleaseWithOptions(request *RevertPlaybookReleaseRequest, runtime *dara.RuntimeOptions) (_result *RevertPlaybookReleaseResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.IsPublish) {
		body["IsPublish"] = request.IsPublish
	}

	if !dara.IsNil(request.PlayReleaseId) {
		body["PlayReleaseId"] = request.PlayReleaseId
	}

	if !dara.IsNil(request.PlaybookUuid) {
		body["PlaybookUuid"] = request.PlaybookUuid
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RevertPlaybookRelease"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RevertPlaybookReleaseResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Rolls back a playbook to a specified version. You can also specify whether to publish the version during the rollback.
//
// Description:
//
// This operation is valid only for user-defined (user) playbooks. System preset (preset) playbooks do not support rollback operations.
//
// @param request - RevertPlaybookReleaseRequest
//
// @return RevertPlaybookReleaseResponse
func (client *Client) RevertPlaybookRelease(request *RevertPlaybookReleaseRequest) (_result *RevertPlaybookReleaseResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RevertPlaybookReleaseResponse{}
	_body, _err := client.RevertPlaybookReleaseWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sends a message by using the email notification component.
//
// Description:
//
// Before using this operation, make sure that you fully understand the billing method <props="china">and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas) of the response orchestration product (threat analysis and response log ingestion traffic).
//
// @param request - RunNotifyComponentWithEmailRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RunNotifyComponentWithEmailResponse
func (client *Client) RunNotifyComponentWithEmailWithOptions(request *RunNotifyComponentWithEmailRequest, runtime *dara.RuntimeOptions) (_result *RunNotifyComponentWithEmailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ActionName) {
		query["ActionName"] = request.ActionName
	}

	if !dara.IsNil(request.AssetId) {
		query["AssetId"] = request.AssetId
	}

	if !dara.IsNil(request.ComponentName) {
		query["ComponentName"] = request.ComponentName
	}

	if !dara.IsNil(request.Content) {
		query["Content"] = request.Content
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.NodeName) {
		query["NodeName"] = request.NodeName
	}

	if !dara.IsNil(request.PlaybookUuid) {
		query["PlaybookUuid"] = request.PlaybookUuid
	}

	if !dara.IsNil(request.Receivers) {
		query["Receivers"] = request.Receivers
	}

	if !dara.IsNil(request.RoleFor) {
		query["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.RoleType) {
		query["RoleType"] = request.RoleType
	}

	if !dara.IsNil(request.Subject) {
		query["Subject"] = request.Subject
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RunNotifyComponentWithEmail"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RunNotifyComponentWithEmailResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sends a message by using the email notification component.
//
// Description:
//
// Before using this operation, make sure that you fully understand the billing method <props="china">and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas) of the response orchestration product (threat analysis and response log ingestion traffic).
//
// @param request - RunNotifyComponentWithEmailRequest
//
// @return RunNotifyComponentWithEmailResponse
func (client *Client) RunNotifyComponentWithEmail(request *RunNotifyComponentWithEmailRequest) (_result *RunNotifyComponentWithEmailResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RunNotifyComponentWithEmailResponse{}
	_body, _err := client.RunNotifyComponentWithEmailWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Executes the notification component to send a message through Message Center.
//
// Description:
//
// Before using this operation, make sure that you fully understand the billing method <props="china">and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas) of the response orchestration product (Threat Analysis and Response log ingestion traffic).
//
// @param request - RunNotifyComponentWithMessageCenterRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RunNotifyComponentWithMessageCenterResponse
func (client *Client) RunNotifyComponentWithMessageCenterWithOptions(request *RunNotifyComponentWithMessageCenterRequest, runtime *dara.RuntimeOptions) (_result *RunNotifyComponentWithMessageCenterResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ActionName) {
		query["ActionName"] = request.ActionName
	}

	if !dara.IsNil(request.Aliuid) {
		query["Aliuid"] = request.Aliuid
	}

	if !dara.IsNil(request.AssetId) {
		query["AssetId"] = request.AssetId
	}

	if !dara.IsNil(request.ChannelTypeList) {
		query["ChannelTypeList"] = request.ChannelTypeList
	}

	if !dara.IsNil(request.ComponentName) {
		query["ComponentName"] = request.ComponentName
	}

	if !dara.IsNil(request.EventId) {
		query["EventId"] = request.EventId
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.NodeName) {
		query["NodeName"] = request.NodeName
	}

	if !dara.IsNil(request.Params) {
		query["Params"] = request.Params
	}

	if !dara.IsNil(request.PlaybookUuid) {
		query["PlaybookUuid"] = request.PlaybookUuid
	}

	if !dara.IsNil(request.RoleFor) {
		query["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.RoleType) {
		query["RoleType"] = request.RoleType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RunNotifyComponentWithMessageCenter"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RunNotifyComponentWithMessageCenterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Executes the notification component to send a message through Message Center.
//
// Description:
//
// Before using this operation, make sure that you fully understand the billing method <props="china">and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas) of the response orchestration product (Threat Analysis and Response log ingestion traffic).
//
// @param request - RunNotifyComponentWithMessageCenterRequest
//
// @return RunNotifyComponentWithMessageCenterResponse
func (client *Client) RunNotifyComponentWithMessageCenter(request *RunNotifyComponentWithMessageCenterRequest) (_result *RunNotifyComponentWithMessageCenterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RunNotifyComponentWithMessageCenterResponse{}
	_body, _err := client.RunNotifyComponentWithMessageCenterWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sends a message by using the notification component webhook.
//
// Description:
//
// Before using this operation, make sure that you fully understand the billing method <props="china">and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas) of the response orchestration product (threat analysis and response log ingestion traffic).
//
// @param request - RunNotifyComponentWithWebhookRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RunNotifyComponentWithWebhookResponse
func (client *Client) RunNotifyComponentWithWebhookWithOptions(request *RunNotifyComponentWithWebhookRequest, runtime *dara.RuntimeOptions) (_result *RunNotifyComponentWithWebhookResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ActionName) {
		query["ActionName"] = request.ActionName
	}

	if !dara.IsNil(request.AssetId) {
		query["AssetId"] = request.AssetId
	}

	if !dara.IsNil(request.ComponentName) {
		query["ComponentName"] = request.ComponentName
	}

	if !dara.IsNil(request.Content) {
		query["Content"] = request.Content
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.MsgType) {
		query["MsgType"] = request.MsgType
	}

	if !dara.IsNil(request.NodeName) {
		query["NodeName"] = request.NodeName
	}

	if !dara.IsNil(request.PlaybookUuid) {
		query["PlaybookUuid"] = request.PlaybookUuid
	}

	if !dara.IsNil(request.RoleFor) {
		query["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.RoleType) {
		query["RoleType"] = request.RoleType
	}

	if !dara.IsNil(request.Secret) {
		query["Secret"] = request.Secret
	}

	if !dara.IsNil(request.Webhook) {
		query["Webhook"] = request.Webhook
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RunNotifyComponentWithWebhook"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RunNotifyComponentWithWebhookResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sends a message by using the notification component webhook.
//
// Description:
//
// Before using this operation, make sure that you fully understand the billing method <props="china">and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas) of the response orchestration product (threat analysis and response log ingestion traffic).
//
// @param request - RunNotifyComponentWithWebhookRequest
//
// @return RunNotifyComponentWithWebhookResponse
func (client *Client) RunNotifyComponentWithWebhook(request *RunNotifyComponentWithWebhookRequest) (_result *RunNotifyComponentWithWebhookResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RunNotifyComponentWithWebhookResponse{}
	_body, _err := client.RunNotifyComponentWithWebhookWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits and executes a Python 3 code snippet for data processing only.
//
// Description:
//
// Before you call this operation, make sure that you fully understand the billing methods of the response orchestration feature (that is, the log ingestion traffic of Cloud Threat Detection and Response)<props="china"> and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas).
//
// @param request - RunPython3ScriptRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RunPython3ScriptResponse
func (client *Client) RunPython3ScriptWithOptions(request *RunPython3ScriptRequest, runtime *dara.RuntimeOptions) (_result *RunPython3ScriptResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PythonVersion) {
		query["PythonVersion"] = request.PythonVersion
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.NodeName) {
		body["NodeName"] = request.NodeName
	}

	if !dara.IsNil(request.Params) {
		body["Params"] = request.Params
	}

	if !dara.IsNil(request.PlaybookUuid) {
		body["PlaybookUuid"] = request.PlaybookUuid
	}

	if !dara.IsNil(request.PythonScript) {
		body["PythonScript"] = request.PythonScript
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RunPython3Script"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RunPython3ScriptResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits and executes a Python 3 code snippet for data processing only.
//
// Description:
//
// Before you call this operation, make sure that you fully understand the billing methods of the response orchestration feature (that is, the log ingestion traffic of Cloud Threat Detection and Response)<props="china"> and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas).
//
// @param request - RunPython3ScriptRequest
//
// @return RunPython3ScriptResponse
func (client *Client) RunPython3Script(request *RunPython3ScriptRequest) (_result *RunPython3ScriptResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RunPython3ScriptResponse{}
	_body, _err := client.RunPython3ScriptWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Triggers an enabled custom or predefined playbook.
//
// Description:
//
// Make sure that you fully understand the billing methods of the response orchestration feature (the traffic for log ingestion in Cloud Threat Detection and Response) <props="china">and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas) before you call this operation.
//
// @param request - TriggerPlaybookRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return TriggerPlaybookResponse
func (client *Client) TriggerPlaybookWithOptions(request *TriggerPlaybookRequest, runtime *dara.RuntimeOptions) (_result *TriggerPlaybookResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.InputParam) {
		body["InputParam"] = request.InputParam
	}

	if !dara.IsNil(request.PlaybookUuid) {
		body["PlaybookUuid"] = request.PlaybookUuid
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("TriggerPlaybook"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &TriggerPlaybookResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Triggers an enabled custom or predefined playbook.
//
// Description:
//
// Make sure that you fully understand the billing methods of the response orchestration feature (the traffic for log ingestion in Cloud Threat Detection and Response) <props="china">and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas) before you call this operation.
//
// @param request - TriggerPlaybookRequest
//
// @return TriggerPlaybookResponse
func (client *Client) TriggerPlaybook(request *TriggerPlaybookRequest) (_result *TriggerPlaybookResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &TriggerPlaybookResponse{}
	_body, _err := client.TriggerPlaybookWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// When an event is handled using response orchestration, the response center creates a task. Perform follow-up actions on the task, such as unblocking, retrying a block, and removing from isolation.
//
// @param request - TriggerProcessTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return TriggerProcessTaskResponse
func (client *Client) TriggerProcessTaskWithOptions(request *TriggerProcessTaskRequest, runtime *dara.RuntimeOptions) (_result *TriggerProcessTaskResponse, _err error) {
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

	body := map[string]interface{}{}
	if !dara.IsNil(request.TaskId) {
		body["TaskId"] = request.TaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("TriggerProcessTask"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &TriggerProcessTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// When an event is handled using response orchestration, the response center creates a task. Perform follow-up actions on the task, such as unblocking, retrying a block, and removing from isolation.
//
// @param request - TriggerProcessTaskRequest
//
// @return TriggerProcessTaskResponse
func (client *Client) TriggerProcessTask(request *TriggerProcessTaskRequest) (_result *TriggerProcessTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &TriggerProcessTaskResponse{}
	_body, _err := client.TriggerProcessTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Triggers the execution of a playbook or a response command.
//
// Description:
//
// Before calling this operation, make sure that you fully understand the billing methods of the response orchestration feature (log ingestion traffic for Cloud Threat Detection and Response)<props="china"> and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas).
//
// @param request - TriggerSophonPlaybookRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return TriggerSophonPlaybookResponse
func (client *Client) TriggerSophonPlaybookWithOptions(request *TriggerSophonPlaybookRequest, runtime *dara.RuntimeOptions) (_result *TriggerSophonPlaybookResponse, _err error) {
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

	if !dara.IsNil(request.CommandName) {
		query["CommandName"] = request.CommandName
	}

	if !dara.IsNil(request.InputParams) {
		query["InputParams"] = request.InputParams
	}

	if !dara.IsNil(request.SophonTaskId) {
		query["SophonTaskId"] = request.SophonTaskId
	}

	if !dara.IsNil(request.TriggerType) {
		query["TriggerType"] = request.TriggerType
	}

	if !dara.IsNil(request.Uuid) {
		query["Uuid"] = request.Uuid
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("TriggerSophonPlaybook"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &TriggerSophonPlaybookResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Triggers the execution of a playbook or a response command.
//
// Description:
//
// Before calling this operation, make sure that you fully understand the billing methods of the response orchestration feature (log ingestion traffic for Cloud Threat Detection and Response)<props="china"> and [pricing](https://www.aliyun.com/price/product#/sas/detail/sas).
//
// @param request - TriggerSophonPlaybookRequest
//
// @return TriggerSophonPlaybookResponse
func (client *Client) TriggerSophonPlaybook(request *TriggerSophonPlaybookRequest) (_result *TriggerSophonPlaybookResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &TriggerSophonPlaybookResponse{}
	_body, _err := client.TriggerSophonPlaybookWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Validates whether the playbook configuration is correct and whether the orchestration logic is reasonable.
//
// @param request - VerifyPlaybookRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return VerifyPlaybookResponse
func (client *Client) VerifyPlaybookWithOptions(request *VerifyPlaybookRequest, runtime *dara.RuntimeOptions) (_result *VerifyPlaybookResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.PlaybookUuid) {
		body["PlaybookUuid"] = request.PlaybookUuid
	}

	if !dara.IsNil(request.TaskFlow) {
		body["TaskFlow"] = request.TaskFlow
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("VerifyPlaybook"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &VerifyPlaybookResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Validates whether the playbook configuration is correct and whether the orchestration logic is reasonable.
//
// @param request - VerifyPlaybookRequest
//
// @return VerifyPlaybookResponse
func (client *Client) VerifyPlaybook(request *VerifyPlaybookRequest) (_result *VerifyPlaybookResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &VerifyPlaybookResponse{}
	_body, _err := client.VerifyPlaybookWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Verifies the syntax of a Python code snippet.
//
// @param request - VerifyPythonFileRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return VerifyPythonFileResponse
func (client *Client) VerifyPythonFileWithOptions(request *VerifyPythonFileRequest, runtime *dara.RuntimeOptions) (_result *VerifyPythonFileResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Content) {
		body["Content"] = request.Content
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("VerifyPythonFile"),
		Version:     dara.String("2022-07-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &VerifyPythonFileResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Verifies the syntax of a Python code snippet.
//
// @param request - VerifyPythonFileRequest
//
// @return VerifyPythonFileResponse
func (client *Client) VerifyPythonFile(request *VerifyPythonFileRequest) (_result *VerifyPythonFileResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &VerifyPythonFileResponse{}
	_body, _err := client.VerifyPythonFileWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}
