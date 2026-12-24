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
	client.ProductId = dara.String("dms-dg")
	gatewayClient, _err := gatewayclient.NewClient()
	if _err != nil {
		return _err
	}

	client.Spi = gatewayClient
	client.EndpointRule = dara.String("regional")
	_err = client.CheckConfig(config)
	if _err != nil {
		return _err
	}
	client.Endpoint, _err = client.GetEndpoint(dara.String("dms-dg"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// Connects databases from other cloud providers or on-premises environments to Alibaba Cloud.
//
// @param request - AddDatabaseRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddDatabaseResponse
func (client *Client) AddDatabaseWithOptions(request *AddDatabaseRequest, runtime *dara.RuntimeOptions) (_result *AddDatabaseResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DbDescription) {
		body["DbDescription"] = request.DbDescription
	}

	if !dara.IsNil(request.DbName) {
		body["DbName"] = request.DbName
	}

	if !dara.IsNil(request.DbPassword) {
		body["DbPassword"] = request.DbPassword
	}

	if !dara.IsNil(request.DbType) {
		body["DbType"] = request.DbType
	}

	if !dara.IsNil(request.DbUserName) {
		body["DbUserName"] = request.DbUserName
	}

	if !dara.IsNil(request.GatewayId) {
		body["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.Host) {
		body["Host"] = request.Host
	}

	if !dara.IsNil(request.Port) {
		body["Port"] = request.Port
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddDatabase"),
		Version:     dara.String("2023-09-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddDatabaseResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Connects databases from other cloud providers or on-premises environments to Alibaba Cloud.
//
// @param request - AddDatabaseRequest
//
// @return AddDatabaseResponse
func (client *Client) AddDatabase(request *AddDatabaseRequest) (_result *AddDatabaseResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddDatabaseResponse{}
	_body, _err := client.AddDatabaseWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds multiple databases to a database gateway.
//
// @param request - AddDatabaseListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddDatabaseListResponse
func (client *Client) AddDatabaseListWithOptions(request *AddDatabaseListRequest, runtime *dara.RuntimeOptions) (_result *AddDatabaseListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DatabaseString) {
		body["DatabaseString"] = request.DatabaseString
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddDatabaseList"),
		Version:     dara.String("2023-09-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddDatabaseListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds multiple databases to a database gateway.
//
// @param request - AddDatabaseListRequest
//
// @return AddDatabaseListResponse
func (client *Client) AddDatabaseList(request *AddDatabaseListRequest) (_result *AddDatabaseListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddDatabaseListResponse{}
	_body, _err := client.AddDatabaseListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Checks whether the current user has activated Database Gateway.
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckDGEnabledResponse
func (client *Client) CheckDGEnabledWithOptions(runtime *dara.RuntimeOptions) (_result *CheckDGEnabledResponse, _err error) {
	req := &openapiutil.OpenApiRequest{}
	params := &openapiutil.Params{
		Action:      dara.String("CheckDGEnabled"),
		Version:     dara.String("2023-09-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckDGEnabledResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Checks whether the current user has activated Database Gateway.
//
// @return CheckDGEnabledResponse
func (client *Client) CheckDGEnabled() (_result *CheckDGEnabledResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CheckDGEnabledResponse{}
	_body, _err := client.CheckDGEnabledWithOptions(runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Tests database connectivity.
//
// @param request - ConnectDatabaseRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ConnectDatabaseResponse
func (client *Client) ConnectDatabaseWithOptions(request *ConnectDatabaseRequest, runtime *dara.RuntimeOptions) (_result *ConnectDatabaseResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DbName) {
		body["DbName"] = request.DbName
	}

	if !dara.IsNil(request.DbPassword) {
		body["DbPassword"] = request.DbPassword
	}

	if !dara.IsNil(request.DbType) {
		body["DbType"] = request.DbType
	}

	if !dara.IsNil(request.DbUserName) {
		body["DbUserName"] = request.DbUserName
	}

	if !dara.IsNil(request.GatewayId) {
		body["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.Host) {
		body["Host"] = request.Host
	}

	if !dara.IsNil(request.Port) {
		body["Port"] = request.Port
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ConnectDatabase"),
		Version:     dara.String("2023-09-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ConnectDatabaseResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Tests database connectivity.
//
// @param request - ConnectDatabaseRequest
//
// @return ConnectDatabaseResponse
func (client *Client) ConnectDatabase(request *ConnectDatabaseRequest) (_result *ConnectDatabaseResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ConnectDatabaseResponse{}
	_body, _err := client.ConnectDatabaseWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a database gateway.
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
	body := map[string]interface{}{}
	if !dara.IsNil(request.GatewayDesc) {
		body["GatewayDesc"] = request.GatewayDesc
	}

	if !dara.IsNil(request.GatewayName) {
		body["GatewayName"] = request.GatewayName
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateGateway"),
		Version:     dara.String("2023-09-14"),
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
// Creates a database gateway.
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
// Generates the verification code required for on-premises gateway installation. This verification code corresponds to the gateway created in the cloud.
//
// @param request - CreateGatewayVerifyCodeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateGatewayVerifyCodeResponse
func (client *Client) CreateGatewayVerifyCodeWithOptions(request *CreateGatewayVerifyCodeRequest, runtime *dara.RuntimeOptions) (_result *CreateGatewayVerifyCodeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		body["GatewayId"] = request.GatewayId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateGatewayVerifyCode"),
		Version:     dara.String("2023-09-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateGatewayVerifyCodeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Generates the verification code required for on-premises gateway installation. This verification code corresponds to the gateway created in the cloud.
//
// @param request - CreateGatewayVerifyCodeRequest
//
// @return CreateGatewayVerifyCodeResponse
func (client *Client) CreateGatewayVerifyCode(request *CreateGatewayVerifyCodeRequest) (_result *CreateGatewayVerifyCodeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateGatewayVerifyCodeResponse{}
	_body, _err := client.CreateGatewayVerifyCodeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a database added to a Database Gateway.
//
// @param request - DeleteDatabaseRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDatabaseResponse
func (client *Client) DeleteDatabaseWithOptions(request *DeleteDatabaseRequest, runtime *dara.RuntimeOptions) (_result *DeleteDatabaseResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		body["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDatabase"),
		Version:     dara.String("2023-09-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDatabaseResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a database added to a Database Gateway.
//
// @param request - DeleteDatabaseRequest
//
// @return DeleteDatabaseResponse
func (client *Client) DeleteDatabase(request *DeleteDatabaseRequest) (_result *DeleteDatabaseResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteDatabaseResponse{}
	_body, _err := client.DeleteDatabaseWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a specified gateway.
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
	body := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		body["GatewayId"] = request.GatewayId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteGateway"),
		Version:     dara.String("2023-09-14"),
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
// Deletes a specified gateway.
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
// Deletes a specified database gateway node.
//
// @param request - DeleteGatewayInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteGatewayInstanceResponse
func (client *Client) DeleteGatewayInstanceWithOptions(request *DeleteGatewayInstanceRequest, runtime *dara.RuntimeOptions) (_result *DeleteGatewayInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		body["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.GatewayInstanceId) {
		body["GatewayInstanceId"] = request.GatewayInstanceId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteGatewayInstance"),
		Version:     dara.String("2023-09-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteGatewayInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a specified database gateway node.
//
// @param request - DeleteGatewayInstanceRequest
//
// @return DeleteGatewayInstanceResponse
func (client *Client) DeleteGatewayInstance(request *DeleteGatewayInstanceRequest) (_result *DeleteGatewayInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteGatewayInstanceResponse{}
	_body, _err := client.DeleteGatewayInstanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the regions where Database Gateway can be created.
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
	body := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeRegions"),
		Version:     dara.String("2023-09-14"),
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
// Retrieves the regions where Database Gateway can be created.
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
// Retrieves the download URL of the gateway program. Any Alibaba Cloud user can download the program without authentication.
//
// @param request - DownloadGatewayProgramRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DownloadGatewayProgramResponse
func (client *Client) DownloadGatewayProgramWithOptions(request *DownloadGatewayProgramRequest, runtime *dara.RuntimeOptions) (_result *DownloadGatewayProgramResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DgVersion) {
		body["DgVersion"] = request.DgVersion
	}

	if !dara.IsNil(request.UserOS) {
		body["UserOS"] = request.UserOS
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DownloadGatewayProgram"),
		Version:     dara.String("2023-09-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DownloadGatewayProgramResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the download URL of the gateway program. Any Alibaba Cloud user can download the program without authentication.
//
// @param request - DownloadGatewayProgramRequest
//
// @return DownloadGatewayProgramResponse
func (client *Client) DownloadGatewayProgram(request *DownloadGatewayProgramRequest) (_result *DownloadGatewayProgramResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DownloadGatewayProgramResponse{}
	_body, _err := client.DownloadGatewayProgramWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of a gateway, including the creator of the gateway and the number of running gateway nodes.
//
// @param request - FindUserGatewayByIdRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FindUserGatewayByIdResponse
func (client *Client) FindUserGatewayByIdWithOptions(request *FindUserGatewayByIdRequest, runtime *dara.RuntimeOptions) (_result *FindUserGatewayByIdResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		body["GatewayId"] = request.GatewayId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FindUserGatewayById"),
		Version:     dara.String("2023-09-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &FindUserGatewayByIdResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a gateway, including the creator of the gateway and the number of running gateway nodes.
//
// @param request - FindUserGatewayByIdRequest
//
// @return FindUserGatewayByIdResponse
func (client *Client) FindUserGatewayById(request *FindUserGatewayByIdRequest) (_result *FindUserGatewayByIdResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &FindUserGatewayByIdResponse{}
	_body, _err := client.FindUserGatewayByIdWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of databases added to a specified gateway.
//
// @param request - GetUserDatabasesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetUserDatabasesResponse
func (client *Client) GetUserDatabasesWithOptions(request *GetUserDatabasesRequest, runtime *dara.RuntimeOptions) (_result *GetUserDatabasesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DbType) {
		body["DbType"] = request.DbType
	}

	if !dara.IsNil(request.GatewayId) {
		body["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.Host) {
		body["Host"] = request.Host
	}

	if !dara.IsNil(request.InstanceId) {
		body["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PageNumber) {
		body["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Port) {
		body["Port"] = request.Port
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SearchKey) {
		body["SearchKey"] = request.SearchKey
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetUserDatabases"),
		Version:     dara.String("2023-09-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetUserDatabasesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of databases added to a specified gateway.
//
// @param request - GetUserDatabasesRequest
//
// @return GetUserDatabasesResponse
func (client *Client) GetUserDatabases(request *GetUserDatabasesRequest) (_result *GetUserDatabasesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetUserDatabasesResponse{}
	_body, _err := client.GetUserDatabasesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of a gateway node.
//
// @param request - GetUserGatewayInstancesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetUserGatewayInstancesResponse
func (client *Client) GetUserGatewayInstancesWithOptions(request *GetUserGatewayInstancesRequest, runtime *dara.RuntimeOptions) (_result *GetUserGatewayInstancesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		body["GatewayId"] = request.GatewayId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetUserGatewayInstances"),
		Version:     dara.String("2023-09-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetUserGatewayInstancesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a gateway node.
//
// @param request - GetUserGatewayInstancesRequest
//
// @return GetUserGatewayInstancesResponse
func (client *Client) GetUserGatewayInstances(request *GetUserGatewayInstancesRequest) (_result *GetUserGatewayInstancesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetUserGatewayInstancesResponse{}
	_body, _err := client.GetUserGatewayInstancesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the list of DG gateways created by the user.
//
// @param request - GetUserGatewaysRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetUserGatewaysResponse
func (client *Client) GetUserGatewaysWithOptions(request *GetUserGatewaysRequest, runtime *dara.RuntimeOptions) (_result *GetUserGatewaysResponse, _err error) {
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

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SearchKey) {
		body["SearchKey"] = request.SearchKey
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetUserGateways"),
		Version:     dara.String("2023-09-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetUserGatewaysResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the list of DG gateways created by the user.
//
// @param request - GetUserGatewaysRequest
//
// @return GetUserGatewaysResponse
func (client *Client) GetUserGateways(request *GetUserGatewaysRequest) (_result *GetUserGatewaysResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetUserGatewaysResponse{}
	_body, _err := client.GetUserGatewaysWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of database access points.
//
// @param request - ListDatabaseAccessPointRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDatabaseAccessPointResponse
func (client *Client) ListDatabaseAccessPointWithOptions(request *ListDatabaseAccessPointRequest, runtime *dara.RuntimeOptions) (_result *ListDatabaseAccessPointResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DbInstanceId) {
		body["DbInstanceId"] = request.DbInstanceId
	}

	if !dara.IsNil(request.GatewayId) {
		body["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.Host) {
		body["Host"] = request.Host
	}

	if !dara.IsNil(request.PageNumber) {
		body["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Port) {
		body["Port"] = request.Port
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.SearchKey) {
		body["SearchKey"] = request.SearchKey
	}

	if !dara.IsNil(request.VpcId) {
		body["VpcId"] = request.VpcId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDatabaseAccessPoint"),
		Version:     dara.String("2023-09-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDatabaseAccessPointResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of database access points.
//
// @param request - ListDatabaseAccessPointRequest
//
// @return ListDatabaseAccessPointResponse
func (client *Client) ListDatabaseAccessPoint(request *ListDatabaseAccessPointRequest) (_result *ListDatabaseAccessPointResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListDatabaseAccessPointResponse{}
	_body, _err := client.ListDatabaseAccessPointWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the description and other information of a database.
//
// @param request - ModifyDatabaseRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDatabaseResponse
func (client *Client) ModifyDatabaseWithOptions(request *ModifyDatabaseRequest, runtime *dara.RuntimeOptions) (_result *ModifyDatabaseResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DbDescription) {
		body["DbDescription"] = request.DbDescription
	}

	if !dara.IsNil(request.DbName) {
		body["DbName"] = request.DbName
	}

	if !dara.IsNil(request.DbPassword) {
		body["DbPassword"] = request.DbPassword
	}

	if !dara.IsNil(request.DbType) {
		body["DbType"] = request.DbType
	}

	if !dara.IsNil(request.DbUserName) {
		body["DbUserName"] = request.DbUserName
	}

	if !dara.IsNil(request.Host) {
		body["Host"] = request.Host
	}

	if !dara.IsNil(request.InstanceId) {
		body["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Port) {
		body["Port"] = request.Port
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyDatabase"),
		Version:     dara.String("2023-09-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyDatabaseResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the description and other information of a database.
//
// @param request - ModifyDatabaseRequest
//
// @return ModifyDatabaseResponse
func (client *Client) ModifyDatabase(request *ModifyDatabaseRequest) (_result *ModifyDatabaseResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyDatabaseResponse{}
	_body, _err := client.ModifyDatabaseWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Call this API to modify the basic information of a gateway, including the gateway name and gateway description.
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
	body := map[string]interface{}{}
	if !dara.IsNil(request.GatewayDesc) {
		body["GatewayDesc"] = request.GatewayDesc
	}

	if !dara.IsNil(request.GatewayId) {
		body["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.GatewayName) {
		body["GatewayName"] = request.GatewayName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyGateway"),
		Version:     dara.String("2023-09-14"),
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
// Call this API to modify the basic information of a gateway, including the gateway name and gateway description.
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
// Call this API operation to reconnect a database gateway to a database.
//
// @param request - RetryDatabaseRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RetryDatabaseResponse
func (client *Client) RetryDatabaseWithOptions(request *RetryDatabaseRequest, runtime *dara.RuntimeOptions) (_result *RetryDatabaseResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DbDescription) {
		body["DbDescription"] = request.DbDescription
	}

	if !dara.IsNil(request.DbName) {
		body["DbName"] = request.DbName
	}

	if !dara.IsNil(request.DbPassword) {
		body["DbPassword"] = request.DbPassword
	}

	if !dara.IsNil(request.DbType) {
		body["DbType"] = request.DbType
	}

	if !dara.IsNil(request.DbUserName) {
		body["DbUserName"] = request.DbUserName
	}

	if !dara.IsNil(request.GatewayId) {
		body["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.Host) {
		body["Host"] = request.Host
	}

	if !dara.IsNil(request.Port) {
		body["Port"] = request.Port
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RetryDatabase"),
		Version:     dara.String("2023-09-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RetryDatabaseResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Call this API operation to reconnect a database gateway to a database.
//
// @param request - RetryDatabaseRequest
//
// @return RetryDatabaseResponse
func (client *Client) RetryDatabase(request *RetryDatabaseRequest) (_result *RetryDatabaseResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RetryDatabaseResponse{}
	_body, _err := client.RetryDatabaseWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Stops a gateway.
//
// @param request - StopGatewayRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StopGatewayResponse
func (client *Client) StopGatewayWithOptions(request *StopGatewayRequest, runtime *dara.RuntimeOptions) (_result *StopGatewayResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		body["GatewayId"] = request.GatewayId
	}

	if !dara.IsNil(request.GatewayInstanceId) {
		body["GatewayInstanceId"] = request.GatewayInstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StopGateway"),
		Version:     dara.String("2023-09-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &StopGatewayResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Stops a gateway.
//
// @param request - StopGatewayRequest
//
// @return StopGatewayResponse
func (client *Client) StopGateway(request *StopGatewayRequest) (_result *StopGatewayResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &StopGatewayResponse{}
	_body, _err := client.StopGatewayWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}
