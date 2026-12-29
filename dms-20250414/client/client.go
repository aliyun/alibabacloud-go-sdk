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
	client.ProductId = dara.String("Dms")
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
	client.Endpoint, _err = client.GetEndpoint(dara.String("dms"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// Creates a data source that can be accessed by the Agent data gateway.
//
// Description:
//
// Enter the connection and authentication information for the data source. The connection is automatically tested before saving. If the test succeeds, the data source is created and metadata synchronization starts.
//
// @param request - AddAgenticDataSourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddAgenticDataSourceResponse
func (client *Client) AddAgenticDataSourceWithOptions(request *AddAgenticDataSourceRequest, runtime *dara.RuntimeOptions) (_result *AddAgenticDataSourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AdbSparkResourceGroup) {
		query["AdbSparkResourceGroup"] = request.AdbSparkResourceGroup
	}

	if !dara.IsNil(request.Alias) {
		query["Alias"] = request.Alias
	}

	if !dara.IsNil(request.AuthAccount) {
		query["AuthAccount"] = request.AuthAccount
	}

	if !dara.IsNil(request.AuthPassword) {
		query["AuthPassword"] = request.AuthPassword
	}

	if !dara.IsNil(request.AuthType) {
		query["AuthType"] = request.AuthType
	}

	if !dara.IsNil(request.CatalogName) {
		query["CatalogName"] = request.CatalogName
	}

	if !dara.IsNil(request.CreateMode) {
		query["CreateMode"] = request.CreateMode
	}

	if !dara.IsNil(request.DbType) {
		query["DbType"] = request.DbType
	}

	if !dara.IsNil(request.EnvType) {
		query["EnvType"] = request.EnvType
	}

	if !dara.IsNil(request.Host) {
		query["Host"] = request.Host
	}

	if !dara.IsNil(request.InstanceResourceId) {
		query["InstanceResourceId"] = request.InstanceResourceId
	}

	if !dara.IsNil(request.InstanceSource) {
		query["InstanceSource"] = request.InstanceSource
	}

	if !dara.IsNil(request.KmsSecret) {
		query["KmsSecret"] = request.KmsSecret
	}

	if !dara.IsNil(request.PolicyId) {
		query["PolicyId"] = request.PolicyId
	}

	if !dara.IsNil(request.Port) {
		query["Port"] = request.Port
	}

	if !dara.IsNil(request.RoleArn) {
		query["RoleArn"] = request.RoleArn
	}

	if !dara.IsNil(request.Schema) {
		query["Schema"] = request.Schema
	}

	if !dara.IsNil(request.SnowflakeRole) {
		query["SnowflakeRole"] = request.SnowflakeRole
	}

	if !dara.IsNil(request.SnowflakeWarehouse) {
		query["SnowflakeWarehouse"] = request.SnowflakeWarehouse
	}

	if !dara.IsNil(request.SyncAlias) {
		query["SyncAlias"] = request.SyncAlias
	}

	if !dara.IsNil(request.UseSsl) {
		query["UseSsl"] = request.UseSsl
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
		Action:      dara.String("AddAgenticDataSource"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddAgenticDataSourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a data source that can be accessed by the Agent data gateway.
//
// Description:
//
// Enter the connection and authentication information for the data source. The connection is automatically tested before saving. If the test succeeds, the data source is created and metadata synchronization starts.
//
// @param request - AddAgenticDataSourceRequest
//
// @return AddAgenticDataSourceResponse
func (client *Client) AddAgenticDataSource(request *AddAgenticDataSourceRequest) (_result *AddAgenticDataSourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddAgenticDataSourceResponse{}
	_body, _err := client.AddAgenticDataSourceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds a memory entry to a DataAgent.
//
// @param request - AddDataAgentMemoryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddDataAgentMemoryResponse
func (client *Client) AddDataAgentMemoryWithOptions(request *AddDataAgentMemoryRequest, runtime *dara.RuntimeOptions) (_result *AddDataAgentMemoryResponse, _err error) {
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

	if !dara.IsNil(request.DMSUnit) {
		query["DMSUnit"] = request.DMSUnit
	}

	if !dara.IsNil(request.FromId) {
		query["FromId"] = request.FromId
	}

	if !dara.IsNil(request.Label) {
		query["Label"] = request.Label
	}

	if !dara.IsNil(request.MemFrom) {
		query["MemFrom"] = request.MemFrom
	}

	if !dara.IsNil(request.SessionUuid) {
		query["SessionUuid"] = request.SessionUuid
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddDataAgentMemory"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddDataAgentMemoryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds a memory entry to a DataAgent.
//
// @param request - AddDataAgentMemoryRequest
//
// @return AddDataAgentMemoryResponse
func (client *Client) AddDataAgentMemory(request *AddDataAgentMemoryRequest) (_result *AddDataAgentMemoryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddDataAgentMemoryResponse{}
	_body, _err := client.AddDataAgentMemoryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Adds a user to a specified workspace.
//
// @param request - AddUserToDataAgentWorkspaceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddUserToDataAgentWorkspaceResponse
func (client *Client) AddUserToDataAgentWorkspaceWithOptions(request *AddUserToDataAgentWorkspaceRequest, runtime *dara.RuntimeOptions) (_result *AddUserToDataAgentWorkspaceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DMSUnit) {
		query["DMSUnit"] = request.DMSUnit
	}

	if !dara.IsNil(request.MemberId) {
		query["MemberId"] = request.MemberId
	}

	if !dara.IsNil(request.RoleName) {
		query["RoleName"] = request.RoleName
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddUserToDataAgentWorkspace"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddUserToDataAgentWorkspaceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Adds a user to a specified workspace.
//
// @param request - AddUserToDataAgentWorkspaceRequest
//
// @return AddUserToDataAgentWorkspaceResponse
func (client *Client) AddUserToDataAgentWorkspace(request *AddUserToDataAgentWorkspaceRequest) (_result *AddUserToDataAgentWorkspaceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddUserToDataAgentWorkspaceResponse{}
	_body, _err := client.AddUserToDataAgentWorkspaceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// CheckDataAgentMemoryConfig - Queries the memory generation and usage configuration of a DataAgent.
//
// @param request - CheckDataAgentMemoryConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckDataAgentMemoryConfigResponse
func (client *Client) CheckDataAgentMemoryConfigWithOptions(request *CheckDataAgentMemoryConfigRequest, runtime *dara.RuntimeOptions) (_result *CheckDataAgentMemoryConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DMSUnit) {
		query["DMSUnit"] = request.DMSUnit
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CheckDataAgentMemoryConfig"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckDataAgentMemoryConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// CheckDataAgentMemoryConfig - Queries the memory generation and usage configuration of a DataAgent.
//
// @param request - CheckDataAgentMemoryConfigRequest
//
// @return CheckDataAgentMemoryConfigResponse
func (client *Client) CheckDataAgentMemoryConfig(request *CheckDataAgentMemoryConfigRequest) (_result *CheckDataAgentMemoryConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CheckDataAgentMemoryConfigResponse{}
	_body, _err := client.CheckDataAgentMemoryConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Update an Airflow instance\\"s custom configuration
//
// Description:
//
// Configure the airflow\\.cfg file for DMS Airflow.
//
// @param tmpReq - ConfigAirflowRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ConfigAirflowResponse
func (client *Client) ConfigAirflowWithOptions(tmpReq *ConfigAirflowRequest, runtime *dara.RuntimeOptions) (_result *ConfigAirflowResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ConfigAirflowShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CustomAirflowCfg) {
		request.CustomAirflowCfgShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CustomAirflowCfg, dara.String("CustomAirflowCfg"), dara.String("simple"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AirflowId) {
		query["AirflowId"] = request.AirflowId
	}

	if !dara.IsNil(request.CustomAirflowCfgShrink) {
		query["CustomAirflowCfg"] = request.CustomAirflowCfgShrink
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ConfigAirflow"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ConfigAirflowResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Update an Airflow instance\\"s custom configuration
//
// Description:
//
// Configure the airflow\\.cfg file for DMS Airflow.
//
// @param request - ConfigAirflowRequest
//
// @return ConfigAirflowResponse
func (client *Client) ConfigAirflow(request *ConfigAirflowRequest) (_result *ConfigAirflowResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ConfigAirflowResponse{}
	_body, _err := client.ConfigAirflowWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Configures memory generation and usage for a DataAgent.
//
// @param request - ConfigDataAgentMemoryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ConfigDataAgentMemoryResponse
func (client *Client) ConfigDataAgentMemoryWithOptions(request *ConfigDataAgentMemoryRequest, runtime *dara.RuntimeOptions) (_result *ConfigDataAgentMemoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DMSUnit) {
		query["DMSUnit"] = request.DMSUnit
	}

	if !dara.IsNil(request.Enabled) {
		query["Enabled"] = request.Enabled
	}

	if !dara.IsNil(request.RecallEnabled) {
		query["RecallEnabled"] = request.RecallEnabled
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ConfigDataAgentMemory"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ConfigDataAgentMemoryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Configures memory generation and usage for a DataAgent.
//
// @param request - ConfigDataAgentMemoryRequest
//
// @return ConfigDataAgentMemoryResponse
func (client *Client) ConfigDataAgentMemory(request *ConfigDataAgentMemoryRequest) (_result *ConfigDataAgentMemoryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ConfigDataAgentMemoryResponse{}
	_body, _err := client.ConfigDataAgentMemoryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a Database Gateway agent identity.
//
// @param request - CreateAgentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAgentResponse
func (client *Client) CreateAgentWithOptions(request *CreateAgentRequest, runtime *dara.RuntimeOptions) (_result *CreateAgentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AgentName) {
		query["AgentName"] = request.AgentName
	}

	if !dara.IsNil(request.AgentType) {
		query["AgentType"] = request.AgentType
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.ExpireAfterSeconds) {
		query["ExpireAfterSeconds"] = request.ExpireAfterSeconds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAgent"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAgentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a Database Gateway agent identity.
//
// @param request - CreateAgentRequest
//
// @return CreateAgentResponse
func (client *Client) CreateAgent(request *CreateAgentRequest) (_result *CreateAgentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateAgentResponse{}
	_body, _err := client.CreateAgentWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a temporary credential for an agent to execute SQL statements.
//
// Description:
//
// The credential is used to execute SQL statements through the data gateway (OneQuery) and can be restricted to the instance level or the database level.
//
// Fixed properties of the credential:
//
// - Validity period: 10 minutes after creation.
//
// - Maximum number of connections: 500.
//
// @param request - CreateAgenticSqlExecuteCredentialRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAgenticSqlExecuteCredentialResponse
func (client *Client) CreateAgenticSqlExecuteCredentialWithOptions(request *CreateAgenticSqlExecuteCredentialRequest, runtime *dara.RuntimeOptions) (_result *CreateAgenticSqlExecuteCredentialResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CatalogName) {
		query["CatalogName"] = request.CatalogName
	}

	if !dara.IsNil(request.CatalogUuid) {
		query["CatalogUuid"] = request.CatalogUuid
	}

	if !dara.IsNil(request.DatabaseUuid) {
		query["DatabaseUuid"] = request.DatabaseUuid
	}

	if !dara.IsNil(request.QualifiedName) {
		query["QualifiedName"] = request.QualifiedName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAgenticSqlExecuteCredential"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAgenticSqlExecuteCredentialResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a temporary credential for an agent to execute SQL statements.
//
// Description:
//
// The credential is used to execute SQL statements through the data gateway (OneQuery) and can be restricted to the instance level or the database level.
//
// Fixed properties of the credential:
//
// - Validity period: 10 minutes after creation.
//
// - Maximum number of connections: 500.
//
// @param request - CreateAgenticSqlExecuteCredentialRequest
//
// @return CreateAgenticSqlExecuteCredentialResponse
func (client *Client) CreateAgenticSqlExecuteCredential(request *CreateAgenticSqlExecuteCredentialRequest) (_result *CreateAgenticSqlExecuteCredentialResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateAgenticSqlExecuteCredentialResponse{}
	_body, _err := client.CreateAgenticSqlExecuteCredentialWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an Airflow instance in a workspace.
//
// Description:
//
// Creates an Airflow instance in a workspace.
//
// @param tmpReq - CreateAirflowRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAirflowResponse
func (client *Client) CreateAirflowWithOptions(tmpReq *CreateAirflowRequest, runtime *dara.RuntimeOptions) (_result *CreateAirflowResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateAirflowShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.DataMountInfoList) {
		request.DataMountInfoListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DataMountInfoList, dara.String("DataMountInfoList"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AirflowName) {
		query["AirflowName"] = request.AirflowName
	}

	if !dara.IsNil(request.AirflowVersion) {
		query["AirflowVersion"] = request.AirflowVersion
	}

	if !dara.IsNil(request.AppSpec) {
		query["AppSpec"] = request.AppSpec
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DagsDir) {
		query["DagsDir"] = request.DagsDir
	}

	if !dara.IsNil(request.DataMountInfoListShrink) {
		query["DataMountInfoList"] = request.DataMountInfoListShrink
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.EnableLineage) {
		query["EnableLineage"] = request.EnableLineage
	}

	if !dara.IsNil(request.EnableServerless) {
		query["EnableServerless"] = request.EnableServerless
	}

	if !dara.IsNil(request.GracefulShutdownTimeout) {
		query["GracefulShutdownTimeout"] = request.GracefulShutdownTimeout
	}

	if !dara.IsNil(request.LineageReplicas) {
		query["LineageReplicas"] = request.LineageReplicas
	}

	if !dara.IsNil(request.LineageSpec) {
		query["LineageSpec"] = request.LineageSpec
	}

	if !dara.IsNil(request.OssBucketName) {
		query["OssBucketName"] = request.OssBucketName
	}

	if !dara.IsNil(request.OssPath) {
		query["OssPath"] = request.OssPath
	}

	if !dara.IsNil(request.PluginsDir) {
		query["PluginsDir"] = request.PluginsDir
	}

	if !dara.IsNil(request.RequirementFile) {
		query["RequirementFile"] = request.RequirementFile
	}

	if !dara.IsNil(request.SecurityGroupId) {
		query["SecurityGroupId"] = request.SecurityGroupId
	}

	if !dara.IsNil(request.StartupFile) {
		query["StartupFile"] = request.StartupFile
	}

	if !dara.IsNil(request.VSwitchId) {
		query["VSwitchId"] = request.VSwitchId
	}

	if !dara.IsNil(request.VpcId) {
		query["VpcId"] = request.VpcId
	}

	if !dara.IsNil(request.WorkerServerlessReplicas) {
		query["WorkerServerlessReplicas"] = request.WorkerServerlessReplicas
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	if !dara.IsNil(request.ZoneId) {
		query["ZoneId"] = request.ZoneId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAirflow"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAirflowResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an Airflow instance in a workspace.
//
// Description:
//
// Creates an Airflow instance in a workspace.
//
// @param request - CreateAirflowRequest
//
// @return CreateAirflowResponse
func (client *Client) CreateAirflow(request *CreateAirflowRequest) (_result *CreateAirflowResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateAirflowResponse{}
	_body, _err := client.CreateAirflowWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Obtains logon credentials for an Airflow instance hosted by Data Management Service (DMS). Use the returned token and host endpoint to construct a logon URL for the Airflow web UI.
//
// @param request - CreateAirflowLoginTokenRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAirflowLoginTokenResponse
func (client *Client) CreateAirflowLoginTokenWithOptions(request *CreateAirflowLoginTokenRequest, runtime *dara.RuntimeOptions) (_result *CreateAirflowLoginTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AirflowId) {
		query["AirflowId"] = request.AirflowId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAirflowLoginToken"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAirflowLoginTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Obtains logon credentials for an Airflow instance hosted by Data Management Service (DMS). Use the returned token and host endpoint to construct a logon URL for the Airflow web UI.
//
// @param request - CreateAirflowLoginTokenRequest
//
// @return CreateAirflowLoginTokenResponse
func (client *Client) CreateAirflowLoginToken(request *CreateAirflowLoginTokenRequest) (_result *CreateAirflowLoginTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateAirflowLoginTokenResponse{}
	_body, _err := client.CreateAirflowLoginTokenWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a custom agent in a personal space or workspace.
//
// @param tmpReq - CreateCustomAgentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCustomAgentResponse
func (client *Client) CreateCustomAgentWithOptions(tmpReq *CreateCustomAgentRequest, runtime *dara.RuntimeOptions) (_result *CreateCustomAgentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateCustomAgentShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CallbackConfig) {
		request.CallbackConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CallbackConfig, dara.String("CallbackConfig"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.ExecutionConfig) {
		request.ExecutionConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ExecutionConfig, dara.String("ExecutionConfig"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.KnowledgeConfigList) {
		request.KnowledgeConfigListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.KnowledgeConfigList, dara.String("KnowledgeConfigList"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.KnowledgeSemanticConfigList) {
		request.KnowledgeSemanticConfigListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.KnowledgeSemanticConfigList, dara.String("KnowledgeSemanticConfigList"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.OntologyConfigList) {
		request.OntologyConfigListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.OntologyConfigList, dara.String("OntologyConfigList"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.RecommendQuestionList) {
		request.RecommendQuestionListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.RecommendQuestionList, dara.String("RecommendQuestionList"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.ScheduleTaskConfig) {
		request.ScheduleTaskConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ScheduleTaskConfig, dara.String("ScheduleTaskConfig"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.UserSpecifiedSkillList) {
		request.UserSpecifiedSkillListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UserSpecifiedSkillList, dara.String("UserSpecifiedSkillList"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AgentType) {
		query["AgentType"] = request.AgentType
	}

	if !dara.IsNil(request.CallbackConfigShrink) {
		query["CallbackConfig"] = request.CallbackConfigShrink
	}

	if !dara.IsNil(request.CreateFrom) {
		query["CreateFrom"] = request.CreateFrom
	}

	if !dara.IsNil(request.DMSUnit) {
		query["DMSUnit"] = request.DMSUnit
	}

	if !dara.IsNil(request.DataJson) {
		query["DataJson"] = request.DataJson
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.ExecutionConfigShrink) {
		query["ExecutionConfig"] = request.ExecutionConfigShrink
	}

	if !dara.IsNil(request.Instruction) {
		query["Instruction"] = request.Instruction
	}

	if !dara.IsNil(request.Knowledge) {
		query["Knowledge"] = request.Knowledge
	}

	if !dara.IsNil(request.KnowledgeConfigListShrink) {
		query["KnowledgeConfigList"] = request.KnowledgeConfigListShrink
	}

	if !dara.IsNil(request.KnowledgeSemanticConfigListShrink) {
		query["KnowledgeSemanticConfigList"] = request.KnowledgeSemanticConfigListShrink
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.OntologyConfigListShrink) {
		query["OntologyConfigList"] = request.OntologyConfigListShrink
	}

	if !dara.IsNil(request.RecommendQuestionListShrink) {
		query["RecommendQuestionList"] = request.RecommendQuestionListShrink
	}

	if !dara.IsNil(request.RelatedSessionId) {
		query["RelatedSessionId"] = request.RelatedSessionId
	}

	if !dara.IsNil(request.ScheduleTaskConfigShrink) {
		query["ScheduleTaskConfig"] = request.ScheduleTaskConfigShrink
	}

	if !dara.IsNil(request.TextReportConfig) {
		query["TextReportConfig"] = request.TextReportConfig
	}

	if !dara.IsNil(request.UserSpecifiedSkillListShrink) {
		query["UserSpecifiedSkillList"] = request.UserSpecifiedSkillListShrink
	}

	if !dara.IsNil(request.WebReportConfig) {
		query["WebReportConfig"] = request.WebReportConfig
	}

	if !dara.IsNil(request.WebReportTheme) {
		query["WebReportTheme"] = request.WebReportTheme
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCustomAgent"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCustomAgentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a custom agent in a personal space or workspace.
//
// @param request - CreateCustomAgentRequest
//
// @return CreateCustomAgentResponse
func (client *Client) CreateCustomAgent(request *CreateCustomAgentRequest) (_result *CreateCustomAgentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateCustomAgentResponse{}
	_body, _err := client.CreateCustomAgentWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an accuracy test instance.
//
// @param request - CreateDataAgentAccuracyTestRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDataAgentAccuracyTestResponse
func (client *Client) CreateDataAgentAccuracyTestWithOptions(request *CreateDataAgentAccuracyTestRequest, runtime *dara.RuntimeOptions) (_result *CreateDataAgentAccuracyTestResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CustomAgentId) {
		query["CustomAgentId"] = request.CustomAgentId
	}

	if !dara.IsNil(request.Dataset) {
		query["Dataset"] = request.Dataset
	}

	if !dara.IsNil(request.Datasource) {
		query["Datasource"] = request.Datasource
	}

	if !dara.IsNil(request.Desc) {
		query["Desc"] = request.Desc
	}

	if !dara.IsNil(request.DmsUnit) {
		query["DmsUnit"] = request.DmsUnit
	}

	if !dara.IsNil(request.EvaluationPrompt) {
		query["EvaluationPrompt"] = request.EvaluationPrompt
	}

	if !dara.IsNil(request.FileId) {
		query["FileId"] = request.FileId
	}

	if !dara.IsNil(request.Language) {
		query["Language"] = request.Language
	}

	if !dara.IsNil(request.MaxConcurrent) {
		query["MaxConcurrent"] = request.MaxConcurrent
	}

	if !dara.IsNil(request.Mode) {
		query["Mode"] = request.Mode
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.NeedDelete) {
		query["NeedDelete"] = request.NeedDelete
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDataAgentAccuracyTest"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDataAgentAccuracyTestResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an accuracy test instance.
//
// @param request - CreateDataAgentAccuracyTestRequest
//
// @return CreateDataAgentAccuracyTestResponse
func (client *Client) CreateDataAgentAccuracyTest(request *CreateDataAgentAccuracyTestRequest) (_result *CreateDataAgentAccuracyTestResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateDataAgentAccuracyTestResponse{}
	_body, _err := client.CreateDataAgentAccuracyTestWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates feedback for a DataAgent.
//
// @param request - CreateDataAgentFeedbackRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDataAgentFeedbackResponse
func (client *Client) CreateDataAgentFeedbackWithOptions(request *CreateDataAgentFeedbackRequest, runtime *dara.RuntimeOptions) (_result *CreateDataAgentFeedbackResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DMSUnit) {
		query["DMSUnit"] = request.DMSUnit
	}

	if !dara.IsNil(request.FeedbackContent) {
		query["FeedbackContent"] = request.FeedbackContent
	}

	if !dara.IsNil(request.FeedbackType) {
		query["FeedbackType"] = request.FeedbackType
	}

	if !dara.IsNil(request.LikeValue) {
		query["LikeValue"] = request.LikeValue
	}

	if !dara.IsNil(request.SessionId) {
		query["SessionId"] = request.SessionId
	}

	if !dara.IsNil(request.TargetId) {
		query["TargetId"] = request.TargetId
	}

	if !dara.IsNil(request.TargetType) {
		query["TargetType"] = request.TargetType
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDataAgentFeedback"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDataAgentFeedbackResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates feedback for a DataAgent.
//
// @param request - CreateDataAgentFeedbackRequest
//
// @return CreateDataAgentFeedbackResponse
func (client *Client) CreateDataAgentFeedback(request *CreateDataAgentFeedbackRequest) (_result *CreateDataAgentFeedbackResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateDataAgentFeedbackResponse{}
	_body, _err := client.CreateDataAgentFeedbackWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a DataAgent knowledge base. The knowledge base creator has read and write permissions. Other workspace members have permission to use it.
//
// @param request - CreateDataAgentKnowledgeBaseRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDataAgentKnowledgeBaseResponse
func (client *Client) CreateDataAgentKnowledgeBaseWithOptions(request *CreateDataAgentKnowledgeBaseRequest, runtime *dara.RuntimeOptions) (_result *CreateDataAgentKnowledgeBaseResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DMSUnit) {
		query["DMSUnit"] = request.DMSUnit
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.FromKbUuid) {
		query["FromKbUuid"] = request.FromKbUuid
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDataAgentKnowledgeBase"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDataAgentKnowledgeBaseResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a DataAgent knowledge base. The knowledge base creator has read and write permissions. Other workspace members have permission to use it.
//
// @param request - CreateDataAgentKnowledgeBaseRequest
//
// @return CreateDataAgentKnowledgeBaseResponse
func (client *Client) CreateDataAgentKnowledgeBase(request *CreateDataAgentKnowledgeBaseRequest) (_result *CreateDataAgentKnowledgeBaseResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateDataAgentKnowledgeBaseResponse{}
	_body, _err := client.CreateDataAgentKnowledgeBaseWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a DataAgent session.
//
// @param tmpReq - CreateDataAgentSessionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDataAgentSessionResponse
func (client *Client) CreateDataAgentSessionWithOptions(tmpReq *CreateDataAgentSessionRequest, runtime *dara.RuntimeOptions) (_result *CreateDataAgentSessionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateDataAgentSessionShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.SessionConfig) {
		request.SessionConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SessionConfig, dara.String("SessionConfig"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DMSUnit) {
		query["DMSUnit"] = request.DMSUnit
	}

	if !dara.IsNil(request.File) {
		query["File"] = request.File
	}

	if !dara.IsNil(request.SessionConfigShrink) {
		query["SessionConfig"] = request.SessionConfigShrink
	}

	if !dara.IsNil(request.Title) {
		query["Title"] = request.Title
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDataAgentSession"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDataAgentSessionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a DataAgent session.
//
// @param request - CreateDataAgentSessionRequest
//
// @return CreateDataAgentSessionResponse
func (client *Client) CreateDataAgentSession(request *CreateDataAgentSessionRequest) (_result *CreateDataAgentSessionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateDataAgentSessionResponse{}
	_body, _err := client.CreateDataAgentSessionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates and registers a DataAgent skill.
//
// @param request - CreateDataAgentSkillMetaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDataAgentSkillMetaResponse
func (client *Client) CreateDataAgentSkillMetaWithOptions(request *CreateDataAgentSkillMetaRequest, runtime *dara.RuntimeOptions) (_result *CreateDataAgentSkillMetaResponse, _err error) {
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

	if !dara.IsNil(request.SkillId) {
		query["SkillId"] = request.SkillId
	}

	if !dara.IsNil(request.SkillName) {
		query["SkillName"] = request.SkillName
	}

	if !dara.IsNil(request.UploadLocation) {
		query["UploadLocation"] = request.UploadLocation
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDataAgentSkillMeta"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDataAgentSkillMetaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates and registers a DataAgent skill.
//
// @param request - CreateDataAgentSkillMetaRequest
//
// @return CreateDataAgentSkillMetaResponse
func (client *Client) CreateDataAgentSkillMeta(request *CreateDataAgentSkillMetaRequest) (_result *CreateDataAgentSkillMetaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateDataAgentSkillMetaResponse{}
	_body, _err := client.CreateDataAgentSkillMetaWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a DataAgent theme.
//
// @param request - CreateDataAgentThemeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDataAgentThemeResponse
func (client *Client) CreateDataAgentThemeWithOptions(request *CreateDataAgentThemeRequest, runtime *dara.RuntimeOptions) (_result *CreateDataAgentThemeResponse, _err error) {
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

	if !dara.IsNil(request.FileFrom) {
		query["FileFrom"] = request.FileFrom
	}

	if !dara.IsNil(request.ThemeId) {
		query["ThemeId"] = request.ThemeId
	}

	if !dara.IsNil(request.ThemeName) {
		query["ThemeName"] = request.ThemeName
	}

	if !dara.IsNil(request.ThemeType) {
		query["ThemeType"] = request.ThemeType
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDataAgentTheme"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDataAgentThemeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a DataAgent theme.
//
// @param request - CreateDataAgentThemeRequest
//
// @return CreateDataAgentThemeResponse
func (client *Client) CreateDataAgentTheme(request *CreateDataAgentThemeRequest) (_result *CreateDataAgentThemeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateDataAgentThemeResponse{}
	_body, _err := client.CreateDataAgentThemeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a DataAgent collaborative workspace.
//
// @param request - CreateDataAgentWorkspaceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDataAgentWorkspaceResponse
func (client *Client) CreateDataAgentWorkspaceWithOptions(request *CreateDataAgentWorkspaceRequest, runtime *dara.RuntimeOptions) (_result *CreateDataAgentWorkspaceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Config) {
		query["Config"] = request.Config
	}

	if !dara.IsNil(request.DMSUnit) {
		query["DMSUnit"] = request.DMSUnit
	}

	if !dara.IsNil(request.IsSessionShareEnabled) {
		query["IsSessionShareEnabled"] = request.IsSessionShareEnabled
	}

	if !dara.IsNil(request.WorkspaceDesc) {
		query["WorkspaceDesc"] = request.WorkspaceDesc
	}

	if !dara.IsNil(request.WorkspaceName) {
		query["WorkspaceName"] = request.WorkspaceName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDataAgentWorkspace"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDataAgentWorkspaceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a DataAgent collaborative workspace.
//
// @param request - CreateDataAgentWorkspaceRequest
//
// @return CreateDataAgentWorkspaceResponse
func (client *Client) CreateDataAgentWorkspace(request *CreateDataAgentWorkspaceRequest) (_result *CreateDataAgentWorkspaceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateDataAgentWorkspaceResponse{}
	_body, _err := client.CreateDataAgentWorkspaceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an SQL template.
//
// @param request - CreateOneMetaSqlTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateOneMetaSqlTemplateResponse
func (client *Client) CreateOneMetaSqlTemplateWithOptions(request *CreateOneMetaSqlTemplateRequest, runtime *dara.RuntimeOptions) (_result *CreateOneMetaSqlTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CatalogUuid) {
		query["CatalogUuid"] = request.CatalogUuid
	}

	if !dara.IsNil(request.DatabaseUuid) {
		query["DatabaseUuid"] = request.DatabaseUuid
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.Expr) {
		query["Expr"] = request.Expr
	}

	if !dara.IsNil(request.Source) {
		query["Source"] = request.Source
	}

	if !dara.IsNil(request.SqlParams) {
		query["SqlParams"] = request.SqlParams
	}

	if !dara.IsNil(request.Tag) {
		query["Tag"] = request.Tag
	}

	if !dara.IsNil(request.Title) {
		query["Title"] = request.Title
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateOneMetaSqlTemplate"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateOneMetaSqlTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an SQL template.
//
// @param request - CreateOneMetaSqlTemplateRequest
//
// @return CreateOneMetaSqlTemplateResponse
func (client *Client) CreateOneMetaSqlTemplate(request *CreateOneMetaSqlTemplateRequest) (_result *CreateOneMetaSqlTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateOneMetaSqlTemplateResponse{}
	_body, _err := client.CreateOneMetaSqlTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a data source and its associated metadata catalog.
//
// Description:
//
// After deletion, the data source can no longer establish connections and cannot be recovered by calling the enable API operation.
//
// @param request - DeleteAgenticDataSourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteAgenticDataSourceResponse
func (client *Client) DeleteAgenticDataSourceWithOptions(request *DeleteAgenticDataSourceRequest, runtime *dara.RuntimeOptions) (_result *DeleteAgenticDataSourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DataSourceUuid) {
		query["DataSourceUuid"] = request.DataSourceUuid
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteAgenticDataSource"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteAgenticDataSourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a data source and its associated metadata catalog.
//
// Description:
//
// After deletion, the data source can no longer establish connections and cannot be recovered by calling the enable API operation.
//
// @param request - DeleteAgenticDataSourceRequest
//
// @return DeleteAgenticDataSourceResponse
func (client *Client) DeleteAgenticDataSource(request *DeleteAgenticDataSourceRequest) (_result *DeleteAgenticDataSourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteAgenticDataSourceResponse{}
	_body, _err := client.DeleteAgenticDataSourceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits an asynchronous deletion request for a VPC endpoint and returns the acceptance result.
//
// Description:
//
// After deletion, no new connections can be established for this data source, and it cannot be recovered by calling the enable operation.
//
// @param request - DeleteAgenticVpcEndpointRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteAgenticVpcEndpointResponse
func (client *Client) DeleteAgenticVpcEndpointWithOptions(request *DeleteAgenticVpcEndpointRequest, runtime *dara.RuntimeOptions) (_result *DeleteAgenticVpcEndpointResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EndpointId) {
		query["EndpointId"] = request.EndpointId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteAgenticVpcEndpoint"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteAgenticVpcEndpointResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits an asynchronous deletion request for a VPC endpoint and returns the acceptance result.
//
// Description:
//
// After deletion, no new connections can be established for this data source, and it cannot be recovered by calling the enable operation.
//
// @param request - DeleteAgenticVpcEndpointRequest
//
// @return DeleteAgenticVpcEndpointResponse
func (client *Client) DeleteAgenticVpcEndpoint(request *DeleteAgenticVpcEndpointRequest) (_result *DeleteAgenticVpcEndpointResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteAgenticVpcEndpointResponse{}
	_body, _err := client.DeleteAgenticVpcEndpointWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an Airflow instance.
//
// @param request - DeleteAirflowRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteAirflowResponse
func (client *Client) DeleteAirflowWithOptions(request *DeleteAirflowRequest, runtime *dara.RuntimeOptions) (_result *DeleteAirflowResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AirflowId) {
		query["AirflowId"] = request.AirflowId
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteAirflow"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteAirflowResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an Airflow instance.
//
// @param request - DeleteAirflowRequest
//
// @return DeleteAirflowResponse
func (client *Client) DeleteAirflow(request *DeleteAirflowRequest) (_result *DeleteAirflowResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteAirflowResponse{}
	_body, _err := client.DeleteAirflowWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Delete a custom agent in your personal workspace or a shared workspace. Note: Only custom agents that are newly created or offline can be deleted.
//
// @param request - DeleteCustomAgentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteCustomAgentResponse
func (client *Client) DeleteCustomAgentWithOptions(request *DeleteCustomAgentRequest, runtime *dara.RuntimeOptions) (_result *DeleteCustomAgentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CustomAgentId) {
		query["CustomAgentId"] = request.CustomAgentId
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteCustomAgent"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteCustomAgentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Delete a custom agent in your personal workspace or a shared workspace. Note: Only custom agents that are newly created or offline can be deleted.
//
// @param request - DeleteCustomAgentRequest
//
// @return DeleteCustomAgentResponse
func (client *Client) DeleteCustomAgent(request *DeleteCustomAgentRequest) (_result *DeleteCustomAgentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteCustomAgentResponse{}
	_body, _err := client.DeleteCustomAgentWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Releases a DataAgent seat.
//
// @param request - DeleteDataAgentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDataAgentResponse
func (client *Client) DeleteDataAgentWithOptions(request *DeleteDataAgentRequest, runtime *dara.RuntimeOptions) (_result *DeleteDataAgentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DMSUnit) {
		query["DMSUnit"] = request.DMSUnit
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDataAgent"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDataAgentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Releases a DataAgent seat.
//
// @param request - DeleteDataAgentRequest
//
// @return DeleteDataAgentResponse
func (client *Client) DeleteDataAgent(request *DeleteDataAgentRequest) (_result *DeleteDataAgentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteDataAgentResponse{}
	_body, _err := client.DeleteDataAgentWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an accuracy test configuration item.
//
// Description:
//
// Deletes an accuracy test item.
//
// @param request - DeleteDataAgentAccuracyTestRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDataAgentAccuracyTestResponse
func (client *Client) DeleteDataAgentAccuracyTestWithOptions(request *DeleteDataAgentAccuracyTestRequest, runtime *dara.RuntimeOptions) (_result *DeleteDataAgentAccuracyTestResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccuracyTestInsId) {
		query["AccuracyTestInsId"] = request.AccuracyTestInsId
	}

	if !dara.IsNil(request.DmsUnit) {
		query["DmsUnit"] = request.DmsUnit
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDataAgentAccuracyTest"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDataAgentAccuracyTestResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an accuracy test configuration item.
//
// Description:
//
// Deletes an accuracy test item.
//
// @param request - DeleteDataAgentAccuracyTestRequest
//
// @return DeleteDataAgentAccuracyTestResponse
func (client *Client) DeleteDataAgentAccuracyTest(request *DeleteDataAgentAccuracyTestRequest) (_result *DeleteDataAgentAccuracyTestResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteDataAgentAccuracyTestResponse{}
	_body, _err := client.DeleteDataAgentAccuracyTestWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a DataAgent knowledge base.
//
// @param request - DeleteDataAgentKnowledgeBaseRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDataAgentKnowledgeBaseResponse
func (client *Client) DeleteDataAgentKnowledgeBaseWithOptions(request *DeleteDataAgentKnowledgeBaseRequest, runtime *dara.RuntimeOptions) (_result *DeleteDataAgentKnowledgeBaseResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DMSUnit) {
		query["DMSUnit"] = request.DMSUnit
	}

	if !dara.IsNil(request.KbUuid) {
		query["KbUuid"] = request.KbUuid
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDataAgentKnowledgeBase"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDataAgentKnowledgeBaseResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a DataAgent knowledge base.
//
// @param request - DeleteDataAgentKnowledgeBaseRequest
//
// @return DeleteDataAgentKnowledgeBaseResponse
func (client *Client) DeleteDataAgentKnowledgeBase(request *DeleteDataAgentKnowledgeBaseRequest) (_result *DeleteDataAgentKnowledgeBaseResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteDataAgentKnowledgeBaseResponse{}
	_body, _err := client.DeleteDataAgentKnowledgeBaseWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes MCP Servers from a specified workspace.
//
// @param tmpReq - DeleteDataAgentMcpRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDataAgentMcpResponse
func (client *Client) DeleteDataAgentMcpWithOptions(tmpReq *DeleteDataAgentMcpRequest, runtime *dara.RuntimeOptions) (_result *DeleteDataAgentMcpResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DeleteDataAgentMcpShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.McpServerIds) {
		request.McpServerIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.McpServerIds, dara.String("McpServerIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.McpServerIdsShrink) {
		query["McpServerIds"] = request.McpServerIdsShrink
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDataAgentMcp"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDataAgentMcpResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes MCP Servers from a specified workspace.
//
// @param request - DeleteDataAgentMcpRequest
//
// @return DeleteDataAgentMcpResponse
func (client *Client) DeleteDataAgentMcp(request *DeleteDataAgentMcpRequest) (_result *DeleteDataAgentMcpResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteDataAgentMcpResponse{}
	_body, _err := client.DeleteDataAgentMcpWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes the memory of a DataAgent.
//
// @param request - DeleteDataAgentMemoryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDataAgentMemoryResponse
func (client *Client) DeleteDataAgentMemoryWithOptions(request *DeleteDataAgentMemoryRequest, runtime *dara.RuntimeOptions) (_result *DeleteDataAgentMemoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DMSUnit) {
		query["DMSUnit"] = request.DMSUnit
	}

	if !dara.IsNil(request.Uuid) {
		query["Uuid"] = request.Uuid
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDataAgentMemory"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDataAgentMemoryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes the memory of a DataAgent.
//
// @param request - DeleteDataAgentMemoryRequest
//
// @return DeleteDataAgentMemoryResponse
func (client *Client) DeleteDataAgentMemory(request *DeleteDataAgentMemoryRequest) (_result *DeleteDataAgentMemoryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteDataAgentMemoryResponse{}
	_body, _err := client.DeleteDataAgentMemoryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a DataAgent skill.
//
// @param request - DeleteDataAgentSkillMetaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDataAgentSkillMetaResponse
func (client *Client) DeleteDataAgentSkillMetaWithOptions(request *DeleteDataAgentSkillMetaRequest, runtime *dara.RuntimeOptions) (_result *DeleteDataAgentSkillMetaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.SkillId) {
		query["SkillId"] = request.SkillId
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDataAgentSkillMeta"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDataAgentSkillMetaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a DataAgent skill.
//
// @param request - DeleteDataAgentSkillMetaRequest
//
// @return DeleteDataAgentSkillMetaResponse
func (client *Client) DeleteDataAgentSkillMeta(request *DeleteDataAgentSkillMetaRequest) (_result *DeleteDataAgentSkillMetaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteDataAgentSkillMetaResponse{}
	_body, _err := client.DeleteDataAgentSkillMetaWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a DataAgent workspace.
//
// @param request - DeleteDataAgentWorkspaceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDataAgentWorkspaceResponse
func (client *Client) DeleteDataAgentWorkspaceWithOptions(request *DeleteDataAgentWorkspaceRequest, runtime *dara.RuntimeOptions) (_result *DeleteDataAgentWorkspaceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DMSUnit) {
		query["DMSUnit"] = request.DMSUnit
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDataAgentWorkspace"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDataAgentWorkspaceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a DataAgent workspace.
//
// @param request - DeleteDataAgentWorkspaceRequest
//
// @return DeleteDataAgentWorkspaceResponse
func (client *Client) DeleteDataAgentWorkspace(request *DeleteDataAgentWorkspaceRequest) (_result *DeleteDataAgentWorkspaceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteDataAgentWorkspaceResponse{}
	_body, _err := client.DeleteDataAgentWorkspaceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a document from a specified knowledge base.
//
// @param request - DeleteDocumentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDocumentResponse
func (client *Client) DeleteDocumentWithOptions(request *DeleteDocumentRequest, runtime *dara.RuntimeOptions) (_result *DeleteDocumentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DocumentName) {
		body["DocumentName"] = request.DocumentName
	}

	if !dara.IsNil(request.KbUuid) {
		body["KbUuid"] = request.KbUuid
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDocument"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDocumentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a document from a specified knowledge base.
//
// @param request - DeleteDocumentRequest
//
// @return DeleteDocumentResponse
func (client *Client) DeleteDocument(request *DeleteDocumentRequest) (_result *DeleteDocumentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteDocumentResponse{}
	_body, _err := client.DeleteDocumentWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes chunks from a document in a knowledge base.
//
// @param tmpReq - DeleteDocumentChunksRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDocumentChunksResponse
func (client *Client) DeleteDocumentChunksWithOptions(tmpReq *DeleteDocumentChunksRequest, runtime *dara.RuntimeOptions) (_result *DeleteDocumentChunksResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DeleteDocumentChunksShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ChunkIds) {
		request.ChunkIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ChunkIds, dara.String("ChunkIds"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ChunkIdsShrink) {
		body["ChunkIds"] = request.ChunkIdsShrink
	}

	if !dara.IsNil(request.DocumentName) {
		body["DocumentName"] = request.DocumentName
	}

	if !dara.IsNil(request.KbUuid) {
		body["KbUuid"] = request.KbUuid
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDocumentChunks"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDocumentChunksResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes chunks from a document in a knowledge base.
//
// @param request - DeleteDocumentChunksRequest
//
// @return DeleteDocumentChunksResponse
func (client *Client) DeleteDocumentChunks(request *DeleteDocumentChunksRequest) (_result *DeleteDocumentChunksResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteDocumentChunksResponse{}
	_body, _err := client.DeleteDocumentChunksWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # DeleteFileUpload
//
// @param request - DeleteFileUploadRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteFileUploadResponse
func (client *Client) DeleteFileUploadWithOptions(request *DeleteFileUploadRequest, runtime *dara.RuntimeOptions) (_result *DeleteFileUploadResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CallFrom) {
		query["CallFrom"] = request.CallFrom
	}

	if !dara.IsNil(request.DmsUnit) {
		query["DmsUnit"] = request.DmsUnit
	}

	if !dara.IsNil(request.FileId) {
		query["FileId"] = request.FileId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteFileUpload"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteFileUploadResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # DeleteFileUpload
//
// @param request - DeleteFileUploadRequest
//
// @return DeleteFileUploadResponse
func (client *Client) DeleteFileUpload(request *DeleteFileUploadRequest) (_result *DeleteFileUploadResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteFileUploadResponse{}
	_body, _err := client.DeleteFileUploadWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an Ossie model from onemeta 3.0.
//
// @param request - DeleteOneMetaOssieModelRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteOneMetaOssieModelResponse
func (client *Client) DeleteOneMetaOssieModelWithOptions(request *DeleteOneMetaOssieModelRequest, runtime *dara.RuntimeOptions) (_result *DeleteOneMetaOssieModelResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.KnowledgeUuid) {
		query["KnowledgeUuid"] = request.KnowledgeUuid
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteOneMetaOssieModel"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteOneMetaOssieModelResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an Ossie model from onemeta 3.0.
//
// @param request - DeleteOneMetaOssieModelRequest
//
// @return DeleteOneMetaOssieModelResponse
func (client *Client) DeleteOneMetaOssieModel(request *DeleteOneMetaOssieModelRequest) (_result *DeleteOneMetaOssieModelResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteOneMetaOssieModelResponse{}
	_body, _err := client.DeleteOneMetaOssieModelWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a knowledge base in OneMeta 3.0.
//
// @param request - DeleteOneMetaSqlTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteOneMetaSqlTemplateResponse
func (client *Client) DeleteOneMetaSqlTemplateWithOptions(request *DeleteOneMetaSqlTemplateRequest, runtime *dara.RuntimeOptions) (_result *DeleteOneMetaSqlTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.KnowledgeUuid) {
		query["KnowledgeUuid"] = request.KnowledgeUuid
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteOneMetaSqlTemplate"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteOneMetaSqlTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a knowledge base in OneMeta 3.0.
//
// @param request - DeleteOneMetaSqlTemplateRequest
//
// @return DeleteOneMetaSqlTemplateResponse
func (client *Client) DeleteOneMetaSqlTemplate(request *DeleteOneMetaSqlTemplateRequest) (_result *DeleteOneMetaSqlTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteOneMetaSqlTemplateResponse{}
	_body, _err := client.DeleteOneMetaSqlTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a code file or directory from a workspace.
//
// Description:
//
// This operation permanently removes a specified code file or directory.
//
// @param request - DeleteWorkspaceCodeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteWorkspaceCodeResponse
func (client *Client) DeleteWorkspaceCodeWithOptions(request *DeleteWorkspaceCodeRequest, runtime *dara.RuntimeOptions) (_result *DeleteWorkspaceCodeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Path) {
		query["Path"] = request.Path
	}

	if !dara.IsNil(request.Repo) {
		query["Repo"] = request.Repo
	}

	if !dara.IsNil(request.Symlink) {
		query["Symlink"] = request.Symlink
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteWorkspaceCode"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteWorkspaceCodeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a code file or directory from a workspace.
//
// Description:
//
// This operation permanently removes a specified code file or directory.
//
// @param request - DeleteWorkspaceCodeRequest
//
// @return DeleteWorkspaceCodeResponse
func (client *Client) DeleteWorkspaceCode(request *DeleteWorkspaceCodeRequest) (_result *DeleteWorkspaceCodeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteWorkspaceCodeResponse{}
	_body, _err := client.DeleteWorkspaceCodeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of a custom agent by custom agent ID.
//
// @param request - DescribeCustomAgentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCustomAgentResponse
func (client *Client) DescribeCustomAgentWithOptions(request *DescribeCustomAgentRequest, runtime *dara.RuntimeOptions) (_result *DescribeCustomAgentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CustomAgentId) {
		query["CustomAgentId"] = request.CustomAgentId
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCustomAgent"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCustomAgentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a custom agent by custom agent ID.
//
// @param request - DescribeCustomAgentRequest
//
// @return DescribeCustomAgentResponse
func (client *Client) DescribeCustomAgent(request *DescribeCustomAgentRequest) (_result *DescribeCustomAgentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCustomAgentResponse{}
	_body, _err := client.DescribeCustomAgentWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// DescribeCustomAgentMonitorMetrics - Retrieves monitoring metrics data for custom agents, including trend data.
//
// @param request - DescribeCustomAgentMonitorMetricsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCustomAgentMonitorMetricsResponse
func (client *Client) DescribeCustomAgentMonitorMetricsWithOptions(request *DescribeCustomAgentMonitorMetricsRequest, runtime *dara.RuntimeOptions) (_result *DescribeCustomAgentMonitorMetricsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CustomAgentId) {
		query["CustomAgentId"] = request.CustomAgentId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Granularity) {
		query["Granularity"] = request.Granularity
	}

	if !dara.IsNil(request.QueryType) {
		query["QueryType"] = request.QueryType
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCustomAgentMonitorMetrics"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCustomAgentMonitorMetricsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// DescribeCustomAgentMonitorMetrics - Retrieves monitoring metrics data for custom agents, including trend data.
//
// @param request - DescribeCustomAgentMonitorMetricsRequest
//
// @return DescribeCustomAgentMonitorMetricsResponse
func (client *Client) DescribeCustomAgentMonitorMetrics(request *DescribeCustomAgentMonitorMetricsRequest) (_result *DescribeCustomAgentMonitorMetricsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCustomAgentMonitorMetricsResponse{}
	_body, _err := client.DescribeCustomAgentMonitorMetricsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries DataAgent metrics.
//
// @param request - DescribeDataAgentMetricsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDataAgentMetricsResponse
func (client *Client) DescribeDataAgentMetricsWithOptions(request *DescribeDataAgentMetricsRequest, runtime *dara.RuntimeOptions) (_result *DescribeDataAgentMetricsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.MetricNames) {
		query["MetricNames"] = request.MetricNames
	}

	if !dara.IsNil(request.MetricType) {
		query["MetricType"] = request.MetricType
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDataAgentMetrics"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDataAgentMetricsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries DataAgent metrics.
//
// @param request - DescribeDataAgentMetricsRequest
//
// @return DescribeDataAgentMetricsResponse
func (client *Client) DescribeDataAgentMetrics(request *DescribeDataAgentMetricsRequest) (_result *DescribeDataAgentMetricsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDataAgentMetricsResponse{}
	_body, _err := client.DescribeDataAgentMetricsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the description of a DataAgent session.
//
// @param request - DescribeDataAgentSessionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDataAgentSessionResponse
func (client *Client) DescribeDataAgentSessionWithOptions(request *DescribeDataAgentSessionRequest, runtime *dara.RuntimeOptions) (_result *DescribeDataAgentSessionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DMSUnit) {
		query["DMSUnit"] = request.DMSUnit
	}

	if !dara.IsNil(request.SessionId) {
		query["SessionId"] = request.SessionId
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDataAgentSession"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDataAgentSessionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the description of a DataAgent session.
//
// @param request - DescribeDataAgentSessionRequest
//
// @return DescribeDataAgentSessionResponse
func (client *Client) DescribeDataAgentSession(request *DescribeDataAgentSessionRequest) (_result *DescribeDataAgentSessionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDataAgentSessionResponse{}
	_body, _err := client.DescribeDataAgentSessionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the download link for a DataAgent skill.
//
// @param request - DescribeDataAgentSkillDownloadRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDataAgentSkillDownloadResponse
func (client *Client) DescribeDataAgentSkillDownloadWithOptions(request *DescribeDataAgentSkillDownloadRequest, runtime *dara.RuntimeOptions) (_result *DescribeDataAgentSkillDownloadResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.SkillId) {
		query["SkillId"] = request.SkillId
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDataAgentSkillDownload"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDataAgentSkillDownloadResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the download link for a DataAgent skill.
//
// @param request - DescribeDataAgentSkillDownloadRequest
//
// @return DescribeDataAgentSkillDownloadResponse
func (client *Client) DescribeDataAgentSkillDownload(request *DescribeDataAgentSkillDownloadRequest) (_result *DescribeDataAgentSkillDownloadResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDataAgentSkillDownloadResponse{}
	_body, _err := client.DescribeDataAgentSkillDownloadWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Invokes the DescribeDataAgentTheme operation to query the details of a single DataAgent theme, including the theme name, stage, source, common scenarios, description, and creation and modification times.
//
// @param request - DescribeDataAgentThemeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDataAgentThemeResponse
func (client *Client) DescribeDataAgentThemeWithOptions(request *DescribeDataAgentThemeRequest, runtime *dara.RuntimeOptions) (_result *DescribeDataAgentThemeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ThemeId) {
		query["ThemeId"] = request.ThemeId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDataAgentTheme"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDataAgentThemeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Invokes the DescribeDataAgentTheme operation to query the details of a single DataAgent theme, including the theme name, stage, source, common scenarios, description, and creation and modification times.
//
// @param request - DescribeDataAgentThemeRequest
//
// @return DescribeDataAgentThemeResponse
func (client *Client) DescribeDataAgentTheme(request *DescribeDataAgentThemeRequest) (_result *DescribeDataAgentThemeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDataAgentThemeResponse{}
	_body, _err := client.DescribeDataAgentThemeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the computed data permissions of a specified user for administrators, including the default data access policy, table permissions, and row and column permissions.
//
// @param tmpReq - DescribeDataAgentUserPermissionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDataAgentUserPermissionsResponse
func (client *Client) DescribeDataAgentUserPermissionsWithOptions(tmpReq *DescribeDataAgentUserPermissionsRequest, runtime *dara.RuntimeOptions) (_result *DescribeDataAgentUserPermissionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DescribeDataAgentUserPermissionsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.DatabaseScopes) {
		request.DatabaseScopesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DatabaseScopes, dara.String("DatabaseScopes"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DatabaseScopesShrink) {
		query["DatabaseScopes"] = request.DatabaseScopesShrink
	}

	if !dara.IsNil(request.UserKey) {
		query["UserKey"] = request.UserKey
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDataAgentUserPermissions"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDataAgentUserPermissionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the computed data permissions of a specified user for administrators, including the default data access policy, table permissions, and row and column permissions.
//
// @param request - DescribeDataAgentUserPermissionsRequest
//
// @return DescribeDataAgentUserPermissionsResponse
func (client *Client) DescribeDataAgentUserPermissions(request *DescribeDataAgentUserPermissionsRequest) (_result *DescribeDataAgentUserPermissionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDataAgentUserPermissionsResponse{}
	_body, _err := client.DescribeDataAgentUserPermissionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of a specific document.
//
// @param request - DescribeDocumentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDocumentResponse
func (client *Client) DescribeDocumentWithOptions(request *DescribeDocumentRequest, runtime *dara.RuntimeOptions) (_result *DescribeDocumentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DocumentName) {
		body["DocumentName"] = request.DocumentName
	}

	if !dara.IsNil(request.KbUuid) {
		body["KbUuid"] = request.KbUuid
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDocument"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDocumentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a specific document.
//
// @param request - DescribeDocumentRequest
//
// @return DescribeDocumentResponse
func (client *Client) DescribeDocument(request *DescribeDocumentRequest) (_result *DescribeDocumentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDocumentResponse{}
	_body, _err := client.DescribeDocumentWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the signature information for file uploads.
//
// @param request - DescribeFileUploadSignatureRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeFileUploadSignatureResponse
func (client *Client) DescribeFileUploadSignatureWithOptions(request *DescribeFileUploadSignatureRequest, runtime *dara.RuntimeOptions) (_result *DescribeFileUploadSignatureResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CallFrom) {
		query["CallFrom"] = request.CallFrom
	}

	if !dara.IsNil(request.DmsUnit) {
		query["DmsUnit"] = request.DmsUnit
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeFileUploadSignature"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeFileUploadSignatureResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the signature information for file uploads.
//
// @param request - DescribeFileUploadSignatureRequest
//
// @return DescribeFileUploadSignatureResponse
func (client *Client) DescribeFileUploadSignature(request *DescribeFileUploadSignatureRequest) (_result *DescribeFileUploadSignatureResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeFileUploadSignatureResponse{}
	_body, _err := client.DescribeFileUploadSignatureWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the statistics of a knowledge base.
//
// @param request - DescribeKnowledgeBaseStatsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeKnowledgeBaseStatsResponse
func (client *Client) DescribeKnowledgeBaseStatsWithOptions(request *DescribeKnowledgeBaseStatsRequest, runtime *dara.RuntimeOptions) (_result *DescribeKnowledgeBaseStatsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.KbUuid) {
		query["KbUuid"] = request.KbUuid
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeKnowledgeBaseStats"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeKnowledgeBaseStatsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the statistics of a knowledge base.
//
// @param request - DescribeKnowledgeBaseStatsRequest
//
// @return DescribeKnowledgeBaseStatsResponse
func (client *Client) DescribeKnowledgeBaseStats(request *DescribeKnowledgeBaseStatsRequest) (_result *DescribeKnowledgeBaseStatsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeKnowledgeBaseStatsResponse{}
	_body, _err := client.DescribeKnowledgeBaseStatsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Generates a signature to upload a document to a knowledge base.
//
// @param request - DescribeKnowledgeBaseUploadSignatureRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeKnowledgeBaseUploadSignatureResponse
func (client *Client) DescribeKnowledgeBaseUploadSignatureWithOptions(request *DescribeKnowledgeBaseUploadSignatureRequest, runtime *dara.RuntimeOptions) (_result *DescribeKnowledgeBaseUploadSignatureResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.KbUuid) {
		query["KbUuid"] = request.KbUuid
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeKnowledgeBaseUploadSignature"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeKnowledgeBaseUploadSignatureResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Generates a signature to upload a document to a knowledge base.
//
// @param request - DescribeKnowledgeBaseUploadSignatureRequest
//
// @return DescribeKnowledgeBaseUploadSignatureResponse
func (client *Client) DescribeKnowledgeBaseUploadSignature(request *DescribeKnowledgeBaseUploadSignatureRequest) (_result *DescribeKnowledgeBaseUploadSignatureResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeKnowledgeBaseUploadSignatureResponse{}
	_body, _err := client.DescribeKnowledgeBaseUploadSignatureWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the signature information for uploading skill files.
//
// @param request - DescribeSkillFileUploadSignatureRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSkillFileUploadSignatureResponse
func (client *Client) DescribeSkillFileUploadSignatureWithOptions(request *DescribeSkillFileUploadSignatureRequest, runtime *dara.RuntimeOptions) (_result *DescribeSkillFileUploadSignatureResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSkillFileUploadSignature"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSkillFileUploadSignatureResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the signature information for uploading skill files.
//
// @param request - DescribeSkillFileUploadSignatureRequest
//
// @return DescribeSkillFileUploadSignatureResponse
func (client *Client) DescribeSkillFileUploadSignature(request *DescribeSkillFileUploadSignatureRequest) (_result *DescribeSkillFileUploadSignatureResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSkillFileUploadSignatureResponse{}
	_body, _err := client.DescribeSkillFileUploadSignatureWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Processes the file upload callback.
//
// @param request - FileUploadCallbackRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FileUploadCallbackResponse
func (client *Client) FileUploadCallbackWithOptions(request *FileUploadCallbackRequest, runtime *dara.RuntimeOptions) (_result *FileUploadCallbackResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CallFrom) {
		query["CallFrom"] = request.CallFrom
	}

	if !dara.IsNil(request.DmsUnit) {
		query["DmsUnit"] = request.DmsUnit
	}

	if !dara.IsNil(request.FileSize) {
		query["FileSize"] = request.FileSize
	}

	if !dara.IsNil(request.Filename) {
		query["Filename"] = request.Filename
	}

	if !dara.IsNil(request.OssBucket) {
		query["OssBucket"] = request.OssBucket
	}

	if !dara.IsNil(request.UploadLocation) {
		query["UploadLocation"] = request.UploadLocation
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FileUploadCallback"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &FileUploadCallbackResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Processes the file upload callback.
//
// @param request - FileUploadCallbackRequest
//
// @return FileUploadCallbackResponse
func (client *Client) FileUploadCallback(request *FileUploadCallbackRequest) (_result *FileUploadCallbackResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &FileUploadCallbackResponse{}
	_body, _err := client.FileUploadCallbackWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the agent associated with an install token after redemption. Data is empty if the token has not been redeemed.
//
// Description:
//
// Specify the install token issued by IssueAgenticInstallToken to query the agent generated or reused after the token is redeemed. The request fails if the install token does not exist. If the token has not been redeemed, or the associated credential or agent does not exist, the API call succeeds but Data is empty.
//
// @param request - GetAgenticAgentByInstallTokenRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAgenticAgentByInstallTokenResponse
func (client *Client) GetAgenticAgentByInstallTokenWithOptions(request *GetAgenticAgentByInstallTokenRequest, runtime *dara.RuntimeOptions) (_result *GetAgenticAgentByInstallTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstallToken) {
		query["InstallToken"] = request.InstallToken
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAgenticAgentByInstallToken"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAgenticAgentByInstallTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the agent associated with an install token after redemption. Data is empty if the token has not been redeemed.
//
// Description:
//
// Specify the install token issued by IssueAgenticInstallToken to query the agent generated or reused after the token is redeemed. The request fails if the install token does not exist. If the token has not been redeemed, or the associated credential or agent does not exist, the API call succeeds but Data is empty.
//
// @param request - GetAgenticAgentByInstallTokenRequest
//
// @return GetAgenticAgentByInstallTokenResponse
func (client *Client) GetAgenticAgentByInstallToken(request *GetAgenticAgentByInstallTokenRequest) (_result *GetAgenticAgentByInstallTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAgenticAgentByInstallTokenResponse{}
	_body, _err := client.GetAgenticAgentByInstallTokenWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of an Agentic DMS catalog based on the catalog UUID.
//
// @param request - GetAgenticCatalogRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAgenticCatalogResponse
func (client *Client) GetAgenticCatalogWithOptions(request *GetAgenticCatalogRequest, runtime *dara.RuntimeOptions) (_result *GetAgenticCatalogResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CatalogUuid) {
		query["CatalogUuid"] = request.CatalogUuid
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAgenticCatalog"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAgenticCatalogResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an Agentic DMS catalog based on the catalog UUID.
//
// @param request - GetAgenticCatalogRequest
//
// @return GetAgenticCatalogResponse
func (client *Client) GetAgenticCatalog(request *GetAgenticCatalogRequest) (_result *GetAgenticCatalogResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAgenticCatalogResponse{}
	_body, _err := client.GetAgenticCatalogWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a data source by UUID.
//
// Description:
//
// Queries the connection, authentication, status, and metadata catalog information of a specified data source under the current account. Only masked values are returned for passwords.
//
// @param request - GetAgenticDataSourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAgenticDataSourceResponse
func (client *Client) GetAgenticDataSourceWithOptions(request *GetAgenticDataSourceRequest, runtime *dara.RuntimeOptions) (_result *GetAgenticDataSourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DataSourceUuid) {
		query["DataSourceUuid"] = request.DataSourceUuid
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAgenticDataSource"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAgenticDataSourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a data source by UUID.
//
// Description:
//
// Queries the connection, authentication, status, and metadata catalog information of a specified data source under the current account. Only masked values are returned for passwords.
//
// @param request - GetAgenticDataSourceRequest
//
// @return GetAgenticDataSourceResponse
func (client *Client) GetAgenticDataSource(request *GetAgenticDataSourceRequest) (_result *GetAgenticDataSourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAgenticDataSourceResponse{}
	_body, _err := client.GetAgenticDataSourceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a database in Agentic DMS by database UUID.
//
// @param request - GetAgenticDatabaseRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAgenticDatabaseResponse
func (client *Client) GetAgenticDatabaseWithOptions(request *GetAgenticDatabaseRequest, runtime *dara.RuntimeOptions) (_result *GetAgenticDatabaseResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DatabaseUuid) {
		query["DatabaseUuid"] = request.DatabaseUuid
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAgenticDatabase"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAgenticDatabaseResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a database in Agentic DMS by database UUID.
//
// @param request - GetAgenticDatabaseRequest
//
// @return GetAgenticDatabaseResponse
func (client *Client) GetAgenticDatabase(request *GetAgenticDatabaseRequest) (_result *GetAgenticDatabaseResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAgenticDatabaseResponse{}
	_body, _err := client.GetAgenticDatabaseWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the fields of a table based on the database UUID and the fully qualified name of the table.
//
// @param request - GetAgenticTableColumnRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAgenticTableColumnResponse
func (client *Client) GetAgenticTableColumnWithOptions(request *GetAgenticTableColumnRequest, runtime *dara.RuntimeOptions) (_result *GetAgenticTableColumnResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DatabaseUuid) {
		query["DatabaseUuid"] = request.DatabaseUuid
	}

	if !dara.IsNil(request.TableQualifiedName) {
		query["TableQualifiedName"] = request.TableQualifiedName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAgenticTableColumn"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAgenticTableColumnResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the fields of a table based on the database UUID and the fully qualified name of the table.
//
// @param request - GetAgenticTableColumnRequest
//
// @return GetAgenticTableColumnResponse
func (client *Client) GetAgenticTableColumn(request *GetAgenticTableColumnRequest) (_result *GetAgenticTableColumnResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAgenticTableColumnResponse{}
	_body, _err := client.GetAgenticTableColumnWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the indexes of a table based on the database UUID and the fully qualified name of the table.
//
// @param request - GetAgenticTableIndexRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAgenticTableIndexResponse
func (client *Client) GetAgenticTableIndexWithOptions(request *GetAgenticTableIndexRequest, runtime *dara.RuntimeOptions) (_result *GetAgenticTableIndexResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DatabaseUuid) {
		query["DatabaseUuid"] = request.DatabaseUuid
	}

	if !dara.IsNil(request.TableQualifiedName) {
		query["TableQualifiedName"] = request.TableQualifiedName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAgenticTableIndex"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAgenticTableIndexResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the indexes of a table based on the database UUID and the fully qualified name of the table.
//
// @param request - GetAgenticTableIndexRequest
//
// @return GetAgenticTableIndexResponse
func (client *Client) GetAgenticTableIndex(request *GetAgenticTableIndexRequest) (_result *GetAgenticTableIndexResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAgenticTableIndexResponse{}
	_body, _err := client.GetAgenticTableIndexWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of an Airflow instance.
//
// @param request - GetAirflowRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAirflowResponse
func (client *Client) GetAirflowWithOptions(request *GetAirflowRequest, runtime *dara.RuntimeOptions) (_result *GetAirflowResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AirflowId) {
		query["AirflowId"] = request.AirflowId
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAirflow"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAirflowResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an Airflow instance.
//
// @param request - GetAirflowRequest
//
// @return GetAirflowResponse
func (client *Client) GetAirflow(request *GetAirflowRequest) (_result *GetAirflowResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAirflowResponse{}
	_body, _err := client.GetAirflowWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves chat content from a specific checkpoint by specifying the session ID and AgentId.
//
// Description:
//
// ## Request Description
//
// - The response is returned as an SSE stream, where each event follows the `SSEEvent` schema and contains meta-information such as the message level.
//
// - The `content` field in each SSE event may carry actual message text or a JSON object, depending on the value of `content_type`.
//
// @param request - GetChatContentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetChatContentResponse
func (client *Client) GetChatContentWithSSE(request *GetChatContentRequest, runtime *dara.RuntimeOptions, _yield chan *GetChatContentResponse, _yieldErr chan error) {
	defer close(_yield)
	client.getChatContentWithSSE_opYieldFunc(_yield, _yieldErr, request, runtime)
	return
}

// Summary:
//
// Retrieves chat content from a specific checkpoint by specifying the session ID and AgentId.
//
// Description:
//
// ## Request Description
//
// - The response is returned as an SSE stream, where each event follows the `SSEEvent` schema and contains meta-information such as the message level.
//
// - The `content` field in each SSE event may carry actual message text or a JSON object, depending on the value of `content_type`.
//
// @param request - GetChatContentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetChatContentResponse
func (client *Client) GetChatContentWithOptions(request *GetChatContentRequest, runtime *dara.RuntimeOptions) (_result *GetChatContentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AgentId) {
		query["AgentId"] = request.AgentId
	}

	if !dara.IsNil(request.Checkpoint) {
		query["Checkpoint"] = request.Checkpoint
	}

	if !dara.IsNil(request.DMSUnit) {
		query["DMSUnit"] = request.DMSUnit
	}

	if !dara.IsNil(request.SessionId) {
		query["SessionId"] = request.SessionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetChatContent"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetChatContentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves chat content from a specific checkpoint by specifying the session ID and AgentId.
//
// Description:
//
// ## Request Description
//
// - The response is returned as an SSE stream, where each event follows the `SSEEvent` schema and contains meta-information such as the message level.
//
// - The `content` field in each SSE event may carry actual message text or a JSON object, depending on the value of `content_type`.
//
// @param request - GetChatContentRequest
//
// @return GetChatContentResponse
func (client *Client) GetChatContent(request *GetChatContentRequest) (_result *GetChatContentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetChatContentResponse{}
	_body, _err := client.GetChatContentWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of an MCP Server by its ID, including the workspace, network, connection method, and running status.
//
// @param request - GetDataAgentMcpRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDataAgentMcpResponse
func (client *Client) GetDataAgentMcpWithOptions(request *GetDataAgentMcpRequest, runtime *dara.RuntimeOptions) (_result *GetDataAgentMcpResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.McpServerId) {
		query["McpServerId"] = request.McpServerId
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDataAgentMcp"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDataAgentMcpResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an MCP Server by its ID, including the workspace, network, connection method, and running status.
//
// @param request - GetDataAgentMcpRequest
//
// @return GetDataAgentMcpResponse
func (client *Client) GetDataAgentMcp(request *GetDataAgentMcpRequest) (_result *GetDataAgentMcpResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetDataAgentMcpResponse{}
	_body, _err := client.GetDataAgentMcpWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves information about a RAM user that belongs to an Alibaba Cloud account.
//
// @param request - GetDataAgentSubAccountInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDataAgentSubAccountInfoResponse
func (client *Client) GetDataAgentSubAccountInfoWithOptions(request *GetDataAgentSubAccountInfoRequest, runtime *dara.RuntimeOptions) (_result *GetDataAgentSubAccountInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DmsUnit) {
		query["DmsUnit"] = request.DmsUnit
	}

	if !dara.IsNil(request.SubAccountId) {
		query["SubAccountId"] = request.SubAccountId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDataAgentSubAccountInfo"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDataAgentSubAccountInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves information about a RAM user that belongs to an Alibaba Cloud account.
//
// @param request - GetDataAgentSubAccountInfoRequest
//
// @return GetDataAgentSubAccountInfoResponse
func (client *Client) GetDataAgentSubAccountInfo(request *GetDataAgentSubAccountInfoRequest) (_result *GetDataAgentSubAccountInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetDataAgentSubAccountInfoResponse{}
	_body, _err := client.GetDataAgentSubAccountInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the model usage summary of DataAgent analysis tasks within a specified time range, including the number of models used, total number of calls, total tokens consumed, and peak TPM.
//
// Description:
//
// Queries the model usage summary data of DataAgent analysis tasks within a specified time range, including the number of models used, total number of model calls, total tokens consumed, and peak TPM. This data is used to analyze and monitor the model resource consumption of DataAgent analysis tasks.
//
// @param tmpReq - GetDataAgentTaskModelUsageRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDataAgentTaskModelUsageResponse
func (client *Client) GetDataAgentTaskModelUsageWithOptions(tmpReq *GetDataAgentTaskModelUsageRequest, runtime *dara.RuntimeOptions) (_result *GetDataAgentTaskModelUsageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetDataAgentTaskModelUsageShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.InstanceIds) {
		request.InstanceIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.InstanceIds, dara.String("InstanceIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.BeginTime) {
		query["BeginTime"] = request.BeginTime
	}

	if !dara.IsNil(request.DMSUnit) {
		query["DMSUnit"] = request.DMSUnit
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceIdsShrink) {
		query["InstanceIds"] = request.InstanceIdsShrink
	}

	if !dara.IsNil(request.PayLevel) {
		query["PayLevel"] = request.PayLevel
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDataAgentTaskModelUsage"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDataAgentTaskModelUsageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the model usage summary of DataAgent analysis tasks within a specified time range, including the number of models used, total number of calls, total tokens consumed, and peak TPM.
//
// Description:
//
// Queries the model usage summary data of DataAgent analysis tasks within a specified time range, including the number of models used, total number of model calls, total tokens consumed, and peak TPM. This data is used to analyze and monitor the model resource consumption of DataAgent analysis tasks.
//
// @param request - GetDataAgentTaskModelUsageRequest
//
// @return GetDataAgentTaskModelUsageResponse
func (client *Client) GetDataAgentTaskModelUsage(request *GetDataAgentTaskModelUsageRequest) (_result *GetDataAgentTaskModelUsageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetDataAgentTaskModelUsageResponse{}
	_body, _err := client.GetDataAgentTaskModelUsageWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the time-series metrics of tokens per minute (TPM) for DataAgent analytical task model usage within a specified time range, and returns the token consumption at each time point at a minute-level granularity.
//
// Description:
//
// Queries the time-series metrics of tokens per minute (TPM) for DataAgent analytical task model usage within a specified time range, and returns the number of tokens consumed in each statistical interval at a minute-level granularity to analyze the trend of model usage over time.
//
// @param tmpReq - GetDataAgentTaskModelUsageMetricsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDataAgentTaskModelUsageMetricsResponse
func (client *Client) GetDataAgentTaskModelUsageMetricsWithOptions(tmpReq *GetDataAgentTaskModelUsageMetricsRequest, runtime *dara.RuntimeOptions) (_result *GetDataAgentTaskModelUsageMetricsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &GetDataAgentTaskModelUsageMetricsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.InstanceIds) {
		request.InstanceIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.InstanceIds, dara.String("InstanceIds"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.BeginTime) {
		query["BeginTime"] = request.BeginTime
	}

	if !dara.IsNil(request.DMSUnit) {
		query["DMSUnit"] = request.DMSUnit
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceIdsShrink) {
		query["InstanceIds"] = request.InstanceIdsShrink
	}

	if !dara.IsNil(request.PayLevel) {
		query["PayLevel"] = request.PayLevel
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDataAgentTaskModelUsageMetrics"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDataAgentTaskModelUsageMetricsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the time-series metrics of tokens per minute (TPM) for DataAgent analytical task model usage within a specified time range, and returns the token consumption at each time point at a minute-level granularity.
//
// Description:
//
// Queries the time-series metrics of tokens per minute (TPM) for DataAgent analytical task model usage within a specified time range, and returns the number of tokens consumed in each statistical interval at a minute-level granularity to analyze the trend of model usage over time.
//
// @param request - GetDataAgentTaskModelUsageMetricsRequest
//
// @return GetDataAgentTaskModelUsageMetricsResponse
func (client *Client) GetDataAgentTaskModelUsageMetrics(request *GetDataAgentTaskModelUsageMetricsRequest) (_result *GetDataAgentTaskModelUsageMetricsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetDataAgentTaskModelUsageMetricsResponse{}
	_body, _err := client.GetDataAgentTaskModelUsageMetricsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Calls the GetDataAgentThemeUploadSignature operation to obtain OSS direct upload credentials for uploading a DataAgent theme file. After obtaining the credentials, use the PostObject method to upload the theme file directly to OSS. After the upload is complete, call the CreateDataAgentTheme operation with the returned ThemeId to complete theme creation.
//
// For more information, see https://www.alibabacloud.com/help/en/oss/user-guide/client-direct-transmission/.
//
// @param request - GetDataAgentThemeUploadSignatureRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDataAgentThemeUploadSignatureResponse
func (client *Client) GetDataAgentThemeUploadSignatureWithOptions(request *GetDataAgentThemeUploadSignatureRequest, runtime *dara.RuntimeOptions) (_result *GetDataAgentThemeUploadSignatureResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ThemeId) {
		query["ThemeId"] = request.ThemeId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDataAgentThemeUploadSignature"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDataAgentThemeUploadSignatureResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Calls the GetDataAgentThemeUploadSignature operation to obtain OSS direct upload credentials for uploading a DataAgent theme file. After obtaining the credentials, use the PostObject method to upload the theme file directly to OSS. After the upload is complete, call the CreateDataAgentTheme operation with the returned ThemeId to complete theme creation.
//
// For more information, see https://www.alibabacloud.com/help/en/oss/user-guide/client-direct-transmission/.
//
// @param request - GetDataAgentThemeUploadSignatureRequest
//
// @return GetDataAgentThemeUploadSignatureResponse
func (client *Client) GetDataAgentThemeUploadSignature(request *GetDataAgentThemeUploadSignatureRequest) (_result *GetDataAgentThemeUploadSignatureResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetDataAgentThemeUploadSignatureResponse{}
	_body, _err := client.GetDataAgentThemeUploadSignatureWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of a collaborative workspace.
//
// @param request - GetDataAgentWorkspaceInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDataAgentWorkspaceInfoResponse
func (client *Client) GetDataAgentWorkspaceInfoWithOptions(request *GetDataAgentWorkspaceInfoRequest, runtime *dara.RuntimeOptions) (_result *GetDataAgentWorkspaceInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DMSUnit) {
		query["DMSUnit"] = request.DMSUnit
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDataAgentWorkspaceInfo"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDataAgentWorkspaceInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a collaborative workspace.
//
// @param request - GetDataAgentWorkspaceInfoRequest
//
// @return GetDataAgentWorkspaceInfoResponse
func (client *Client) GetDataAgentWorkspaceInfo(request *GetDataAgentWorkspaceInfoRequest) (_result *GetDataAgentWorkspaceInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetDataAgentWorkspaceInfoResponse{}
	_body, _err := client.GetDataAgentWorkspaceInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the connectivity and tool list results of an MCP server based on the session ID returned when the detection was started.
//
// @param request - GetListMcpServerToolsResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetListMcpServerToolsResultResponse
func (client *Client) GetListMcpServerToolsResultWithOptions(request *GetListMcpServerToolsResultRequest, runtime *dara.RuntimeOptions) (_result *GetListMcpServerToolsResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DMSUnit) {
		query["DMSUnit"] = request.DMSUnit
	}

	if !dara.IsNil(request.McpServerUuid) {
		query["McpServerUuid"] = request.McpServerUuid
	}

	if !dara.IsNil(request.SessionId) {
		query["SessionId"] = request.SessionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetListMcpServerToolsResult"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetListMcpServerToolsResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the connectivity and tool list results of an MCP server based on the session ID returned when the detection was started.
//
// @param request - GetListMcpServerToolsResultRequest
//
// @return GetListMcpServerToolsResultResponse
func (client *Client) GetListMcpServerToolsResult(request *GetListMcpServerToolsResultRequest) (_result *GetListMcpServerToolsResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetListMcpServerToolsResultResponse{}
	_body, _err := client.GetListMcpServerToolsResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the OAuth authorization URL required for the current user to bind a Lark account. After the user completes the authorization, the system automatically binds their Lark account.
//
// @param request - GetMyAgenticNotificationChannelAuthorizeUrlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMyAgenticNotificationChannelAuthorizeUrlResponse
func (client *Client) GetMyAgenticNotificationChannelAuthorizeUrlWithOptions(request *GetMyAgenticNotificationChannelAuthorizeUrlRequest, runtime *dara.RuntimeOptions) (_result *GetMyAgenticNotificationChannelAuthorizeUrlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Channel) {
		query["Channel"] = request.Channel
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMyAgenticNotificationChannelAuthorizeUrl"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMyAgenticNotificationChannelAuthorizeUrlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the OAuth authorization URL required for the current user to bind a Lark account. After the user completes the authorization, the system automatically binds their Lark account.
//
// @param request - GetMyAgenticNotificationChannelAuthorizeUrlRequest
//
// @return GetMyAgenticNotificationChannelAuthorizeUrlResponse
func (client *Client) GetMyAgenticNotificationChannelAuthorizeUrl(request *GetMyAgenticNotificationChannelAuthorizeUrlRequest) (_result *GetMyAgenticNotificationChannelAuthorizeUrlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetMyAgenticNotificationChannelAuthorizeUrlResponse{}
	_body, _err := client.GetMyAgenticNotificationChannelAuthorizeUrlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a task to schedule and run a Notebook file.
//
// @param request - GetNotebookAndSubmitTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetNotebookAndSubmitTaskResponse
func (client *Client) GetNotebookAndSubmitTaskWithOptions(request *GetNotebookAndSubmitTaskRequest, runtime *dara.RuntimeOptions) (_result *GetNotebookAndSubmitTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Params) {
		body["Params"] = request.Params
	}

	if !dara.IsNil(request.Path) {
		body["Path"] = request.Path
	}

	if !dara.IsNil(request.Retry) {
		body["Retry"] = request.Retry
	}

	if !dara.IsNil(request.SessionId) {
		body["SessionId"] = request.SessionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetNotebookAndSubmitTask"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetNotebookAndSubmitTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a task to schedule and run a Notebook file.
//
// @param request - GetNotebookAndSubmitTaskRequest
//
// @return GetNotebookAndSubmitTaskResponse
func (client *Client) GetNotebookAndSubmitTask(request *GetNotebookAndSubmitTaskRequest) (_result *GetNotebookAndSubmitTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetNotebookAndSubmitTaskResponse{}
	_body, _err := client.GetNotebookAndSubmitTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the execution status of a Notebook task.
//
// @param request - GetNotebookTaskStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetNotebookTaskStatusResponse
func (client *Client) GetNotebookTaskStatusWithOptions(request *GetNotebookTaskStatusRequest, runtime *dara.RuntimeOptions) (_result *GetNotebookTaskStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.SessionId) {
		query["SessionId"] = request.SessionId
	}

	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetNotebookTaskStatus"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetNotebookTaskStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the execution status of a Notebook task.
//
// @param request - GetNotebookTaskStatusRequest
//
// @return GetNotebookTaskStatusResponse
func (client *Client) GetNotebookTaskStatus(request *GetNotebookTaskStatusRequest) (_result *GetNotebookTaskStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetNotebookTaskStatusResponse{}
	_body, _err := client.GetNotebookTaskStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the Ossie model of onemeta 3.0.
//
// @param request - GetOneMetaOssieModelRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetOneMetaOssieModelResponse
func (client *Client) GetOneMetaOssieModelWithOptions(request *GetOneMetaOssieModelRequest, runtime *dara.RuntimeOptions) (_result *GetOneMetaOssieModelResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DocFormat) {
		body["DocFormat"] = request.DocFormat
	}

	if !dara.IsNil(request.KnowledgeUuid) {
		body["KnowledgeUuid"] = request.KnowledgeUuid
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetOneMetaOssieModel"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetOneMetaOssieModelResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the Ossie model of onemeta 3.0.
//
// @param request - GetOneMetaOssieModelRequest
//
// @return GetOneMetaOssieModelResponse
func (client *Client) GetOneMetaOssieModel(request *GetOneMetaOssieModelRequest) (_result *GetOneMetaOssieModelResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetOneMetaOssieModelResponse{}
	_body, _err := client.GetOneMetaOssieModelWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the operation logs of the SQL window.
//
// Description:
//
// When you call this operation, the service endpoint must match the region where the instance resides. Otherwise, the complete SQL window operation logs cannot be retrieved.
//
// @param request - GetSqlConsoleOperationLogRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSqlConsoleOperationLogResponse
func (client *Client) GetSqlConsoleOperationLogWithOptions(request *GetSqlConsoleOperationLogRequest, runtime *dara.RuntimeOptions) (_result *GetSqlConsoleOperationLogResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Schema) {
		query["Schema"] = request.Schema
	}

	if !dara.IsNil(request.SqlType) {
		query["SqlType"] = request.SqlType
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.Username) {
		query["Username"] = request.Username
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSqlConsoleOperationLog"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSqlConsoleOperationLogResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the operation logs of the SQL window.
//
// Description:
//
// When you call this operation, the service endpoint must match the region where the instance resides. Otherwise, the complete SQL window operation logs cannot be retrieved.
//
// @param request - GetSqlConsoleOperationLogRequest
//
// @return GetSqlConsoleOperationLogResponse
func (client *Client) GetSqlConsoleOperationLog(request *GetSqlConsoleOperationLogRequest) (_result *GetSqlConsoleOperationLogResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSqlConsoleOperationLogResponse{}
	_body, _err := client.GetSqlConsoleOperationLogWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Reads the content of a code file in the workspace and returns the file content along with mtime (in the header).
//
// Description:
//
// Obtains the resource configuration limit information and the instance purchase status of the workspace.
//
// @param request - GetWorkspaceCodeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetWorkspaceCodeResponse
func (client *Client) GetWorkspaceCodeWithOptions(request *GetWorkspaceCodeRequest, runtime *dara.RuntimeOptions) (_result *GetWorkspaceCodeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Iac) {
		query["Iac"] = request.Iac
	}

	if !dara.IsNil(request.Path) {
		query["Path"] = request.Path
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetWorkspaceCode"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetWorkspaceCodeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Reads the content of a code file in the workspace and returns the file content along with mtime (in the header).
//
// Description:
//
// Obtains the resource configuration limit information and the instance purchase status of the workspace.
//
// @param request - GetWorkspaceCodeRequest
//
// @return GetWorkspaceCodeResponse
func (client *Client) GetWorkspaceCode(request *GetWorkspaceCodeRequest) (_result *GetWorkspaceCodeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetWorkspaceCodeResponse{}
	_body, _err := client.GetWorkspaceCodeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the deployment configuration of a workspace.
//
// Description:
//
// This operation retrieves the deployment configuration of a workspace. The configuration includes details such as repository and branch information, and directories to exclude.
//
// @param request - GetWorkspaceCodePublishSettingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetWorkspaceCodePublishSettingResponse
func (client *Client) GetWorkspaceCodePublishSettingWithOptions(request *GetWorkspaceCodePublishSettingRequest, runtime *dara.RuntimeOptions) (_result *GetWorkspaceCodePublishSettingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetWorkspaceCodePublishSetting"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetWorkspaceCodePublishSettingResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the deployment configuration of a workspace.
//
// Description:
//
// This operation retrieves the deployment configuration of a workspace. The configuration includes details such as repository and branch information, and directories to exclude.
//
// @param request - GetWorkspaceCodePublishSettingRequest
//
// @return GetWorkspaceCodePublishSettingResponse
func (client *Client) GetWorkspaceCodePublishSetting(request *GetWorkspaceCodePublishSettingRequest) (_result *GetWorkspaceCodePublishSettingResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetWorkspaceCodePublishSettingResponse{}
	_body, _err := client.GetWorkspaceCodePublishSettingWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Returns the quota for a workspace.
//
// Description:
//
// Retrieves the resource quotas and instance status for a workspace.
//
// @param request - GetWorkspaceQuotaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetWorkspaceQuotaResponse
func (client *Client) GetWorkspaceQuotaWithOptions(request *GetWorkspaceQuotaRequest, runtime *dara.RuntimeOptions) (_result *GetWorkspaceQuotaResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetWorkspaceQuota"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetWorkspaceQuotaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Returns the quota for a workspace.
//
// Description:
//
// Retrieves the resource quotas and instance status for a workspace.
//
// @param request - GetWorkspaceQuotaRequest
//
// @return GetWorkspaceQuotaResponse
func (client *Client) GetWorkspaceQuota(request *GetWorkspaceQuotaRequest) (_result *GetWorkspaceQuotaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetWorkspaceQuotaResponse{}
	_body, _err := client.GetWorkspaceQuotaWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an SQL template.
//
// @param request - ImportOneMetaOssieModelRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ImportOneMetaOssieModelResponse
func (client *Client) ImportOneMetaOssieModelWithOptions(request *ImportOneMetaOssieModelRequest, runtime *dara.RuntimeOptions) (_result *ImportOneMetaOssieModelResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CatalogUuid) {
		query["CatalogUuid"] = request.CatalogUuid
	}

	if !dara.IsNil(request.DatabaseUuid) {
		query["DatabaseUuid"] = request.DatabaseUuid
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.DocFormat) {
		query["DocFormat"] = request.DocFormat
	}

	if !dara.IsNil(request.Document) {
		query["Document"] = request.Document
	}

	if !dara.IsNil(request.Source) {
		query["Source"] = request.Source
	}

	if !dara.IsNil(request.Tag) {
		query["Tag"] = request.Tag
	}

	if !dara.IsNil(request.Title) {
		query["Title"] = request.Title
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ImportOneMetaOssieModel"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ImportOneMetaOssieModelResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an SQL template.
//
// @param request - ImportOneMetaOssieModelRequest
//
// @return ImportOneMetaOssieModelResponse
func (client *Client) ImportOneMetaOssieModel(request *ImportOneMetaOssieModelRequest) (_result *ImportOneMetaOssieModelResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ImportOneMetaOssieModelResponse{}
	_body, _err := client.ImportOneMetaOssieModelWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Installs all currently available system MCP services for a specified Data Agent workspace.
//
// @param request - InitWorkspaceSystemMcpServerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return InitWorkspaceSystemMcpServerResponse
func (client *Client) InitWorkspaceSystemMcpServerWithOptions(request *InitWorkspaceSystemMcpServerRequest, runtime *dara.RuntimeOptions) (_result *InitWorkspaceSystemMcpServerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("InitWorkspaceSystemMcpServer"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &InitWorkspaceSystemMcpServerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Installs all currently available system MCP services for a specified Data Agent workspace.
//
// @param request - InitWorkspaceSystemMcpServerRequest
//
// @return InitWorkspaceSystemMcpServerResponse
func (client *Client) InitWorkspaceSystemMcpServer(request *InitWorkspaceSystemMcpServerRequest) (_result *InitWorkspaceSystemMcpServerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &InitWorkspaceSystemMcpServerResponse{}
	_body, _err := client.InitWorkspaceSystemMcpServerWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Imports an MCP into DataAgent.
//
// Description:
//
// Imports an MCP into DataAgent.
//
// @param request - InstallDataAgentMcpRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return InstallDataAgentMcpResponse
func (client *Client) InstallDataAgentMcpWithOptions(request *InstallDataAgentMcpRequest, runtime *dara.RuntimeOptions) (_result *InstallDataAgentMcpResponse, _err error) {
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

	if !dara.IsNil(request.Endpoint) {
		query["Endpoint"] = request.Endpoint
	}

	if !dara.IsNil(request.FromJson) {
		query["FromJson"] = request.FromJson
	}

	if !dara.IsNil(request.Headers) {
		query["Headers"] = request.Headers
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.NeedUidInHeader) {
		query["NeedUidInHeader"] = request.NeedUidInHeader
	}

	if !dara.IsNil(request.NetType) {
		query["NetType"] = request.NetType
	}

	if !dara.IsNil(request.TransportType) {
		query["TransportType"] = request.TransportType
	}

	if !dara.IsNil(request.VpcId) {
		query["VpcId"] = request.VpcId
	}

	if !dara.IsNil(request.VswId) {
		query["VswId"] = request.VswId
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("InstallDataAgentMcp"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &InstallDataAgentMcpResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Imports an MCP into DataAgent.
//
// Description:
//
// Imports an MCP into DataAgent.
//
// @param request - InstallDataAgentMcpRequest
//
// @return InstallDataAgentMcpResponse
func (client *Client) InstallDataAgentMcp(request *InstallDataAgentMcpRequest) (_result *InstallDataAgentMcpResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &InstallDataAgentMcpResponse{}
	_body, _err := client.InstallDataAgentMcpWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paging query on the catalogs in Agentic DMS. You can filter the results by catalog type and name prefix.
//
// @param request - ListAgenticCatalogRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAgenticCatalogResponse
func (client *Client) ListAgenticCatalogWithOptions(request *ListAgenticCatalogRequest, runtime *dara.RuntimeOptions) (_result *ListAgenticCatalogResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CatalogType) {
		query["CatalogType"] = request.CatalogType
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.SearchKey) {
		query["SearchKey"] = request.SearchKey
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAgenticCatalog"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAgenticCatalogResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paging query on the catalogs in Agentic DMS. You can filter the results by catalog type and name prefix.
//
// @param request - ListAgenticCatalogRequest
//
// @return ListAgenticCatalogResponse
func (client *Client) ListAgenticCatalog(request *ListAgenticCatalogRequest) (_result *ListAgenticCatalogResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAgenticCatalogResponse{}
	_body, _err := client.ListAgenticCatalogWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paged query on the data sources of the current account by using paging.
//
// Description:
//
// You can filter data sources by type, status, endpoint, port, source, and connection target name. You can also perform a fuzzy search by name or endpoint. If multiple filter conditions are specified, the intersection of the conditions is used.
//
// @param request - ListAgenticDataSourcesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAgenticDataSourcesResponse
func (client *Client) ListAgenticDataSourcesWithOptions(request *ListAgenticDataSourcesRequest, runtime *dara.RuntimeOptions) (_result *ListAgenticDataSourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DbType) {
		query["DbType"] = request.DbType
	}

	if !dara.IsNil(request.Host) {
		query["Host"] = request.Host
	}

	if !dara.IsNil(request.InstanceSource) {
		query["InstanceSource"] = request.InstanceSource
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Port) {
		query["Port"] = request.Port
	}

	if !dara.IsNil(request.Schema) {
		query["Schema"] = request.Schema
	}

	if !dara.IsNil(request.SearchKey) {
		query["SearchKey"] = request.SearchKey
	}

	if !dara.IsNil(request.State) {
		query["State"] = request.State
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAgenticDataSources"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAgenticDataSourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paged query on the data sources of the current account by using paging.
//
// Description:
//
// You can filter data sources by type, status, endpoint, port, source, and connection target name. You can also perform a fuzzy search by name or endpoint. If multiple filter conditions are specified, the intersection of the conditions is used.
//
// @param request - ListAgenticDataSourcesRequest
//
// @return ListAgenticDataSourcesResponse
func (client *Client) ListAgenticDataSources(request *ListAgenticDataSourcesRequest) (_result *ListAgenticDataSourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAgenticDataSourcesResponse{}
	_body, _err := client.ListAgenticDataSourcesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paging query to list databases in a specified catalog. You can filter the results by name prefix and specify the sorting method.
//
// @param request - ListAgenticDatabaseRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAgenticDatabaseResponse
func (client *Client) ListAgenticDatabaseWithOptions(request *ListAgenticDatabaseRequest, runtime *dara.RuntimeOptions) (_result *ListAgenticDatabaseResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CatalogUuid) {
		query["CatalogUuid"] = request.CatalogUuid
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.SearchKey) {
		query["SearchKey"] = request.SearchKey
	}

	if !dara.IsNil(request.SortFieldName) {
		query["SortFieldName"] = request.SortFieldName
	}

	if !dara.IsNil(request.SortOrder) {
		query["SortOrder"] = request.SortOrder
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAgenticDatabase"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAgenticDatabaseResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paging query to list databases in a specified catalog. You can filter the results by name prefix and specify the sorting method.
//
// @param request - ListAgenticDatabaseRequest
//
// @return ListAgenticDatabaseResponse
func (client *Client) ListAgenticDatabase(request *ListAgenticDatabaseRequest) (_result *ListAgenticDatabaseResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAgenticDatabaseResponse{}
	_body, _err := client.ListAgenticDatabaseWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the SQL execution history within the current tenant and returns the results in descending order of execution start time. Only AGENT_QUERY and WORKFLOW_QUERY are included.
//
// @param request - ListAgenticGlobalSqlExecutionHistoriesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAgenticGlobalSqlExecutionHistoriesResponse
func (client *Client) ListAgenticGlobalSqlExecutionHistoriesWithOptions(request *ListAgenticGlobalSqlExecutionHistoriesRequest, runtime *dara.RuntimeOptions) (_result *ListAgenticGlobalSqlExecutionHistoriesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ActorId) {
		query["ActorId"] = request.ActorId
	}

	if !dara.IsNil(request.ActorName) {
		query["ActorName"] = request.ActorName
	}

	if !dara.IsNil(request.ActorType) {
		query["ActorType"] = request.ActorType
	}

	if !dara.IsNil(request.CatalogUuid) {
		query["CatalogUuid"] = request.CatalogUuid
	}

	if !dara.IsNil(request.DatabaseUuid) {
		query["DatabaseUuid"] = request.DatabaseUuid
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Page) {
		query["Page"] = request.Page
	}

	if !dara.IsNil(request.ProtectedObjectInvolved) {
		query["ProtectedObjectInvolved"] = request.ProtectedObjectInvolved
	}

	if !dara.IsNil(request.Scenario) {
		query["Scenario"] = request.Scenario
	}

	if !dara.IsNil(request.Size) {
		query["Size"] = request.Size
	}

	if !dara.IsNil(request.SqlKeyword) {
		query["SqlKeyword"] = request.SqlKeyword
	}

	if !dara.IsNil(request.SqlType) {
		query["SqlType"] = request.SqlType
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAgenticGlobalSqlExecutionHistories"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAgenticGlobalSqlExecutionHistoriesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the SQL execution history within the current tenant and returns the results in descending order of execution start time. Only AGENT_QUERY and WORKFLOW_QUERY are included.
//
// @param request - ListAgenticGlobalSqlExecutionHistoriesRequest
//
// @return ListAgenticGlobalSqlExecutionHistoriesResponse
func (client *Client) ListAgenticGlobalSqlExecutionHistories(request *ListAgenticGlobalSqlExecutionHistoriesRequest) (_result *ListAgenticGlobalSqlExecutionHistoriesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAgenticGlobalSqlExecutionHistoriesResponse{}
	_body, _err := client.ListAgenticGlobalSqlExecutionHistoriesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the user security policy of the current Alibaba Cloud account by using paging and returns the enabled system default security policy.
//
// Description:
//
// This operation returns the enabled system default policies and the user policies of the current Alibaba Cloud account.
//
// - System default policies are placed at the beginning of the list. Only policies in the ON (enabled) state are returned, and they are not filtered by PolicyStatus or IncludeArchived.
//
// - Page and Size are used to paginate user policies. Each call also returns up to Size enabled system default policies. Therefore, the number of entries in Data may be greater than Size, and the same system default policies may be repeatedly returned during pagination.
//
// - TotalCount is the sum of the number of all enabled system default policies and the number of user policies that meet the filter conditions.
//
// - You can use Readonly to distinguish between the two types of policies: true indicates a system default policy, and false indicates a user policy.
//
// @param request - ListAgenticSecurityPoliciesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAgenticSecurityPoliciesResponse
func (client *Client) ListAgenticSecurityPoliciesWithOptions(request *ListAgenticSecurityPoliciesRequest, runtime *dara.RuntimeOptions) (_result *ListAgenticSecurityPoliciesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IncludeArchived) {
		query["IncludeArchived"] = request.IncludeArchived
	}

	if !dara.IsNil(request.Page) {
		query["Page"] = request.Page
	}

	if !dara.IsNil(request.PolicyStatus) {
		query["PolicyStatus"] = request.PolicyStatus
	}

	if !dara.IsNil(request.Size) {
		query["Size"] = request.Size
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAgenticSecurityPolicies"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAgenticSecurityPoliciesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the user security policy of the current Alibaba Cloud account by using paging and returns the enabled system default security policy.
//
// Description:
//
// This operation returns the enabled system default policies and the user policies of the current Alibaba Cloud account.
//
// - System default policies are placed at the beginning of the list. Only policies in the ON (enabled) state are returned, and they are not filtered by PolicyStatus or IncludeArchived.
//
// - Page and Size are used to paginate user policies. Each call also returns up to Size enabled system default policies. Therefore, the number of entries in Data may be greater than Size, and the same system default policies may be repeatedly returned during pagination.
//
// - TotalCount is the sum of the number of all enabled system default policies and the number of user policies that meet the filter conditions.
//
// - You can use Readonly to distinguish between the two types of policies: true indicates a system default policy, and false indicates a user policy.
//
// @param request - ListAgenticSecurityPoliciesRequest
//
// @return ListAgenticSecurityPoliciesResponse
func (client *Client) ListAgenticSecurityPolicies(request *ListAgenticSecurityPoliciesRequest) (_result *ListAgenticSecurityPoliciesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAgenticSecurityPoliciesResponse{}
	_body, _err := client.ListAgenticSecurityPoliciesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the SQL execution history visible to the current caller, sorted in descending order by execution start time. Only includes AGENT_QUERY and WORKFLOW_QUERY.
//
// @param request - ListAgenticSqlExecutionHistoriesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAgenticSqlExecutionHistoriesResponse
func (client *Client) ListAgenticSqlExecutionHistoriesWithOptions(request *ListAgenticSqlExecutionHistoriesRequest, runtime *dara.RuntimeOptions) (_result *ListAgenticSqlExecutionHistoriesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ActorId) {
		query["ActorId"] = request.ActorId
	}

	if !dara.IsNil(request.ActorName) {
		query["ActorName"] = request.ActorName
	}

	if !dara.IsNil(request.ActorType) {
		query["ActorType"] = request.ActorType
	}

	if !dara.IsNil(request.CatalogUuid) {
		query["CatalogUuid"] = request.CatalogUuid
	}

	if !dara.IsNil(request.DatabaseUuid) {
		query["DatabaseUuid"] = request.DatabaseUuid
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Page) {
		query["Page"] = request.Page
	}

	if !dara.IsNil(request.ProtectedObjectInvolved) {
		query["ProtectedObjectInvolved"] = request.ProtectedObjectInvolved
	}

	if !dara.IsNil(request.Scenario) {
		query["Scenario"] = request.Scenario
	}

	if !dara.IsNil(request.Size) {
		query["Size"] = request.Size
	}

	if !dara.IsNil(request.SqlKeyword) {
		query["SqlKeyword"] = request.SqlKeyword
	}

	if !dara.IsNil(request.SqlType) {
		query["SqlType"] = request.SqlType
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAgenticSqlExecutionHistories"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAgenticSqlExecutionHistoriesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the SQL execution history visible to the current caller, sorted in descending order by execution start time. Only includes AGENT_QUERY and WORKFLOW_QUERY.
//
// @param request - ListAgenticSqlExecutionHistoriesRequest
//
// @return ListAgenticSqlExecutionHistoriesResponse
func (client *Client) ListAgenticSqlExecutionHistories(request *ListAgenticSqlExecutionHistoriesRequest) (_result *ListAgenticSqlExecutionHistoriesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAgenticSqlExecutionHistoriesResponse{}
	_body, _err := client.ListAgenticSqlExecutionHistoriesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the basic information and engine metadata of tables in a specified database by using paging. You can filter the results by keyword and table type, and specify the sorting method.
//
// @param request - ListAgenticTableBaseInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAgenticTableBaseInfoResponse
func (client *Client) ListAgenticTableBaseInfoWithOptions(request *ListAgenticTableBaseInfoRequest, runtime *dara.RuntimeOptions) (_result *ListAgenticTableBaseInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DatabaseUuid) {
		query["DatabaseUuid"] = request.DatabaseUuid
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.SearchKey) {
		query["SearchKey"] = request.SearchKey
	}

	if !dara.IsNil(request.SortFieldName) {
		query["SortFieldName"] = request.SortFieldName
	}

	if !dara.IsNil(request.SortOrder) {
		query["SortOrder"] = request.SortOrder
	}

	if !dara.IsNil(request.TableType) {
		query["TableType"] = request.TableType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAgenticTableBaseInfo"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAgenticTableBaseInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the basic information and engine metadata of tables in a specified database by using paging. You can filter the results by keyword and table type, and specify the sorting method.
//
// @param request - ListAgenticTableBaseInfoRequest
//
// @return ListAgenticTableBaseInfoResponse
func (client *Client) ListAgenticTableBaseInfo(request *ListAgenticTableBaseInfoRequest) (_result *ListAgenticTableBaseInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAgenticTableBaseInfoResponse{}
	_body, _err := client.ListAgenticTableBaseInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the available Airflow versions.
//
// Description:
//
// Lists the available Airflow versions.
//
// @param request - ListAirflowVersionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAirflowVersionsResponse
func (client *Client) ListAirflowVersionsWithOptions(request *ListAirflowVersionsRequest, runtime *dara.RuntimeOptions) (_result *ListAirflowVersionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAirflowVersions"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAirflowVersionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the available Airflow versions.
//
// Description:
//
// Lists the available Airflow versions.
//
// @param request - ListAirflowVersionsRequest
//
// @return ListAirflowVersionsResponse
func (client *Client) ListAirflowVersions(request *ListAirflowVersionsRequest) (_result *ListAirflowVersionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAirflowVersionsResponse{}
	_body, _err := client.ListAirflowVersionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of Airflow instances in a workspace.
//
// @param request - ListAirflowsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAirflowsResponse
func (client *Client) ListAirflowsWithOptions(request *ListAirflowsRequest, runtime *dara.RuntimeOptions) (_result *ListAirflowsResponse, _err error) {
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

	if !dara.IsNil(request.PageIndex) {
		query["PageIndex"] = request.PageIndex
	}

	if !dara.IsNil(request.Skip) {
		query["Skip"] = request.Skip
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAirflows"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAirflowsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of Airflow instances in a workspace.
//
// @param request - ListAirflowsRequest
//
// @return ListAirflowsResponse
func (client *Client) ListAirflows(request *ListAirflowsRequest) (_result *ListAirflowsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAirflowsResponse{}
	_body, _err := client.ListAirflowsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # ListCustomAgent retrieves all custom agents in personal and workspace spaces
//
// @param request - ListCustomAgentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListCustomAgentResponse
func (client *Client) ListCustomAgentWithOptions(request *ListCustomAgentRequest, runtime *dara.RuntimeOptions) (_result *ListCustomAgentResponse, _err error) {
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

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.QueryAllReleased) {
		query["QueryAllReleased"] = request.QueryAllReleased
	}

	if !dara.IsNil(request.SearchKey) {
		query["SearchKey"] = request.SearchKey
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListCustomAgent"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListCustomAgentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # ListCustomAgent retrieves all custom agents in personal and workspace spaces
//
// @param request - ListCustomAgentRequest
//
// @return ListCustomAgentResponse
func (client *Client) ListCustomAgent(request *ListCustomAgentRequest) (_result *ListCustomAgentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListCustomAgentResponse{}
	_body, _err := client.ListCustomAgentWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// ListCustomAgentMonitorSessions - Retrieves the list of monitoring sessions for custom agents.
//
// @param request - ListCustomAgentMonitorSessionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListCustomAgentMonitorSessionsResponse
func (client *Client) ListCustomAgentMonitorSessionsWithOptions(request *ListCustomAgentMonitorSessionsRequest, runtime *dara.RuntimeOptions) (_result *ListCustomAgentMonitorSessionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CustomAgentId) {
		query["CustomAgentId"] = request.CustomAgentId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.QueryType) {
		query["QueryType"] = request.QueryType
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListCustomAgentMonitorSessions"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListCustomAgentMonitorSessionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// ListCustomAgentMonitorSessions - Retrieves the list of monitoring sessions for custom agents.
//
// @param request - ListCustomAgentMonitorSessionsRequest
//
// @return ListCustomAgentMonitorSessionsResponse
func (client *Client) ListCustomAgentMonitorSessions(request *ListCustomAgentMonitorSessionsRequest) (_result *ListCustomAgentMonitorSessionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListCustomAgentMonitorSessionsResponse{}
	_body, _err := client.ListCustomAgentMonitorSessionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the accuracy test configuration items that meet the specified conditions.
//
// Description:
//
// Lists the accuracy test configuration items that meet the specified conditions.
//
// @param request - ListDataAgentAccuracyTestInstancesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDataAgentAccuracyTestInstancesResponse
func (client *Client) ListDataAgentAccuracyTestInstancesWithOptions(request *ListDataAgentAccuracyTestInstancesRequest, runtime *dara.RuntimeOptions) (_result *ListDataAgentAccuracyTestInstancesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccuracyTestInsId) {
		query["AccuracyTestInsId"] = request.AccuracyTestInsId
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

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDataAgentAccuracyTestInstances"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDataAgentAccuracyTestInstancesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the accuracy test configuration items that meet the specified conditions.
//
// Description:
//
// Lists the accuracy test configuration items that meet the specified conditions.
//
// @param request - ListDataAgentAccuracyTestInstancesRequest
//
// @return ListDataAgentAccuracyTestInstancesResponse
func (client *Client) ListDataAgentAccuracyTestInstances(request *ListDataAgentAccuracyTestInstancesRequest) (_result *ListDataAgentAccuracyTestInstancesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListDataAgentAccuracyTestInstancesResponse{}
	_body, _err := client.ListDataAgentAccuracyTestInstancesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the execution results of a self-test task.
//
// Description:
//
// Retrieves the execution results of a self-test task.
//
// @param request - ListDataAgentAccuracyTestResultsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDataAgentAccuracyTestResultsResponse
func (client *Client) ListDataAgentAccuracyTestResultsWithOptions(request *ListDataAgentAccuracyTestResultsRequest, runtime *dara.RuntimeOptions) (_result *ListDataAgentAccuracyTestResultsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccuracyTestInsId) {
		query["AccuracyTestInsId"] = request.AccuracyTestInsId
	}

	if !dara.IsNil(request.AccuracyTestResultId) {
		query["AccuracyTestResultId"] = request.AccuracyTestResultId
	}

	if !dara.IsNil(request.AccuracyTestSubtaskId) {
		query["AccuracyTestSubtaskId"] = request.AccuracyTestSubtaskId
	}

	if !dara.IsNil(request.AccuracyTestTaskId) {
		query["AccuracyTestTaskId"] = request.AccuracyTestTaskId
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

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDataAgentAccuracyTestResults"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDataAgentAccuracyTestResultsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the execution results of a self-test task.
//
// Description:
//
// Retrieves the execution results of a self-test task.
//
// @param request - ListDataAgentAccuracyTestResultsRequest
//
// @return ListDataAgentAccuracyTestResultsResponse
func (client *Client) ListDataAgentAccuracyTestResults(request *ListDataAgentAccuracyTestResultsRequest) (_result *ListDataAgentAccuracyTestResultsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListDataAgentAccuracyTestResultsResponse{}
	_body, _err := client.ListDataAgentAccuracyTestResultsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the running status of accuracy test nodes by using paging.
//
// Description:
//
// Queries the running status of self-test nodes by using paging. If AccuracyTestInsId or AccuracyTestTaskId is empty, all test nodes are queried.
//
// @param request - ListDataAgentAccuracyTestTasksRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDataAgentAccuracyTestTasksResponse
func (client *Client) ListDataAgentAccuracyTestTasksWithOptions(request *ListDataAgentAccuracyTestTasksRequest, runtime *dara.RuntimeOptions) (_result *ListDataAgentAccuracyTestTasksResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccuracyTestInsId) {
		query["AccuracyTestInsId"] = request.AccuracyTestInsId
	}

	if !dara.IsNil(request.AccuracyTestTaskId) {
		query["AccuracyTestTaskId"] = request.AccuracyTestTaskId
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

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDataAgentAccuracyTestTasks"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDataAgentAccuracyTestTasksResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the running status of accuracy test nodes by using paging.
//
// Description:
//
// Queries the running status of self-test nodes by using paging. If AccuracyTestInsId or AccuracyTestTaskId is empty, all test nodes are queried.
//
// @param request - ListDataAgentAccuracyTestTasksRequest
//
// @return ListDataAgentAccuracyTestTasksResponse
func (client *Client) ListDataAgentAccuracyTestTasks(request *ListDataAgentAccuracyTestTasksRequest) (_result *ListDataAgentAccuracyTestTasksResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListDataAgentAccuracyTestTasksResponse{}
	_body, _err := client.ListDataAgentAccuracyTestTasksWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries MCP Servers in a specified workspace by paging. You can filter results by name, ready status, and service type.
//
// @param request - ListDataAgentMcpRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDataAgentMcpResponse
func (client *Client) ListDataAgentMcpWithOptions(request *ListDataAgentMcpRequest, runtime *dara.RuntimeOptions) (_result *ListDataAgentMcpResponse, _err error) {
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

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ReadyOnly) {
		query["ReadyOnly"] = request.ReadyOnly
	}

	if !dara.IsNil(request.SearchKey) {
		query["SearchKey"] = request.SearchKey
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDataAgentMcp"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDataAgentMcpResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries MCP Servers in a specified workspace by paging. You can filter results by name, ready status, and service type.
//
// @param request - ListDataAgentMcpRequest
//
// @return ListDataAgentMcpResponse
func (client *Client) ListDataAgentMcp(request *ListDataAgentMcpRequest) (_result *ListDataAgentMcpResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListDataAgentMcpResponse{}
	_body, _err := client.ListDataAgentMcpWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the DataAgent memory list (up to 50 memories per RAM user).
//
// @param request - ListDataAgentMemoryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDataAgentMemoryResponse
func (client *Client) ListDataAgentMemoryWithOptions(request *ListDataAgentMemoryRequest, runtime *dara.RuntimeOptions) (_result *ListDataAgentMemoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ContentPattern) {
		query["ContentPattern"] = request.ContentPattern
	}

	if !dara.IsNil(request.DMSUnit) {
		query["DMSUnit"] = request.DMSUnit
	}

	if !dara.IsNil(request.FromId) {
		query["FromId"] = request.FromId
	}

	if !dara.IsNil(request.MemFrom) {
		query["MemFrom"] = request.MemFrom
	}

	if !dara.IsNil(request.Order) {
		query["Order"] = request.Order
	}

	if !dara.IsNil(request.OrderBy) {
		query["OrderBy"] = request.OrderBy
	}

	if !dara.IsNil(request.PageNum) {
		query["PageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.QueryAll) {
		query["QueryAll"] = request.QueryAll
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDataAgentMemory"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDataAgentMemoryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the DataAgent memory list (up to 50 memories per RAM user).
//
// @param request - ListDataAgentMemoryRequest
//
// @return ListDataAgentMemoryResponse
func (client *Client) ListDataAgentMemory(request *ListDataAgentMemoryRequest) (_result *ListDataAgentMemoryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListDataAgentMemoryResponse{}
	_body, _err := client.ListDataAgentMemoryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of historical Data Agent session descriptions.
//
// @param tmpReq - ListDataAgentSessionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDataAgentSessionResponse
func (client *Client) ListDataAgentSessionWithOptions(tmpReq *ListDataAgentSessionRequest, runtime *dara.RuntimeOptions) (_result *ListDataAgentSessionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListDataAgentSessionShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ExcludeSessionEntries) {
		request.ExcludeSessionEntriesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ExcludeSessionEntries, dara.String("ExcludeSessionEntries"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CreateEndTime) {
		query["CreateEndTime"] = request.CreateEndTime
	}

	if !dara.IsNil(request.CreateStartTime) {
		query["CreateStartTime"] = request.CreateStartTime
	}

	if !dara.IsNil(request.CreatorId) {
		query["CreatorId"] = request.CreatorId
	}

	if !dara.IsNil(request.CustomAgentId) {
		query["CustomAgentId"] = request.CustomAgentId
	}

	if !dara.IsNil(request.DMSUnit) {
		query["DMSUnit"] = request.DMSUnit
	}

	if !dara.IsNil(request.ExcludeSessionEntriesShrink) {
		query["ExcludeSessionEntries"] = request.ExcludeSessionEntriesShrink
	}

	if !dara.IsNil(request.IsSaved) {
		query["IsSaved"] = request.IsSaved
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

	if !dara.IsNil(request.QueryType) {
		query["QueryType"] = request.QueryType
	}

	if !dara.IsNil(request.Title) {
		query["Title"] = request.Title
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDataAgentSession"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDataAgentSessionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of historical Data Agent session descriptions.
//
// @param request - ListDataAgentSessionRequest
//
// @return ListDataAgentSessionResponse
func (client *Client) ListDataAgentSession(request *ListDataAgentSessionRequest) (_result *ListDataAgentSessionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListDataAgentSessionResponse{}
	_body, _err := client.ListDataAgentSessionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the list of DataAgent skills.
//
// @param request - ListDataAgentSkillMetaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDataAgentSkillMetaResponse
func (client *Client) ListDataAgentSkillMetaWithOptions(request *ListDataAgentSkillMetaRequest, runtime *dara.RuntimeOptions) (_result *ListDataAgentSkillMetaResponse, _err error) {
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

	if !dara.IsNil(request.SearchKey) {
		query["SearchKey"] = request.SearchKey
	}

	if !dara.IsNil(request.SkillFrom) {
		query["SkillFrom"] = request.SkillFrom
	}

	if !dara.IsNil(request.SkillId) {
		query["SkillId"] = request.SkillId
	}

	if !dara.IsNil(request.SkillName) {
		query["SkillName"] = request.SkillName
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDataAgentSkillMeta"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDataAgentSkillMetaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the list of DataAgent skills.
//
// @param request - ListDataAgentSkillMetaRequest
//
// @return ListDataAgentSkillMetaResponse
func (client *Client) ListDataAgentSkillMeta(request *ListDataAgentSkillMetaRequest) (_result *ListDataAgentSkillMetaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListDataAgentSkillMetaResponse{}
	_body, _err := client.ListDataAgentSkillMetaWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Invokes the ListDataAgentTheme operation to perform a paging query for DataAgent themes. You can filter the themes by theme stage, source, and common scenarios.
//
// @param request - ListDataAgentThemeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDataAgentThemeResponse
func (client *Client) ListDataAgentThemeWithOptions(request *ListDataAgentThemeRequest, runtime *dara.RuntimeOptions) (_result *ListDataAgentThemeResponse, _err error) {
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

	if !dara.IsNil(request.ThemeFrom) {
		query["ThemeFrom"] = request.ThemeFrom
	}

	if !dara.IsNil(request.ThemeType) {
		query["ThemeType"] = request.ThemeType
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDataAgentTheme"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDataAgentThemeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Invokes the ListDataAgentTheme operation to perform a paging query for DataAgent themes. You can filter the themes by theme stage, source, and common scenarios.
//
// @param request - ListDataAgentThemeRequest
//
// @return ListDataAgentThemeResponse
func (client *Client) ListDataAgentTheme(request *ListDataAgentThemeRequest) (_result *ListDataAgentThemeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListDataAgentThemeResponse{}
	_body, _err := client.ListDataAgentThemeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a paginated list of collaborative workspaces under the Alibaba Cloud account.
//
// @param request - ListDataAgentWorkspaceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDataAgentWorkspaceResponse
func (client *Client) ListDataAgentWorkspaceWithOptions(request *ListDataAgentWorkspaceRequest, runtime *dara.RuntimeOptions) (_result *ListDataAgentWorkspaceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Creator) {
		query["Creator"] = request.Creator
	}

	if !dara.IsNil(request.DMSUnit) {
		query["DMSUnit"] = request.DMSUnit
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Order) {
		query["Order"] = request.Order
	}

	if !dara.IsNil(request.OrderBy) {
		query["OrderBy"] = request.OrderBy
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.WorkspaceName) {
		query["WorkspaceName"] = request.WorkspaceName
	}

	if !dara.IsNil(request.WorkspaceType) {
		query["WorkspaceType"] = request.WorkspaceType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDataAgentWorkspace"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDataAgentWorkspaceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a paginated list of collaborative workspaces under the Alibaba Cloud account.
//
// @param request - ListDataAgentWorkspaceRequest
//
// @return ListDataAgentWorkspaceResponse
func (client *Client) ListDataAgentWorkspace(request *ListDataAgentWorkspaceRequest) (_result *ListDataAgentWorkspaceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListDataAgentWorkspaceResponse{}
	_body, _err := client.ListDataAgentWorkspaceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists all members in a workspace.
//
// @param request - ListDataAgentWorkspaceMemberRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDataAgentWorkspaceMemberResponse
func (client *Client) ListDataAgentWorkspaceMemberWithOptions(request *ListDataAgentWorkspaceMemberRequest, runtime *dara.RuntimeOptions) (_result *ListDataAgentWorkspaceMemberResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DMSUnit) {
		query["DMSUnit"] = request.DMSUnit
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Order) {
		query["Order"] = request.Order
	}

	if !dara.IsNil(request.OrderBy) {
		query["OrderBy"] = request.OrderBy
	}

	if !dara.IsNil(request.PageNumber) {
		query["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SearchMemberId) {
		query["SearchMemberId"] = request.SearchMemberId
	}

	if !dara.IsNil(request.SearchRoleName) {
		query["SearchRoleName"] = request.SearchRoleName
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDataAgentWorkspaceMember"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDataAgentWorkspaceMemberResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists all members in a workspace.
//
// @param request - ListDataAgentWorkspaceMemberRequest
//
// @return ListDataAgentWorkspaceMemberResponse
func (client *Client) ListDataAgentWorkspaceMember(request *ListDataAgentWorkspaceMemberRequest) (_result *ListDataAgentWorkspaceMemberResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListDataAgentWorkspaceMemberResponse{}
	_body, _err := client.ListDataAgentWorkspaceMemberWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the list of files uploaded by users in the data center. Only file types are supported. Database types are not supported.
//
// @param request - ListDataCenterDatabaseRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDataCenterDatabaseResponse
func (client *Client) ListDataCenterDatabaseWithOptions(request *ListDataCenterDatabaseRequest, runtime *dara.RuntimeOptions) (_result *ListDataCenterDatabaseResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CallFrom) {
		query["CallFrom"] = request.CallFrom
	}

	if !dara.IsNil(request.DmsUnit) {
		query["DmsUnit"] = request.DmsUnit
	}

	if !dara.IsNil(request.ImportType) {
		query["ImportType"] = request.ImportType
	}

	if !dara.IsNil(request.Language) {
		query["Language"] = request.Language
	}

	if !dara.IsNil(request.SearchKey) {
		query["SearchKey"] = request.SearchKey
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDataCenterDatabase"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDataCenterDatabaseResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the list of files uploaded by users in the data center. Only file types are supported. Database types are not supported.
//
// @param request - ListDataCenterDatabaseRequest
//
// @return ListDataCenterDatabaseResponse
func (client *Client) ListDataCenterDatabase(request *ListDataCenterDatabaseRequest) (_result *ListDataCenterDatabaseResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListDataCenterDatabaseResponse{}
	_body, _err := client.ListDataCenterDatabaseWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of user-uploaded tables from the data center, for file types only.
//
// @param request - ListDataCenterTableRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDataCenterTableResponse
func (client *Client) ListDataCenterTableWithOptions(request *ListDataCenterTableRequest, runtime *dara.RuntimeOptions) (_result *ListDataCenterTableResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CallFrom) {
		query["CallFrom"] = request.CallFrom
	}

	if !dara.IsNil(request.DatabaseName) {
		query["DatabaseName"] = request.DatabaseName
	}

	if !dara.IsNil(request.DmsUnit) {
		query["DmsUnit"] = request.DmsUnit
	}

	if !dara.IsNil(request.ImportType) {
		query["ImportType"] = request.ImportType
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

	if !dara.IsNil(request.SearchKey) {
		query["SearchKey"] = request.SearchKey
	}

	if !dara.IsNil(request.TableName) {
		query["TableName"] = request.TableName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDataCenterTable"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDataCenterTableResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of user-uploaded tables from the data center, for file types only.
//
// @param request - ListDataCenterTableRequest
//
// @return ListDataCenterTableResponse
func (client *Client) ListDataCenterTable(request *ListDataCenterTableRequest) (_result *ListDataCenterTableResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListDataCenterTableResponse{}
	_body, _err := client.ListDataCenterTableWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of chunks.
//
// @param request - ListDocumentChunksRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDocumentChunksResponse
func (client *Client) ListDocumentChunksWithOptions(request *ListDocumentChunksRequest, runtime *dara.RuntimeOptions) (_result *ListDocumentChunksResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ChunkTitlePattern) {
		body["ChunkTitlePattern"] = request.ChunkTitlePattern
	}

	if !dara.IsNil(request.DocumentName) {
		body["DocumentName"] = request.DocumentName
	}

	if !dara.IsNil(request.KbUuid) {
		body["KbUuid"] = request.KbUuid
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.SortFieldName) {
		body["SortFieldName"] = request.SortFieldName
	}

	if !dara.IsNil(request.SortOrder) {
		body["SortOrder"] = request.SortOrder
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDocumentChunks"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDocumentChunksResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of chunks.
//
// @param request - ListDocumentChunksRequest
//
// @return ListDocumentChunksResponse
func (client *Client) ListDocumentChunks(request *ListDocumentChunksRequest) (_result *ListDocumentChunksResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListDocumentChunksResponse{}
	_body, _err := client.ListDocumentChunksWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the documents in a knowledge base.
//
// @param request - ListDocumentsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDocumentsResponse
func (client *Client) ListDocumentsWithOptions(request *ListDocumentsRequest, runtime *dara.RuntimeOptions) (_result *ListDocumentsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Filters) {
		body["Filters"] = request.Filters
	}

	if !dara.IsNil(request.KbUuid) {
		body["KbUuid"] = request.KbUuid
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NamePattern) {
		body["NamePattern"] = request.NamePattern
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.SortFieldName) {
		body["SortFieldName"] = request.SortFieldName
	}

	if !dara.IsNil(request.SortOrder) {
		body["SortOrder"] = request.SortOrder
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDocuments"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDocumentsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the documents in a knowledge base.
//
// @param request - ListDocumentsRequest
//
// @return ListDocumentsResponse
func (client *Client) ListDocuments(request *ListDocumentsRequest) (_result *ListDocumentsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListDocumentsResponse{}
	_body, _err := client.ListDocumentsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # ListFileUpload
//
// @param request - ListFileUploadRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListFileUploadResponse
func (client *Client) ListFileUploadWithOptions(request *ListFileUploadRequest, runtime *dara.RuntimeOptions) (_result *ListFileUploadResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CallFrom) {
		query["CallFrom"] = request.CallFrom
	}

	if !dara.IsNil(request.DmsUnit) {
		query["DmsUnit"] = request.DmsUnit
	}

	if !dara.IsNil(request.DownloadLinkExpire) {
		query["DownloadLinkExpire"] = request.DownloadLinkExpire
	}

	if !dara.IsNil(request.FileCategory) {
		query["FileCategory"] = request.FileCategory
	}

	if !dara.IsNil(request.FileFrom) {
		query["FileFrom"] = request.FileFrom
	}

	if !dara.IsNil(request.FileId) {
		query["FileId"] = request.FileId
	}

	if !dara.IsNil(request.SessionId) {
		query["SessionId"] = request.SessionId
	}

	if !dara.IsNil(request.SortColumn) {
		query["SortColumn"] = request.SortColumn
	}

	if !dara.IsNil(request.SortDirection) {
		query["SortDirection"] = request.SortDirection
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListFileUpload"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListFileUploadResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # ListFileUpload
//
// @param request - ListFileUploadRequest
//
// @return ListFileUploadResponse
func (client *Client) ListFileUpload(request *ListFileUploadRequest) (_result *ListFileUploadResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListFileUploadResponse{}
	_body, _err := client.ListFileUploadWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Returns a paginated list of knowledge bases.
//
// @param request - ListKnowledgeBasesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListKnowledgeBasesResponse
func (client *Client) ListKnowledgeBasesWithOptions(request *ListKnowledgeBasesRequest, runtime *dara.RuntimeOptions) (_result *ListKnowledgeBasesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Filters) {
		body["Filters"] = request.Filters
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NamePattern) {
		body["NamePattern"] = request.NamePattern
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.SortFieldName) {
		body["SortFieldName"] = request.SortFieldName
	}

	if !dara.IsNil(request.SortOrder) {
		body["SortOrder"] = request.SortOrder
	}

	if !dara.IsNil(request.Tag) {
		body["Tag"] = request.Tag
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListKnowledgeBases"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListKnowledgeBasesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Returns a paginated list of knowledge bases.
//
// @param request - ListKnowledgeBasesRequest
//
// @return ListKnowledgeBasesResponse
func (client *Client) ListKnowledgeBases(request *ListKnowledgeBasesRequest) (_result *ListKnowledgeBasesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListKnowledgeBasesResponse{}
	_body, _err := client.ListKnowledgeBasesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the personal notification channel configurations of the current user in the current tenant, including channel status and bound identity information.
//
// @param request - ListMyAgenticNotificationChannelConfigsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListMyAgenticNotificationChannelConfigsResponse
func (client *Client) ListMyAgenticNotificationChannelConfigsWithOptions(request *ListMyAgenticNotificationChannelConfigsRequest, runtime *dara.RuntimeOptions) (_result *ListMyAgenticNotificationChannelConfigsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Channel) {
		query["Channel"] = request.Channel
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
		Action:      dara.String("ListMyAgenticNotificationChannelConfigs"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListMyAgenticNotificationChannelConfigsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the personal notification channel configurations of the current user in the current tenant, including channel status and bound identity information.
//
// @param request - ListMyAgenticNotificationChannelConfigsRequest
//
// @return ListMyAgenticNotificationChannelConfigsResponse
func (client *Client) ListMyAgenticNotificationChannelConfigs(request *ListMyAgenticNotificationChannelConfigsRequest) (_result *ListMyAgenticNotificationChannelConfigsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListMyAgenticNotificationChannelConfigsResponse{}
	_body, _err := client.ListMyAgenticNotificationChannelConfigsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of OSSIE models.
//
// @param request - ListOneMetaOssieModelsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListOneMetaOssieModelsResponse
func (client *Client) ListOneMetaOssieModelsWithOptions(request *ListOneMetaOssieModelsRequest, runtime *dara.RuntimeOptions) (_result *ListOneMetaOssieModelsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CatalogUuid) {
		query["CatalogUuid"] = request.CatalogUuid
	}

	if !dara.IsNil(request.DatabaseUuid) {
		query["DatabaseUuid"] = request.DatabaseUuid
	}

	if !dara.IsNil(request.EnableVectorSearch) {
		query["EnableVectorSearch"] = request.EnableVectorSearch
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Query) {
		query["Query"] = request.Query
	}

	if !dara.IsNil(request.Tag) {
		query["Tag"] = request.Tag
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListOneMetaOssieModels"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListOneMetaOssieModelsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of OSSIE models.
//
// @param request - ListOneMetaOssieModelsRequest
//
// @return ListOneMetaOssieModelsResponse
func (client *Client) ListOneMetaOssieModels(request *ListOneMetaOssieModelsRequest) (_result *ListOneMetaOssieModelsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListOneMetaOssieModelsResponse{}
	_body, _err := client.ListOneMetaOssieModelsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves SQL templates.
//
// @param request - ListOneMetaSqlTemplatesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListOneMetaSqlTemplatesResponse
func (client *Client) ListOneMetaSqlTemplatesWithOptions(request *ListOneMetaSqlTemplatesRequest, runtime *dara.RuntimeOptions) (_result *ListOneMetaSqlTemplatesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CatalogUuid) {
		query["CatalogUuid"] = request.CatalogUuid
	}

	if !dara.IsNil(request.DatabaseUuid) {
		query["DatabaseUuid"] = request.DatabaseUuid
	}

	if !dara.IsNil(request.EnableVectorSearch) {
		query["EnableVectorSearch"] = request.EnableVectorSearch
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Query) {
		query["Query"] = request.Query
	}

	if !dara.IsNil(request.Tag) {
		query["Tag"] = request.Tag
	}

	if !dara.IsNil(request.Uuids) {
		query["Uuids"] = request.Uuids
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListOneMetaSqlTemplates"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListOneMetaSqlTemplatesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves SQL templates.
//
// @param request - ListOneMetaSqlTemplatesRequest
//
// @return ListOneMetaSqlTemplatesResponse
func (client *Client) ListOneMetaSqlTemplates(request *ListOneMetaSqlTemplatesRequest) (_result *ListOneMetaSqlTemplatesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListOneMetaSqlTemplatesResponse{}
	_body, _err := client.ListOneMetaSqlTemplatesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists code files and directories at a specified path in a workspace.
//
// Description:
//
// This operation lists the code files and directories at a specified path in a workspace.
//
// @param request - ListWorkspaceCodeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListWorkspaceCodeResponse
func (client *Client) ListWorkspaceCodeWithOptions(request *ListWorkspaceCodeRequest, runtime *dara.RuntimeOptions) (_result *ListWorkspaceCodeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Path) {
		query["Path"] = request.Path
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListWorkspaceCode"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListWorkspaceCodeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists code files and directories at a specified path in a workspace.
//
// Description:
//
// This operation lists the code files and directories at a specified path in a workspace.
//
// @param request - ListWorkspaceCodeRequest
//
// @return ListWorkspaceCodeResponse
func (client *Client) ListWorkspaceCode(request *ListWorkspaceCodeRequest) (_result *ListWorkspaceCodeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListWorkspaceCodeResponse{}
	_body, _err := client.ListWorkspaceCodeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies a custom agent in a personal space or workspace.
//
// @param tmpReq - ModifyCustomAgentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyCustomAgentResponse
func (client *Client) ModifyCustomAgentWithOptions(tmpReq *ModifyCustomAgentRequest, runtime *dara.RuntimeOptions) (_result *ModifyCustomAgentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ModifyCustomAgentShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CallbackConfig) {
		request.CallbackConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CallbackConfig, dara.String("CallbackConfig"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.ExecutionConfig) {
		request.ExecutionConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ExecutionConfig, dara.String("ExecutionConfig"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.KnowledgeConfigList) {
		request.KnowledgeConfigListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.KnowledgeConfigList, dara.String("KnowledgeConfigList"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.KnowledgeSemanticConfigList) {
		request.KnowledgeSemanticConfigListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.KnowledgeSemanticConfigList, dara.String("KnowledgeSemanticConfigList"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.OntologyConfigList) {
		request.OntologyConfigListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.OntologyConfigList, dara.String("OntologyConfigList"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.RecommendQuestionList) {
		request.RecommendQuestionListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.RecommendQuestionList, dara.String("RecommendQuestionList"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.ScheduleTaskConfig) {
		request.ScheduleTaskConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ScheduleTaskConfig, dara.String("ScheduleTaskConfig"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.UserSpecifiedSkillList) {
		request.UserSpecifiedSkillListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UserSpecifiedSkillList, dara.String("UserSpecifiedSkillList"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.CallbackConfigShrink) {
		query["CallbackConfig"] = request.CallbackConfigShrink
	}

	if !dara.IsNil(request.CustomAgentId) {
		query["CustomAgentId"] = request.CustomAgentId
	}

	if !dara.IsNil(request.DMSUnit) {
		query["DMSUnit"] = request.DMSUnit
	}

	if !dara.IsNil(request.DataJson) {
		query["DataJson"] = request.DataJson
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.ExecutionConfigShrink) {
		query["ExecutionConfig"] = request.ExecutionConfigShrink
	}

	if !dara.IsNil(request.Instruction) {
		query["Instruction"] = request.Instruction
	}

	if !dara.IsNil(request.Knowledge) {
		query["Knowledge"] = request.Knowledge
	}

	if !dara.IsNil(request.KnowledgeConfigListShrink) {
		query["KnowledgeConfigList"] = request.KnowledgeConfigListShrink
	}

	if !dara.IsNil(request.KnowledgeSemanticConfigListShrink) {
		query["KnowledgeSemanticConfigList"] = request.KnowledgeSemanticConfigListShrink
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.OntologyConfigListShrink) {
		query["OntologyConfigList"] = request.OntologyConfigListShrink
	}

	if !dara.IsNil(request.RecommendQuestionListShrink) {
		query["RecommendQuestionList"] = request.RecommendQuestionListShrink
	}

	if !dara.IsNil(request.RelatedSessionId) {
		query["RelatedSessionId"] = request.RelatedSessionId
	}

	if !dara.IsNil(request.ScheduleTaskConfigShrink) {
		query["ScheduleTaskConfig"] = request.ScheduleTaskConfigShrink
	}

	if !dara.IsNil(request.TextReportConfig) {
		query["TextReportConfig"] = request.TextReportConfig
	}

	if !dara.IsNil(request.UserSpecifiedSkillListShrink) {
		query["UserSpecifiedSkillList"] = request.UserSpecifiedSkillListShrink
	}

	if !dara.IsNil(request.WebReportConfig) {
		query["WebReportConfig"] = request.WebReportConfig
	}

	if !dara.IsNil(request.WebReportTheme) {
		query["WebReportTheme"] = request.WebReportTheme
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyCustomAgent"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyCustomAgentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies a custom agent in a personal space or workspace.
//
// @param request - ModifyCustomAgentRequest
//
// @return ModifyCustomAgentResponse
func (client *Client) ModifyCustomAgent(request *ModifyCustomAgentRequest) (_result *ModifyCustomAgentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyCustomAgentResponse{}
	_body, _err := client.ModifyCustomAgentWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the configuration of an MCP server.
//
// Description:
//
// Modifies the configuration of an MCP server.
//
// @param request - ModifyDataAgentMcpRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDataAgentMcpResponse
func (client *Client) ModifyDataAgentMcpWithOptions(request *ModifyDataAgentMcpRequest, runtime *dara.RuntimeOptions) (_result *ModifyDataAgentMcpResponse, _err error) {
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

	if !dara.IsNil(request.Enable) {
		query["Enable"] = request.Enable
	}

	if !dara.IsNil(request.Endpoint) {
		query["Endpoint"] = request.Endpoint
	}

	if !dara.IsNil(request.Headers) {
		query["Headers"] = request.Headers
	}

	if !dara.IsNil(request.McpServerId) {
		query["McpServerId"] = request.McpServerId
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.NeedUidInHeader) {
		query["NeedUidInHeader"] = request.NeedUidInHeader
	}

	if !dara.IsNil(request.TransportType) {
		query["TransportType"] = request.TransportType
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyDataAgentMcp"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyDataAgentMcpResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the configuration of an MCP server.
//
// Description:
//
// Modifies the configuration of an MCP server.
//
// @param request - ModifyDataAgentMcpRequest
//
// @return ModifyDataAgentMcpResponse
func (client *Client) ModifyDataAgentMcp(request *ModifyDataAgentMcpRequest) (_result *ModifyDataAgentMcpResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyDataAgentMcpResponse{}
	_body, _err := client.ModifyDataAgentMcpWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the display name and description of a DataAgent theme. A null parameter value indicates that the corresponding field is not modified, and an empty string clears the field.
//
// @param request - ModifyDataAgentThemeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDataAgentThemeResponse
func (client *Client) ModifyDataAgentThemeWithOptions(request *ModifyDataAgentThemeRequest, runtime *dara.RuntimeOptions) (_result *ModifyDataAgentThemeResponse, _err error) {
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

	if !dara.IsNil(request.ThemeId) {
		query["ThemeId"] = request.ThemeId
	}

	if !dara.IsNil(request.ThemeName) {
		query["ThemeName"] = request.ThemeName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyDataAgentTheme"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyDataAgentThemeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the display name and description of a DataAgent theme. A null parameter value indicates that the corresponding field is not modified, and an empty string clears the field.
//
// @param request - ModifyDataAgentThemeRequest
//
// @return ModifyDataAgentThemeResponse
func (client *Client) ModifyDataAgentTheme(request *ModifyDataAgentThemeRequest) (_result *ModifyDataAgentThemeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyDataAgentThemeResponse{}
	_body, _err := client.ModifyDataAgentThemeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Operate custom agents in personal spaces and workspaces.
//
// @param request - OperateCustomAgentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return OperateCustomAgentResponse
func (client *Client) OperateCustomAgentWithOptions(request *OperateCustomAgentRequest, runtime *dara.RuntimeOptions) (_result *OperateCustomAgentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CustomAgentId) {
		query["CustomAgentId"] = request.CustomAgentId
	}

	if !dara.IsNil(request.OperateType) {
		query["OperateType"] = request.OperateType
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("OperateCustomAgent"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &OperateCustomAgentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Operate custom agents in personal spaces and workspaces.
//
// @param request - OperateCustomAgentRequest
//
// @return OperateCustomAgentResponse
func (client *Client) OperateCustomAgent(request *OperateCustomAgentRequest) (_result *OperateCustomAgentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &OperateCustomAgentResponse{}
	_body, _err := client.OperateCustomAgentWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # Redeploy an Airflow instance
//
// Description:
//
// Redeploys an Airflow instance.
//
// @param request - RedeployAirflowRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RedeployAirflowResponse
func (client *Client) RedeployAirflowWithOptions(request *RedeployAirflowRequest, runtime *dara.RuntimeOptions) (_result *RedeployAirflowResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AirflowId) {
		query["AirflowId"] = request.AirflowId
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RedeployAirflow"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RedeployAirflowResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # Redeploy an Airflow instance
//
// Description:
//
// Redeploys an Airflow instance.
//
// @param request - RedeployAirflowRequest
//
// @return RedeployAirflowResponse
func (client *Client) RedeployAirflow(request *RedeployAirflowRequest) (_result *RedeployAirflowResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RedeployAirflowResponse{}
	_body, _err := client.RedeployAirflowWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Removes a user from a workspace.
//
// @param request - RemoveUserToDataAgentWorkspaceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveUserToDataAgentWorkspaceResponse
func (client *Client) RemoveUserToDataAgentWorkspaceWithOptions(request *RemoveUserToDataAgentWorkspaceRequest, runtime *dara.RuntimeOptions) (_result *RemoveUserToDataAgentWorkspaceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DMSUnit) {
		query["DMSUnit"] = request.DMSUnit
	}

	if !dara.IsNil(request.MemberId) {
		query["MemberId"] = request.MemberId
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RemoveUserToDataAgentWorkspace"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RemoveUserToDataAgentWorkspaceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Removes a user from a workspace.
//
// @param request - RemoveUserToDataAgentWorkspaceRequest
//
// @return RemoveUserToDataAgentWorkspaceResponse
func (client *Client) RemoveUserToDataAgentWorkspace(request *RemoveUserToDataAgentWorkspaceRequest) (_result *RemoveUserToDataAgentWorkspaceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RemoveUserToDataAgentWorkspaceResponse{}
	_body, _err := client.RemoveUserToDataAgentWorkspaceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Resets the Access Token of a specified data gateway. The associated Agent and name are retained, and only the plaintext Access Token is regenerated. The old Access Token becomes invalid immediately. The new plaintext Access Token is returned only once in this response. Store it securely right away. Only the creator of the Access Token can reset it, and only Access Tokens issued by the console (source=console) can be reset.
//
// @param request - ResetAgenticApiKeyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ResetAgenticApiKeyResponse
func (client *Client) ResetAgenticApiKeyWithOptions(request *ResetAgenticApiKeyRequest, runtime *dara.RuntimeOptions) (_result *ResetAgenticApiKeyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ExpireAfterSeconds) {
		query["ExpireAfterSeconds"] = request.ExpireAfterSeconds
	}

	if !dara.IsNil(request.Id) {
		query["Id"] = request.Id
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ResetAgenticApiKey"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ResetAgenticApiKeyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Resets the Access Token of a specified data gateway. The associated Agent and name are retained, and only the plaintext Access Token is regenerated. The old Access Token becomes invalid immediately. The new plaintext Access Token is returned only once in this response. Store it securely right away. Only the creator of the Access Token can reset it, and only Access Tokens issued by the console (source=console) can be reset.
//
// @param request - ResetAgenticApiKeyRequest
//
// @return ResetAgenticApiKeyResponse
func (client *Client) ResetAgenticApiKey(request *ResetAgenticApiKeyRequest) (_result *ResetAgenticApiKeyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ResetAgenticApiKeyResponse{}
	_body, _err := client.ResetAgenticApiKeyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// # Query a knowledge base
//
// @param request - RetrieveKnowledgeBaseRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RetrieveKnowledgeBaseResponse
func (client *Client) RetrieveKnowledgeBaseWithOptions(request *RetrieveKnowledgeBaseRequest, runtime *dara.RuntimeOptions) (_result *RetrieveKnowledgeBaseResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Filter) {
		body["Filter"] = request.Filter
	}

	if !dara.IsNil(request.HybridSearch) {
		body["HybridSearch"] = request.HybridSearch
	}

	if !dara.IsNil(request.HybridSearchArgs) {
		body["HybridSearchArgs"] = request.HybridSearchArgs
	}

	if !dara.IsNil(request.IncludeMetadataFields) {
		body["IncludeMetadataFields"] = request.IncludeMetadataFields
	}

	if !dara.IsNil(request.IncludeVector) {
		body["IncludeVector"] = request.IncludeVector
	}

	if !dara.IsNil(request.KbUuid) {
		body["KbUuid"] = request.KbUuid
	}

	if !dara.IsNil(request.Metrics) {
		body["Metrics"] = request.Metrics
	}

	if !dara.IsNil(request.Offset) {
		body["Offset"] = request.Offset
	}

	if !dara.IsNil(request.OrderBy) {
		body["OrderBy"] = request.OrderBy
	}

	if !dara.IsNil(request.Query) {
		body["Query"] = request.Query
	}

	if !dara.IsNil(request.RecallWindow) {
		body["RecallWindow"] = request.RecallWindow
	}

	if !dara.IsNil(request.RerankFactor) {
		body["RerankFactor"] = request.RerankFactor
	}

	if !dara.IsNil(request.TopK) {
		body["TopK"] = request.TopK
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RetrieveKnowledgeBase"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RetrieveKnowledgeBaseResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// # Query a knowledge base
//
// @param request - RetrieveKnowledgeBaseRequest
//
// @return RetrieveKnowledgeBaseResponse
func (client *Client) RetrieveKnowledgeBase(request *RetrieveKnowledgeBaseRequest) (_result *RetrieveKnowledgeBaseResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RetrieveKnowledgeBaseResponse{}
	_body, _err := client.RetrieveKnowledgeBaseWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Saves workspace code. If the file does not exist, a new file is automatically created.
//
// Description:
//
// Publishes workspace code.
//
// @param request - SaveWorkspaceCodeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SaveWorkspaceCodeResponse
func (client *Client) SaveWorkspaceCodeWithOptions(request *SaveWorkspaceCodeRequest, runtime *dara.RuntimeOptions) (_result *SaveWorkspaceCodeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Content) {
		body["Content"] = request.Content
	}

	if !dara.IsNil(request.Force) {
		body["Force"] = request.Force
	}

	if !dara.IsNil(request.Iac) {
		body["Iac"] = request.Iac
	}

	if !dara.IsNil(request.Mtime) {
		body["Mtime"] = request.Mtime
	}

	if !dara.IsNil(request.Path) {
		body["Path"] = request.Path
	}

	if !dara.IsNil(request.Repo) {
		body["Repo"] = request.Repo
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SaveWorkspaceCode"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SaveWorkspaceCodeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Saves workspace code. If the file does not exist, a new file is automatically created.
//
// Description:
//
// Publishes workspace code.
//
// @param request - SaveWorkspaceCodeRequest
//
// @return SaveWorkspaceCodeResponse
func (client *Client) SaveWorkspaceCode(request *SaveWorkspaceCodeRequest) (_result *SaveWorkspaceCodeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SaveWorkspaceCodeResponse{}
	_body, _err := client.SaveWorkspaceCodeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Searches for catalogs in Agentic DMS by keyword, catalog type, database type, or a list of catalog UUIDs, and returns paginated results.
//
// @param request - SearchAgenticCatalogRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SearchAgenticCatalogResponse
func (client *Client) SearchAgenticCatalogWithOptions(request *SearchAgenticCatalogRequest, runtime *dara.RuntimeOptions) (_result *SearchAgenticCatalogResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CatalogType) {
		query["CatalogType"] = request.CatalogType
	}

	if !dara.IsNil(request.CatalogUuids) {
		query["CatalogUuids"] = request.CatalogUuids
	}

	if !dara.IsNil(request.DbType) {
		query["DbType"] = request.DbType
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.SearchKey) {
		query["SearchKey"] = request.SearchKey
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SearchAgenticCatalog"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SearchAgenticCatalogResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Searches for catalogs in Agentic DMS by keyword, catalog type, database type, or a list of catalog UUIDs, and returns paginated results.
//
// @param request - SearchAgenticCatalogRequest
//
// @return SearchAgenticCatalogResponse
func (client *Client) SearchAgenticCatalog(request *SearchAgenticCatalogRequest) (_result *SearchAgenticCatalogResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SearchAgenticCatalogResponse{}
	_body, _err := client.SearchAgenticCatalogWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Searches for databases across catalogs by keyword. You can filter the results by the associated catalog, database type, and environment type. The results are paginated.
//
// @param request - SearchAgenticDatabaseRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SearchAgenticDatabaseResponse
func (client *Client) SearchAgenticDatabaseWithOptions(request *SearchAgenticDatabaseRequest, runtime *dara.RuntimeOptions) (_result *SearchAgenticDatabaseResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CatalogUuid) {
		query["CatalogUuid"] = request.CatalogUuid
	}

	if !dara.IsNil(request.DbType) {
		query["DbType"] = request.DbType
	}

	if !dara.IsNil(request.EnvType) {
		query["EnvType"] = request.EnvType
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.SearchKey) {
		query["SearchKey"] = request.SearchKey
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SearchAgenticDatabase"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SearchAgenticDatabaseResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Searches for databases across catalogs by keyword. You can filter the results by the associated catalog, database type, and environment type. The results are paginated.
//
// @param request - SearchAgenticDatabaseRequest
//
// @return SearchAgenticDatabaseResponse
func (client *Client) SearchAgenticDatabase(request *SearchAgenticDatabaseRequest) (_result *SearchAgenticDatabaseResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SearchAgenticDatabaseResponse{}
	_body, _err := client.SearchAgenticDatabaseWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sends a user message to a specified session or cancels the session.
//
// Description:
//
// ## Request description
//
// - The default value of message_type is primary. Set this parameter to additional or cancel when you need to append information or cancel the session.
//
// - The reply_to field specifies the agent message to which this message responds. The default value is 0.
//
// - The question field is required when message_type is set to additional.
//
// - You can use quoted_message to quote previous messages from the user.
//
// @param tmpReq - SendChatMessageRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SendChatMessageResponse
func (client *Client) SendChatMessageWithOptions(tmpReq *SendChatMessageRequest, runtime *dara.RuntimeOptions) (_result *SendChatMessageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &SendChatMessageShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.DataSource) {
		request.DataSourceShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DataSource, dara.String("DataSource"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.DataSources) {
		request.DataSourcesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DataSources, dara.String("DataSources"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.SessionConfig) {
		request.SessionConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SessionConfig, dara.String("SessionConfig"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.TaskConfig) {
		request.TaskConfigShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TaskConfig, dara.String("TaskConfig"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AgentId) {
		query["AgentId"] = request.AgentId
	}

	if !dara.IsNil(request.DMSUnit) {
		query["DMSUnit"] = request.DMSUnit
	}

	if !dara.IsNil(request.DataSourceShrink) {
		query["DataSource"] = request.DataSourceShrink
	}

	if !dara.IsNil(request.DataSourcesShrink) {
		query["DataSources"] = request.DataSourcesShrink
	}

	if !dara.IsNil(request.Message) {
		query["Message"] = request.Message
	}

	if !dara.IsNil(request.MessageType) {
		query["MessageType"] = request.MessageType
	}

	if !dara.IsNil(request.ParentSessionId) {
		query["ParentSessionId"] = request.ParentSessionId
	}

	if !dara.IsNil(request.Question) {
		query["Question"] = request.Question
	}

	if !dara.IsNil(request.QuotedMessage) {
		query["QuotedMessage"] = request.QuotedMessage
	}

	if !dara.IsNil(request.ReplyTo) {
		query["ReplyTo"] = request.ReplyTo
	}

	if !dara.IsNil(request.SessionConfigShrink) {
		query["SessionConfig"] = request.SessionConfigShrink
	}

	if !dara.IsNil(request.SessionId) {
		query["SessionId"] = request.SessionId
	}

	if !dara.IsNil(request.TaskConfigShrink) {
		query["TaskConfig"] = request.TaskConfigShrink
	}

	if !dara.IsNil(request.UserOssBucket) {
		query["UserOssBucket"] = request.UserOssBucket
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SendChatMessage"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SendChatMessageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sends a user message to a specified session or cancels the session.
//
// Description:
//
// ## Request description
//
// - The default value of message_type is primary. Set this parameter to additional or cancel when you need to append information or cancel the session.
//
// - The reply_to field specifies the agent message to which this message responds. The default value is 0.
//
// - The question field is required when message_type is set to additional.
//
// - You can use quoted_message to quote previous messages from the user.
//
// @param request - SendChatMessageRequest
//
// @return SendChatMessageResponse
func (client *Client) SendChatMessage(request *SendChatMessageRequest) (_result *SendChatMessageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SendChatMessageResponse{}
	_body, _err := client.SendChatMessageWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sets the code deployment configuration for a workspace. This is an asynchronous operation that returns a key. Use this key to query the operation\\"s status by calling the WorkspaceActionStatus operation.
//
// Description:
//
// Sets the default code deployment configuration for a workspace. This configuration includes the Git repository branch and the directories to exclude from deployment.
//
// @param request - SetWorkspaceCodePublishSettingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetWorkspaceCodePublishSettingResponse
func (client *Client) SetWorkspaceCodePublishSettingWithOptions(request *SetWorkspaceCodePublishSettingRequest, runtime *dara.RuntimeOptions) (_result *SetWorkspaceCodePublishSettingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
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
		Action:      dara.String("SetWorkspaceCodePublishSetting"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetWorkspaceCodePublishSettingResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sets the code deployment configuration for a workspace. This is an asynchronous operation that returns a key. Use this key to query the operation\\"s status by calling the WorkspaceActionStatus operation.
//
// Description:
//
// Sets the default code deployment configuration for a workspace. This configuration includes the Git repository branch and the directories to exclude from deployment.
//
// @param request - SetWorkspaceCodePublishSettingRequest
//
// @return SetWorkspaceCodePublishSettingResponse
func (client *Client) SetWorkspaceCodePublishSetting(request *SetWorkspaceCodePublishSettingRequest) (_result *SetWorkspaceCodePublishSettingResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetWorkspaceCodePublishSettingResponse{}
	_body, _err := client.SetWorkspaceCodePublishSettingWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Sets the workspace quota.
//
// Description:
//
// Sets the workspace quota.
//
// @param request - SetWorkspaceQuotaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetWorkspaceQuotaResponse
func (client *Client) SetWorkspaceQuotaWithOptions(request *SetWorkspaceQuotaRequest, runtime *dara.RuntimeOptions) (_result *SetWorkspaceQuotaResponse, _err error) {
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

	if !dara.IsNil(request.CuQuota) {
		query["CuQuota"] = request.CuQuota
	}

	if !dara.IsNil(request.Region) {
		query["Region"] = request.Region
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetWorkspaceQuota"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetWorkspaceQuotaResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sets the workspace quota.
//
// Description:
//
// Sets the workspace quota.
//
// @param request - SetWorkspaceQuotaRequest
//
// @return SetWorkspaceQuotaResponse
func (client *Client) SetWorkspaceQuota(request *SetWorkspaceQuotaRequest) (_result *SetWorkspaceQuotaResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetWorkspaceQuotaResponse{}
	_body, _err := client.SetWorkspaceQuotaWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Initiates an accuracy self-test task.
//
// Description:
//
// Initiates an accuracy self-test task.
//
// @param request - StartDataAgentAccuracyTestTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StartDataAgentAccuracyTestTaskResponse
func (client *Client) StartDataAgentAccuracyTestTaskWithOptions(request *StartDataAgentAccuracyTestTaskRequest, runtime *dara.RuntimeOptions) (_result *StartDataAgentAccuracyTestTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccuracyTestInsId) {
		query["AccuracyTestInsId"] = request.AccuracyTestInsId
	}

	if !dara.IsNil(request.CsvFile) {
		query["CsvFile"] = request.CsvFile
	}

	if !dara.IsNil(request.DmsUnit) {
		query["DmsUnit"] = request.DmsUnit
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StartDataAgentAccuracyTestTask"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &StartDataAgentAccuracyTestTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Initiates an accuracy self-test task.
//
// Description:
//
// Initiates an accuracy self-test task.
//
// @param request - StartDataAgentAccuracyTestTaskRequest
//
// @return StartDataAgentAccuracyTestTaskResponse
func (client *Client) StartDataAgentAccuracyTestTask(request *StartDataAgentAccuracyTestTaskRequest) (_result *StartDataAgentAccuracyTestTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &StartDataAgentAccuracyTestTaskResponse{}
	_body, _err := client.StartDataAgentAccuracyTestTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Asynchronously starts MCP Server connectivity and tool list detection. The first call prompts you to wait one minute for resource provisioning. Subsequent calls return a temporary Session ID for polling the result.
//
// @param request - StartListMcpServerToolsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StartListMcpServerToolsResponse
func (client *Client) StartListMcpServerToolsWithOptions(request *StartListMcpServerToolsRequest, runtime *dara.RuntimeOptions) (_result *StartListMcpServerToolsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DMSUnit) {
		query["DMSUnit"] = request.DMSUnit
	}

	if !dara.IsNil(request.Language) {
		query["Language"] = request.Language
	}

	if !dara.IsNil(request.McpServerUuid) {
		query["McpServerUuid"] = request.McpServerUuid
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StartListMcpServerTools"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &StartListMcpServerToolsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Asynchronously starts MCP Server connectivity and tool list detection. The first call prompts you to wait one minute for resource provisioning. Subsequent calls return a temporary Session ID for polling the result.
//
// @param request - StartListMcpServerToolsRequest
//
// @return StartListMcpServerToolsResponse
func (client *Client) StartListMcpServerTools(request *StartListMcpServerToolsRequest) (_result *StartListMcpServerToolsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &StartListMcpServerToolsResponse{}
	_body, _err := client.StartListMcpServerToolsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Stops an accuracy self-test task.
//
// Description:
//
// Stops an accuracy self-test task.
//
// @param request - StopDataAgentAccuracyTestTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StopDataAgentAccuracyTestTaskResponse
func (client *Client) StopDataAgentAccuracyTestTaskWithOptions(request *StopDataAgentAccuracyTestTaskRequest, runtime *dara.RuntimeOptions) (_result *StopDataAgentAccuracyTestTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccuracyTestTaskId) {
		query["AccuracyTestTaskId"] = request.AccuracyTestTaskId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StopDataAgentAccuracyTestTask"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &StopDataAgentAccuracyTestTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Stops an accuracy self-test task.
//
// Description:
//
// Stops an accuracy self-test task.
//
// @param request - StopDataAgentAccuracyTestTaskRequest
//
// @return StopDataAgentAccuracyTestTaskResponse
func (client *Client) StopDataAgentAccuracyTestTask(request *StopDataAgentAccuracyTestTaskRequest) (_result *StopDataAgentAccuracyTestTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &StopDataAgentAccuracyTestTaskResponse{}
	_body, _err := client.StopDataAgentAccuracyTestTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Tests whether the network and authentication information of a data source are available.
//
// Description:
//
// Validates only the connection information passed in the current request without creating or modifying a data source. When testing an existing data source, you can pass DataSourceUuid to reuse the saved password.
//
// @param request - TestAgenticDataSourceConnectionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return TestAgenticDataSourceConnectionResponse
func (client *Client) TestAgenticDataSourceConnectionWithOptions(request *TestAgenticDataSourceConnectionRequest, runtime *dara.RuntimeOptions) (_result *TestAgenticDataSourceConnectionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AdbSparkResourceGroup) {
		query["AdbSparkResourceGroup"] = request.AdbSparkResourceGroup
	}

	if !dara.IsNil(request.Alias) {
		query["Alias"] = request.Alias
	}

	if !dara.IsNil(request.AuthAccount) {
		query["AuthAccount"] = request.AuthAccount
	}

	if !dara.IsNil(request.AuthPassword) {
		query["AuthPassword"] = request.AuthPassword
	}

	if !dara.IsNil(request.AuthType) {
		query["AuthType"] = request.AuthType
	}

	if !dara.IsNil(request.CatalogName) {
		query["CatalogName"] = request.CatalogName
	}

	if !dara.IsNil(request.DataSourceUuid) {
		query["DataSourceUuid"] = request.DataSourceUuid
	}

	if !dara.IsNil(request.DbType) {
		query["DbType"] = request.DbType
	}

	if !dara.IsNil(request.EnvType) {
		query["EnvType"] = request.EnvType
	}

	if !dara.IsNil(request.Host) {
		query["Host"] = request.Host
	}

	if !dara.IsNil(request.InstanceResourceId) {
		query["InstanceResourceId"] = request.InstanceResourceId
	}

	if !dara.IsNil(request.InstanceSource) {
		query["InstanceSource"] = request.InstanceSource
	}

	if !dara.IsNil(request.KmsSecret) {
		query["KmsSecret"] = request.KmsSecret
	}

	if !dara.IsNil(request.Port) {
		query["Port"] = request.Port
	}

	if !dara.IsNil(request.RoleArn) {
		query["RoleArn"] = request.RoleArn
	}

	if !dara.IsNil(request.Schema) {
		query["Schema"] = request.Schema
	}

	if !dara.IsNil(request.SnowflakeRole) {
		query["SnowflakeRole"] = request.SnowflakeRole
	}

	if !dara.IsNil(request.SnowflakeWarehouse) {
		query["SnowflakeWarehouse"] = request.SnowflakeWarehouse
	}

	if !dara.IsNil(request.SyncAlias) {
		query["SyncAlias"] = request.SyncAlias
	}

	if !dara.IsNil(request.UseSsl) {
		query["UseSsl"] = request.UseSsl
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
		Action:      dara.String("TestAgenticDataSourceConnection"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &TestAgenticDataSourceConnectionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Tests whether the network and authentication information of a data source are available.
//
// Description:
//
// Validates only the connection information passed in the current request without creating or modifying a data source. When testing an existing data source, you can pass DataSourceUuid to reuse the saved password.
//
// @param request - TestAgenticDataSourceConnectionRequest
//
// @return TestAgenticDataSourceConnectionResponse
func (client *Client) TestAgenticDataSourceConnection(request *TestAgenticDataSourceConnectionRequest) (_result *TestAgenticDataSourceConnectionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &TestAgenticDataSourceConnectionResponse{}
	_body, _err := client.TestAgenticDataSourceConnectionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the connection, authentication, or display information of an existing data source.
//
// Description:
//
// Only the parameters passed in the current request are modified. Unpassed parameters remain unchanged. The data source type cannot be modified.
//
// @param request - UpdateAgenticDataSourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAgenticDataSourceResponse
func (client *Client) UpdateAgenticDataSourceWithOptions(request *UpdateAgenticDataSourceRequest, runtime *dara.RuntimeOptions) (_result *UpdateAgenticDataSourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AdbSparkResourceGroup) {
		query["AdbSparkResourceGroup"] = request.AdbSparkResourceGroup
	}

	if !dara.IsNil(request.Alias) {
		query["Alias"] = request.Alias
	}

	if !dara.IsNil(request.AuthAccount) {
		query["AuthAccount"] = request.AuthAccount
	}

	if !dara.IsNil(request.AuthPassword) {
		query["AuthPassword"] = request.AuthPassword
	}

	if !dara.IsNil(request.AuthType) {
		query["AuthType"] = request.AuthType
	}

	if !dara.IsNil(request.CatalogName) {
		query["CatalogName"] = request.CatalogName
	}

	if !dara.IsNil(request.CreateMode) {
		query["CreateMode"] = request.CreateMode
	}

	if !dara.IsNil(request.DataSourceUuid) {
		query["DataSourceUuid"] = request.DataSourceUuid
	}

	if !dara.IsNil(request.DbType) {
		query["DbType"] = request.DbType
	}

	if !dara.IsNil(request.EnvType) {
		query["EnvType"] = request.EnvType
	}

	if !dara.IsNil(request.Host) {
		query["Host"] = request.Host
	}

	if !dara.IsNil(request.InstanceResourceId) {
		query["InstanceResourceId"] = request.InstanceResourceId
	}

	if !dara.IsNil(request.KmsSecret) {
		query["KmsSecret"] = request.KmsSecret
	}

	if !dara.IsNil(request.PolicyId) {
		query["PolicyId"] = request.PolicyId
	}

	if !dara.IsNil(request.Port) {
		query["Port"] = request.Port
	}

	if !dara.IsNil(request.RoleArn) {
		query["RoleArn"] = request.RoleArn
	}

	if !dara.IsNil(request.Schema) {
		query["Schema"] = request.Schema
	}

	if !dara.IsNil(request.SnowflakeRole) {
		query["SnowflakeRole"] = request.SnowflakeRole
	}

	if !dara.IsNil(request.SnowflakeWarehouse) {
		query["SnowflakeWarehouse"] = request.SnowflakeWarehouse
	}

	if !dara.IsNil(request.SyncAlias) {
		query["SyncAlias"] = request.SyncAlias
	}

	if !dara.IsNil(request.UseSsl) {
		query["UseSsl"] = request.UseSsl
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
		Action:      dara.String("UpdateAgenticDataSource"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAgenticDataSourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the connection, authentication, or display information of an existing data source.
//
// Description:
//
// Only the parameters passed in the current request are modified. Unpassed parameters remain unchanged. The data source type cannot be modified.
//
// @param request - UpdateAgenticDataSourceRequest
//
// @return UpdateAgenticDataSourceResponse
func (client *Client) UpdateAgenticDataSource(request *UpdateAgenticDataSourceRequest) (_result *UpdateAgenticDataSourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateAgenticDataSourceResponse{}
	_body, _err := client.UpdateAgenticDataSourceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the information of an Airflow instance.
//
// Description:
//
// Creates an Airflow instance in a workspace.
//
// @param tmpReq - UpdateAirflowRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAirflowResponse
func (client *Client) UpdateAirflowWithOptions(tmpReq *UpdateAirflowRequest, runtime *dara.RuntimeOptions) (_result *UpdateAirflowResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateAirflowShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.DataMountInfoList) {
		request.DataMountInfoListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DataMountInfoList, dara.String("DataMountInfoList"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AirflowId) {
		query["AirflowId"] = request.AirflowId
	}

	if !dara.IsNil(request.AirflowName) {
		query["AirflowName"] = request.AirflowName
	}

	if !dara.IsNil(request.AppSpec) {
		query["AppSpec"] = request.AppSpec
	}

	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DagsDir) {
		query["DagsDir"] = request.DagsDir
	}

	if !dara.IsNil(request.DataMountInfoListShrink) {
		query["DataMountInfoList"] = request.DataMountInfoListShrink
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.EnableLineage) {
		query["EnableLineage"] = request.EnableLineage
	}

	if !dara.IsNil(request.EnableServerless) {
		query["EnableServerless"] = request.EnableServerless
	}

	if !dara.IsNil(request.GracefulShutdownTimeout) {
		query["GracefulShutdownTimeout"] = request.GracefulShutdownTimeout
	}

	if !dara.IsNil(request.LineageReplicas) {
		query["LineageReplicas"] = request.LineageReplicas
	}

	if !dara.IsNil(request.LineageSpec) {
		query["LineageSpec"] = request.LineageSpec
	}

	if !dara.IsNil(request.PluginsDir) {
		query["PluginsDir"] = request.PluginsDir
	}

	if !dara.IsNil(request.RequirementFile) {
		query["RequirementFile"] = request.RequirementFile
	}

	if !dara.IsNil(request.StartupFile) {
		query["StartupFile"] = request.StartupFile
	}

	if !dara.IsNil(request.WorkerServerlessReplicas) {
		query["WorkerServerlessReplicas"] = request.WorkerServerlessReplicas
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateAirflow"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAirflowResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the information of an Airflow instance.
//
// Description:
//
// Creates an Airflow instance in a workspace.
//
// @param request - UpdateAirflowRequest
//
// @return UpdateAirflowResponse
func (client *Client) UpdateAirflow(request *UpdateAirflowRequest) (_result *UpdateAirflowResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateAirflowResponse{}
	_body, _err := client.UpdateAirflowWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the content of an accuracy test item.
//
// Description:
//
// Updates an accuracy test item.
//
// @param request - UpdateDataAgentAccuracyTestRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDataAgentAccuracyTestResponse
func (client *Client) UpdateDataAgentAccuracyTestWithOptions(request *UpdateDataAgentAccuracyTestRequest, runtime *dara.RuntimeOptions) (_result *UpdateDataAgentAccuracyTestResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccuracyTestInsId) {
		query["AccuracyTestInsId"] = request.AccuracyTestInsId
	}

	if !dara.IsNil(request.CustomerAgentId) {
		query["CustomerAgentId"] = request.CustomerAgentId
	}

	if !dara.IsNil(request.Dataset) {
		query["Dataset"] = request.Dataset
	}

	if !dara.IsNil(request.Datasource) {
		query["Datasource"] = request.Datasource
	}

	if !dara.IsNil(request.Desc) {
		query["Desc"] = request.Desc
	}

	if !dara.IsNil(request.DmsUnit) {
		query["DmsUnit"] = request.DmsUnit
	}

	if !dara.IsNil(request.EvaluationPrompt) {
		query["EvaluationPrompt"] = request.EvaluationPrompt
	}

	if !dara.IsNil(request.FileId) {
		query["FileId"] = request.FileId
	}

	if !dara.IsNil(request.MaxConcurrent) {
		query["MaxConcurrent"] = request.MaxConcurrent
	}

	if !dara.IsNil(request.Mode) {
		query["Mode"] = request.Mode
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.NeedDelete) {
		query["NeedDelete"] = request.NeedDelete
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDataAgentAccuracyTest"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDataAgentAccuracyTestResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the content of an accuracy test item.
//
// Description:
//
// Updates an accuracy test item.
//
// @param request - UpdateDataAgentAccuracyTestRequest
//
// @return UpdateDataAgentAccuracyTestResponse
func (client *Client) UpdateDataAgentAccuracyTest(request *UpdateDataAgentAccuracyTestRequest) (_result *UpdateDataAgentAccuracyTestResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateDataAgentAccuracyTestResponse{}
	_body, _err := client.UpdateDataAgentAccuracyTestWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the memory of a DataAgent.
//
// @param request - UpdateDataAgentMemoryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDataAgentMemoryResponse
func (client *Client) UpdateDataAgentMemoryWithOptions(request *UpdateDataAgentMemoryRequest, runtime *dara.RuntimeOptions) (_result *UpdateDataAgentMemoryResponse, _err error) {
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

	if !dara.IsNil(request.DMSUnit) {
		query["DMSUnit"] = request.DMSUnit
	}

	if !dara.IsNil(request.FromId) {
		query["FromId"] = request.FromId
	}

	if !dara.IsNil(request.MemFrom) {
		query["MemFrom"] = request.MemFrom
	}

	if !dara.IsNil(request.Uuid) {
		query["Uuid"] = request.Uuid
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDataAgentMemory"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDataAgentMemoryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the memory of a DataAgent.
//
// @param request - UpdateDataAgentMemoryRequest
//
// @return UpdateDataAgentMemoryResponse
func (client *Client) UpdateDataAgentMemory(request *UpdateDataAgentMemoryRequest) (_result *UpdateDataAgentMemoryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateDataAgentMemoryResponse{}
	_body, _err := client.UpdateDataAgentMemoryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the information of a workspace.
//
// @param request - UpdateDataAgentSpaceInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDataAgentSpaceInfoResponse
func (client *Client) UpdateDataAgentSpaceInfoWithOptions(request *UpdateDataAgentSpaceInfoRequest, runtime *dara.RuntimeOptions) (_result *UpdateDataAgentSpaceInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Config) {
		query["Config"] = request.Config
	}

	if !dara.IsNil(request.DMSUnit) {
		query["DMSUnit"] = request.DMSUnit
	}

	if !dara.IsNil(request.IsSessionShareEnabled) {
		query["IsSessionShareEnabled"] = request.IsSessionShareEnabled
	}

	if !dara.IsNil(request.WorkspaceDesc) {
		query["WorkspaceDesc"] = request.WorkspaceDesc
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	if !dara.IsNil(request.WorkspaceName) {
		query["WorkspaceName"] = request.WorkspaceName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDataAgentSpaceInfo"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDataAgentSpaceInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the information of a workspace.
//
// @param request - UpdateDataAgentSpaceInfoRequest
//
// @return UpdateDataAgentSpaceInfoResponse
func (client *Client) UpdateDataAgentSpaceInfo(request *UpdateDataAgentSpaceInfoRequest) (_result *UpdateDataAgentSpaceInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateDataAgentSpaceInfoResponse{}
	_body, _err := client.UpdateDataAgentSpaceInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Changes the role of a workspace member.
//
// @param request - UpdateDataAgentWorkspaceMemberRoleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDataAgentWorkspaceMemberRoleResponse
func (client *Client) UpdateDataAgentWorkspaceMemberRoleWithOptions(request *UpdateDataAgentWorkspaceMemberRoleRequest, runtime *dara.RuntimeOptions) (_result *UpdateDataAgentWorkspaceMemberRoleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DMSUnit) {
		query["DMSUnit"] = request.DMSUnit
	}

	if !dara.IsNil(request.MemberId) {
		query["MemberId"] = request.MemberId
	}

	if !dara.IsNil(request.RoleName) {
		query["RoleName"] = request.RoleName
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDataAgentWorkspaceMemberRole"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDataAgentWorkspaceMemberRoleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Changes the role of a workspace member.
//
// @param request - UpdateDataAgentWorkspaceMemberRoleRequest
//
// @return UpdateDataAgentWorkspaceMemberRoleResponse
func (client *Client) UpdateDataAgentWorkspaceMemberRole(request *UpdateDataAgentWorkspaceMemberRoleRequest) (_result *UpdateDataAgentWorkspaceMemberRoleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateDataAgentWorkspaceMemberRoleResponse{}
	_body, _err := client.UpdateDataAgentWorkspaceMemberRoleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the description of a document.
//
// @param request - UpdateDocumentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDocumentResponse
func (client *Client) UpdateDocumentWithOptions(request *UpdateDocumentRequest, runtime *dara.RuntimeOptions) (_result *UpdateDocumentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DocumentName) {
		body["DocumentName"] = request.DocumentName
	}

	if !dara.IsNil(request.KbUuid) {
		body["KbUuid"] = request.KbUuid
	}

	if !dara.IsNil(request.NewDescription) {
		body["NewDescription"] = request.NewDescription
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDocument"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDocumentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the description of a document.
//
// @param request - UpdateDocumentRequest
//
// @return UpdateDocumentResponse
func (client *Client) UpdateDocument(request *UpdateDocumentRequest) (_result *UpdateDocumentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateDocumentResponse{}
	_body, _err := client.UpdateDocumentWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a knowledge base.
//
// @param request - UpdateKnowledgeBaseRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateKnowledgeBaseResponse
func (client *Client) UpdateKnowledgeBaseWithOptions(request *UpdateKnowledgeBaseRequest, runtime *dara.RuntimeOptions) (_result *UpdateKnowledgeBaseResponse, _err error) {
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

	if !dara.IsNil(request.KbUuid) {
		query["KbUuid"] = request.KbUuid
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateKnowledgeBase"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateKnowledgeBaseResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a knowledge base.
//
// @param request - UpdateKnowledgeBaseRequest
//
// @return UpdateKnowledgeBaseResponse
func (client *Client) UpdateKnowledgeBase(request *UpdateKnowledgeBaseRequest) (_result *UpdateKnowledgeBaseResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateKnowledgeBaseResponse{}
	_body, _err := client.UpdateKnowledgeBaseWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the notification channel switch or Lark account binding information for the current user.
//
// @param request - UpdateMyAgenticNotificationChannelConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateMyAgenticNotificationChannelConfigResponse
func (client *Client) UpdateMyAgenticNotificationChannelConfigWithOptions(request *UpdateMyAgenticNotificationChannelConfigRequest, runtime *dara.RuntimeOptions) (_result *UpdateMyAgenticNotificationChannelConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Channel) {
		body["Channel"] = request.Channel
	}

	if !dara.IsNil(request.Config) {
		body["Config"] = request.Config
	}

	if !dara.IsNil(request.Enabled) {
		body["Enabled"] = request.Enabled
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateMyAgenticNotificationChannelConfig"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateMyAgenticNotificationChannelConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the notification channel switch or Lark account binding information for the current user.
//
// @param request - UpdateMyAgenticNotificationChannelConfigRequest
//
// @return UpdateMyAgenticNotificationChannelConfigResponse
func (client *Client) UpdateMyAgenticNotificationChannelConfig(request *UpdateMyAgenticNotificationChannelConfigRequest) (_result *UpdateMyAgenticNotificationChannelConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateMyAgenticNotificationChannelConfigResponse{}
	_body, _err := client.UpdateMyAgenticNotificationChannelConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates an SQL template.
//
// @param request - UpdateOneMetaOssieModelRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateOneMetaOssieModelResponse
func (client *Client) UpdateOneMetaOssieModelWithOptions(request *UpdateOneMetaOssieModelRequest, runtime *dara.RuntimeOptions) (_result *UpdateOneMetaOssieModelResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CatalogUuid) {
		query["CatalogUuid"] = request.CatalogUuid
	}

	if !dara.IsNil(request.DatabaseUuid) {
		query["DatabaseUuid"] = request.DatabaseUuid
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.DocFormat) {
		query["DocFormat"] = request.DocFormat
	}

	if !dara.IsNil(request.Document) {
		query["Document"] = request.Document
	}

	if !dara.IsNil(request.KnowledgeUuid) {
		query["KnowledgeUuid"] = request.KnowledgeUuid
	}

	if !dara.IsNil(request.Tag) {
		query["Tag"] = request.Tag
	}

	if !dara.IsNil(request.Title) {
		query["Title"] = request.Title
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateOneMetaOssieModel"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateOneMetaOssieModelResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates an SQL template.
//
// @param request - UpdateOneMetaOssieModelRequest
//
// @return UpdateOneMetaOssieModelResponse
func (client *Client) UpdateOneMetaOssieModel(request *UpdateOneMetaOssieModelRequest) (_result *UpdateOneMetaOssieModelResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateOneMetaOssieModelResponse{}
	_body, _err := client.UpdateOneMetaOssieModelWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates an SQL template.
//
// @param request - UpdateOneMetaSqlTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateOneMetaSqlTemplateResponse
func (client *Client) UpdateOneMetaSqlTemplateWithOptions(request *UpdateOneMetaSqlTemplateRequest, runtime *dara.RuntimeOptions) (_result *UpdateOneMetaSqlTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CatalogUuid) {
		query["CatalogUuid"] = request.CatalogUuid
	}

	if !dara.IsNil(request.DatabaseUuid) {
		query["DatabaseUuid"] = request.DatabaseUuid
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.Expr) {
		query["Expr"] = request.Expr
	}

	if !dara.IsNil(request.KnowledgeUuid) {
		query["KnowledgeUuid"] = request.KnowledgeUuid
	}

	if !dara.IsNil(request.SqlParams) {
		query["SqlParams"] = request.SqlParams
	}

	if !dara.IsNil(request.Tag) {
		query["Tag"] = request.Tag
	}

	if !dara.IsNil(request.Title) {
		query["Title"] = request.Title
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateOneMetaSqlTemplate"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateOneMetaSqlTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates an SQL template.
//
// @param request - UpdateOneMetaSqlTemplateRequest
//
// @return UpdateOneMetaSqlTemplateResponse
func (client *Client) UpdateOneMetaSqlTemplate(request *UpdateOneMetaSqlTemplateRequest) (_result *UpdateOneMetaSqlTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateOneMetaSqlTemplateResponse{}
	_body, _err := client.UpdateOneMetaSqlTemplateWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Uploads a document to a knowledge base.
//
// @param tmpReq - UploadDocumentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UploadDocumentResponse
func (client *Client) UploadDocumentWithOptions(tmpReq *UploadDocumentRequest, runtime *dara.RuntimeOptions) (_result *UploadDocumentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UploadDocumentShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Separators) {
		request.SeparatorsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Separators, dara.String("Separators"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ChunkOverlap) {
		body["ChunkOverlap"] = request.ChunkOverlap
	}

	if !dara.IsNil(request.ChunkSize) {
		body["ChunkSize"] = request.ChunkSize
	}

	if !dara.IsNil(request.Description) {
		body["Description"] = request.Description
	}

	if !dara.IsNil(request.DocumentLoaderName) {
		body["DocumentLoaderName"] = request.DocumentLoaderName
	}

	if !dara.IsNil(request.FileName) {
		body["FileName"] = request.FileName
	}

	if !dara.IsNil(request.KbUuid) {
		body["KbUuid"] = request.KbUuid
	}

	if !dara.IsNil(request.Location) {
		body["Location"] = request.Location
	}

	if !dara.IsNil(request.SeparatorsShrink) {
		body["Separators"] = request.SeparatorsShrink
	}

	if !dara.IsNil(request.SplitterModel) {
		body["SplitterModel"] = request.SplitterModel
	}

	if !dara.IsNil(request.TextSplitterName) {
		body["TextSplitterName"] = request.TextSplitterName
	}

	if !dara.IsNil(request.VlEnhance) {
		body["VlEnhance"] = request.VlEnhance
	}

	if !dara.IsNil(request.ZhTitleEnhance) {
		body["ZhTitleEnhance"] = request.ZhTitleEnhance
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UploadDocument"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UploadDocumentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Uploads a document to a knowledge base.
//
// @param request - UploadDocumentRequest
//
// @return UploadDocumentResponse
func (client *Client) UploadDocument(request *UploadDocumentRequest) (_result *UploadDocumentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UploadDocumentResponse{}
	_body, _err := client.UploadDocumentWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Upserts document chunks into a knowledge base.
//
// @param request - UpsertDocumentChunksRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpsertDocumentChunksResponse
func (client *Client) UpsertDocumentChunksWithOptions(request *UpsertDocumentChunksRequest, runtime *dara.RuntimeOptions) (_result *UpsertDocumentChunksResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Chunks) {
		body["Chunks"] = request.Chunks
	}

	if !dara.IsNil(request.DocumentName) {
		body["DocumentName"] = request.DocumentName
	}

	if !dara.IsNil(request.KbUuid) {
		body["KbUuid"] = request.KbUuid
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpsertDocumentChunks"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpsertDocumentChunksResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Upserts document chunks into a knowledge base.
//
// @param request - UpsertDocumentChunksRequest
//
// @return UpsertDocumentChunksResponse
func (client *Client) UpsertDocumentChunks(request *UpsertDocumentChunksRequest) (_result *UpsertDocumentChunksResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpsertDocumentChunksResponse{}
	_body, _err := client.UpsertDocumentChunksWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the log of an asynchronous task in a workspace.
//
// Description:
//
// Pass the `key` to view the execution log of the corresponding asynchronous task. Use this API for troubleshooting.
//
// @param request - WorkspaceActionLogRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return WorkspaceActionLogResponse
func (client *Client) WorkspaceActionLogWithOptions(request *WorkspaceActionLogRequest, runtime *dara.RuntimeOptions) (_result *WorkspaceActionLogResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Key) {
		query["Key"] = request.Key
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("WorkspaceActionLog"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &WorkspaceActionLogResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the log of an asynchronous task in a workspace.
//
// Description:
//
// Pass the `key` to view the execution log of the corresponding asynchronous task. Use this API for troubleshooting.
//
// @param request - WorkspaceActionLogRequest
//
// @return WorkspaceActionLogResponse
func (client *Client) WorkspaceActionLog(request *WorkspaceActionLogRequest) (_result *WorkspaceActionLogResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &WorkspaceActionLogResponse{}
	_body, _err := client.WorkspaceActionLogWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the status of an asynchronous task in a workspace. Operations such as a deployment return a key. Call this operation with the key to retrieve the task\\"s status.
//
// Description:
//
// Provide the key returned by an asynchronous action, such as a deployment, to retrieve the task\\"s status.
//
// @param request - WorkspaceActionStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return WorkspaceActionStatusResponse
func (client *Client) WorkspaceActionStatusWithOptions(request *WorkspaceActionStatusRequest, runtime *dara.RuntimeOptions) (_result *WorkspaceActionStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Key) {
		query["Key"] = request.Key
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("WorkspaceActionStatus"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &WorkspaceActionStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the status of an asynchronous task in a workspace. Operations such as a deployment return a key. Call this operation with the key to retrieve the task\\"s status.
//
// Description:
//
// Provide the key returned by an asynchronous action, such as a deployment, to retrieve the task\\"s status.
//
// @param request - WorkspaceActionStatusRequest
//
// @return WorkspaceActionStatusResponse
func (client *Client) WorkspaceActionStatus(request *WorkspaceActionStatusRequest) (_result *WorkspaceActionStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &WorkspaceActionStatusResponse{}
	_body, _err := client.WorkspaceActionStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// This asynchronous API returns a key. Use this key to query the WorkspaceActionStatus API for the code deployment status.
//
// Description:
//
// Deploys the code in a workspace.
//
// @param request - WorkspaceCodePublishRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return WorkspaceCodePublishResponse
func (client *Client) WorkspaceCodePublishWithOptions(request *WorkspaceCodePublishRequest, runtime *dara.RuntimeOptions) (_result *WorkspaceCodePublishResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.WorkspaceId) {
		query["WorkspaceId"] = request.WorkspaceId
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
		Action:      dara.String("WorkspaceCodePublish"),
		Version:     dara.String("2025-04-14"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &WorkspaceCodePublishResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// This asynchronous API returns a key. Use this key to query the WorkspaceActionStatus API for the code deployment status.
//
// Description:
//
// Deploys the code in a workspace.
//
// @param request - WorkspaceCodePublishRequest
//
// @return WorkspaceCodePublishResponse
func (client *Client) WorkspaceCodePublish(request *WorkspaceCodePublishRequest) (_result *WorkspaceCodePublishResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &WorkspaceCodePublishResponse{}
	_body, _err := client.WorkspaceCodePublishWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) getChatContentWithSSE_opYieldFunc(_yield chan *GetChatContentResponse, _yieldErr chan error, request *GetChatContentRequest, runtime *dara.RuntimeOptions) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err := request.Validate()
		if _err != nil {
			_yieldErr <- _err
			return
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AgentId) {
		query["AgentId"] = request.AgentId
	}

	if !dara.IsNil(request.Checkpoint) {
		query["Checkpoint"] = request.Checkpoint
	}

	if !dara.IsNil(request.DMSUnit) {
		query["DMSUnit"] = request.DMSUnit
	}

	if !dara.IsNil(request.SessionId) {
		query["SessionId"] = request.SessionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetChatContent"),
		Version:     dara.String("2025-04-14"),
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
