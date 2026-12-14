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
	client.ProductId = dara.String("STAROps")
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
	client.Endpoint, _err = client.GetEndpoint(dara.String("starops"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// Creates an artifact upload credential.
//
// Description:
//
// Obtains the link required to upload content. This operation is applicable to large files.
//
// @param request - CreateArtifactUploadTokenRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateArtifactUploadTokenResponse
func (client *Client) CreateArtifactUploadTokenWithOptions(name *string, request *CreateArtifactUploadTokenRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateArtifactUploadTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ArtifactPath) {
		query["artifactPath"] = request.ArtifactPath
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateArtifactUploadToken"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/artifacts/uploadToken"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateArtifactUploadTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an artifact upload credential.
//
// Description:
//
// Obtains the link required to upload content. This operation is applicable to large files.
//
// @param request - CreateArtifactUploadTokenRequest
//
// @return CreateArtifactUploadTokenResponse
func (client *Client) CreateArtifactUploadToken(name *string, request *CreateArtifactUploadTokenRequest) (_result *CreateArtifactUploadTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateArtifactUploadTokenResponse{}
	_body, _err := client.CreateArtifactUploadTokenWithOptions(name, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a conversation.
//
// Description:
//
// Initiates a conversation.
//
// @param request - CreateChatRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateChatResponse
func (client *Client) CreateChatWithSSE(request *CreateChatRequest, headers map[string]*string, runtime *dara.RuntimeOptions, _yield chan *CreateChatResponse, _yieldErr chan error) {
	defer close(_yield)
	client.createChatWithSSE_opYieldFunc(_yield, _yieldErr, request, headers, runtime)
	return
}

// Summary:
//
// Creates a conversation.
//
// Description:
//
// Initiates a conversation.
//
// @param request - CreateChatRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateChatResponse
func (client *Client) CreateChatWithOptions(request *CreateChatRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateChatResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Action) {
		body["action"] = request.Action
	}

	if !dara.IsNil(request.DigitalEmployeeName) {
		body["digitalEmployeeName"] = request.DigitalEmployeeName
	}

	if !dara.IsNil(request.Messages) {
		body["messages"] = request.Messages
	}

	if !dara.IsNil(request.ThreadId) {
		body["threadId"] = request.ThreadId
	}

	if !dara.IsNil(request.Variables) {
		body["variables"] = request.Variables
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateChat"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/chat"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateChatResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a conversation.
//
// Description:
//
// Initiates a conversation.
//
// @param request - CreateChatRequest
//
// @return CreateChatResponse
func (client *Client) CreateChat(request *CreateChatRequest) (_result *CreateChatResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateChatResponse{}
	_body, _err := client.CreateChatWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a digital employee.
//
// Description:
//
// Creates a digital employee.
//
// @param request - CreateDigitalEmployeeRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDigitalEmployeeResponse
func (client *Client) CreateDigitalEmployeeWithOptions(request *CreateDigitalEmployeeRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateDigitalEmployeeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Attributes) {
		body["attributes"] = request.Attributes
	}

	if !dara.IsNil(request.Channel) {
		body["channel"] = request.Channel
	}

	if !dara.IsNil(request.DefaultRule) {
		body["defaultRule"] = request.DefaultRule
	}

	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DisplayName) {
		body["displayName"] = request.DisplayName
	}

	if !dara.IsNil(request.Knowledges) {
		body["knowledges"] = request.Knowledges
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.ResourceGroupId) {
		body["resourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.RoleArn) {
		body["roleArn"] = request.RoleArn
	}

	if !dara.IsNil(request.SandboxNetworkPolicy) {
		body["sandboxNetworkPolicy"] = request.SandboxNetworkPolicy
	}

	if !dara.IsNil(request.Tags) {
		body["tags"] = request.Tags
	}

	if !dara.IsNil(request.ToolPolicy) {
		body["toolPolicy"] = request.ToolPolicy
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDigitalEmployee"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digital-employee"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDigitalEmployeeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a digital employee.
//
// Description:
//
// Creates a digital employee.
//
// @param request - CreateDigitalEmployeeRequest
//
// @return CreateDigitalEmployeeResponse
func (client *Client) CreateDigitalEmployee(request *CreateDigitalEmployeeRequest) (_result *CreateDigitalEmployeeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateDigitalEmployeeResponse{}
	_body, _err := client.CreateDigitalEmployeeWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a skill for a digital employee.
//
// Description:
//
// Creates a new skill for a specified digital employee.
//
// @param request - CreateDigitalEmployeeSkillRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDigitalEmployeeSkillResponse
func (client *Client) CreateDigitalEmployeeSkillWithOptions(name *string, request *CreateDigitalEmployeeSkillRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateDigitalEmployeeSkillResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DisplayName) {
		body["displayName"] = request.DisplayName
	}

	if !dara.IsNil(request.Enable) {
		body["enable"] = request.Enable
	}

	if !dara.IsNil(request.Files) {
		body["files"] = request.Files
	}

	if !dara.IsNil(request.Remark) {
		body["remark"] = request.Remark
	}

	if !dara.IsNil(request.SkillName) {
		body["skillName"] = request.SkillName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDigitalEmployeeSkill"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/skill"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDigitalEmployeeSkillResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a skill for a digital employee.
//
// Description:
//
// Creates a new skill for a specified digital employee.
//
// @param request - CreateDigitalEmployeeSkillRequest
//
// @return CreateDigitalEmployeeSkillResponse
func (client *Client) CreateDigitalEmployeeSkill(name *string, request *CreateDigitalEmployeeSkillRequest) (_result *CreateDigitalEmployeeSkillResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateDigitalEmployeeSkillResponse{}
	_body, _err := client.CreateDigitalEmployeeSkillWithOptions(name, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an MCP service.
//
// Description:
//
// Creates an MCP service.
//
// @param request - CreateMcpServiceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateMcpServiceResponse
func (client *Client) CreateMcpServiceWithOptions(name *string, request *CreateMcpServiceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateMcpServiceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Connection) {
		body["connection"] = request.Connection
	}

	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DisplayName) {
		body["displayName"] = request.DisplayName
	}

	if !dara.IsNil(request.Enable) {
		body["enable"] = request.Enable
	}

	if !dara.IsNil(request.McpServiceName) {
		body["mcpServiceName"] = request.McpServiceName
	}

	if !dara.IsNil(request.Network) {
		body["network"] = request.Network
	}

	if !dara.IsNil(request.Tools) {
		body["tools"] = request.Tools
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateMcpService"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/mcpService"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateMcpServiceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an MCP service.
//
// Description:
//
// Creates an MCP service.
//
// @param request - CreateMcpServiceRequest
//
// @return CreateMcpServiceResponse
func (client *Client) CreateMcpService(name *string, request *CreateMcpServiceRequest) (_result *CreateMcpServiceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateMcpServiceResponse{}
	_body, _err := client.CreateMcpServiceWithOptions(name, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a mission and its scheduling and notification configurations.
//
// Description:
//
// Creates a mission under a specified digital employee. You can configure cron-based or event-triggered blueprint scheduling, runtime parameters, and notification channels.
//
// @param request - CreateMissionRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateMissionResponse
func (client *Client) CreateMissionWithOptions(request *CreateMissionRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateMissionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Blueprint) {
		body["blueprint"] = request.Blueprint
	}

	if !dara.IsNil(request.Configuration) {
		body["configuration"] = request.Configuration
	}

	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DigitalEmployeeName) {
		body["digitalEmployeeName"] = request.DigitalEmployeeName
	}

	if !dara.IsNil(request.DisplayName) {
		body["displayName"] = request.DisplayName
	}

	if !dara.IsNil(request.Enabled) {
		body["enabled"] = request.Enabled
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.Notification) {
		body["notification"] = request.Notification
	}

	if !dara.IsNil(request.NotificationPolicy) {
		body["notificationPolicy"] = request.NotificationPolicy
	}

	if !dara.IsNil(request.Variables) {
		body["variables"] = request.Variables
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateMission"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/mission"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateMissionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a mission and its scheduling and notification configurations.
//
// Description:
//
// Creates a mission under a specified digital employee. You can configure cron-based or event-triggered blueprint scheduling, runtime parameters, and notification channels.
//
// @param request - CreateMissionRequest
//
// @return CreateMissionResponse
func (client *Client) CreateMission(request *CreateMissionRequest) (_result *CreateMissionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateMissionResponse{}
	_body, _err := client.CreateMissionWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an environment agent.
//
// Description:
//
// Creates an environment agent (Satellite) under a specified digital worker and returns a token used to bind a machine.
//
// @param request - CreateSatelliteRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSatelliteResponse
func (client *Client) CreateSatelliteWithOptions(name *string, request *CreateSatelliteRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateSatelliteResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.SatelliteName) {
		body["satelliteName"] = request.SatelliteName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSatellite"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/satellites"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSatelliteResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an environment agent.
//
// Description:
//
// Creates an environment agent (Satellite) under a specified digital worker and returns a token used to bind a machine.
//
// @param request - CreateSatelliteRequest
//
// @return CreateSatelliteResponse
func (client *Client) CreateSatellite(name *string, request *CreateSatelliteRequest) (_result *CreateSatelliteResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateSatelliteResponse{}
	_body, _err := client.CreateSatelliteWithOptions(name, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an environment agent extension.
//
// Description:
//
// Creates an extension configuration, such as a private HTTP MCP server, and a tool execution policy under a specified environment agent.
//
// @param request - CreateSatelliteExtensionRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSatelliteExtensionResponse
func (client *Client) CreateSatelliteExtensionWithOptions(name *string, satelliteId *string, request *CreateSatelliteExtensionRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateSatelliteExtensionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DefaultToolMode) {
		body["defaultToolMode"] = request.DefaultToolMode
	}

	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DisplayName) {
		body["displayName"] = request.DisplayName
	}

	if !dara.IsNil(request.Enabled) {
		body["enabled"] = request.Enabled
	}

	if !dara.IsNil(request.ExtensionName) {
		body["extensionName"] = request.ExtensionName
	}

	if !dara.IsNil(request.Mcp) {
		body["mcp"] = request.Mcp
	}

	if !dara.IsNil(request.ToolPolicies) {
		body["toolPolicies"] = request.ToolPolicies
	}

	if !dara.IsNil(request.Type) {
		body["type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSatelliteExtension"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/satellites/" + dara.PercentEncode(dara.StringValue(satelliteId)) + "/extensions"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSatelliteExtensionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an environment agent extension.
//
// Description:
//
// Creates an extension configuration, such as a private HTTP MCP server, and a tool execution policy under a specified environment agent.
//
// @param request - CreateSatelliteExtensionRequest
//
// @return CreateSatelliteExtensionResponse
func (client *Client) CreateSatelliteExtension(name *string, satelliteId *string, request *CreateSatelliteExtensionRequest) (_result *CreateSatelliteExtensionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateSatelliteExtensionResponse{}
	_body, _err := client.CreateSatelliteExtensionWithOptions(name, satelliteId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a thread.
//
// Description:
//
// Creates a thread for a specified digital employee.
//
// @param request - CreateThreadRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateThreadResponse
func (client *Client) CreateThreadWithOptions(name *string, request *CreateThreadRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateThreadResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Attributes) {
		body["attributes"] = request.Attributes
	}

	if !dara.IsNil(request.Title) {
		body["title"] = request.Title
	}

	if !dara.IsNil(request.Variables) {
		body["variables"] = request.Variables
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateThread"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/thread"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateThreadResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a thread.
//
// Description:
//
// Creates a thread for a specified digital employee.
//
// @param request - CreateThreadRequest
//
// @return CreateThreadResponse
func (client *Client) CreateThread(name *string, request *CreateThreadRequest) (_result *CreateThreadResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateThreadResponse{}
	_body, _err := client.CreateThreadWithOptions(name, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a ticket.
//
// @param request - CreateTicketRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateTicketResponse
func (client *Client) CreateTicketWithOptions(request *CreateTicketRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateTicketResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccessTokenExpirationTime) {
		query["accessTokenExpirationTime"] = request.AccessTokenExpirationTime
	}

	if !dara.IsNil(request.ExpirationTime) {
		query["expirationTime"] = request.ExpirationTime
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateTicket"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/tickets"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateTicketResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a ticket.
//
// @param request - CreateTicketRequest
//
// @return CreateTicketResponse
func (client *Client) CreateTicket(request *CreateTicketRequest) (_result *CreateTicketResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateTicketResponse{}
	_body, _err := client.CreateTicketWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a digital employee.
//
// Description:
//
// Deletes a digital employee.
//
// @param request - DeleteDigitalEmployeeRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDigitalEmployeeResponse
func (client *Client) DeleteDigitalEmployeeWithOptions(name *string, request *DeleteDigitalEmployeeRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteDigitalEmployeeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDigitalEmployee"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digital-employee/" + dara.PercentEncode(dara.StringValue(name))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDigitalEmployeeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a digital employee.
//
// Description:
//
// Deletes a digital employee.
//
// @param request - DeleteDigitalEmployeeRequest
//
// @return DeleteDigitalEmployeeResponse
func (client *Client) DeleteDigitalEmployee(name *string, request *DeleteDigitalEmployeeRequest) (_result *DeleteDigitalEmployeeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteDigitalEmployeeResponse{}
	_body, _err := client.DeleteDigitalEmployeeWithOptions(name, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a skill from a digital employee.
//
// Description:
//
// Deletes a skill from the specified digital employee.
//
// @param request - DeleteDigitalEmployeeSkillRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDigitalEmployeeSkillResponse
func (client *Client) DeleteDigitalEmployeeSkillWithOptions(name *string, skillName *string, request *DeleteDigitalEmployeeSkillRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteDigitalEmployeeSkillResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDigitalEmployeeSkill"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/skill/" + dara.PercentEncode(dara.StringValue(skillName))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDigitalEmployeeSkillResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a skill from a digital employee.
//
// Description:
//
// Deletes a skill from the specified digital employee.
//
// @param request - DeleteDigitalEmployeeSkillRequest
//
// @return DeleteDigitalEmployeeSkillResponse
func (client *Client) DeleteDigitalEmployeeSkill(name *string, skillName *string, request *DeleteDigitalEmployeeSkillRequest) (_result *DeleteDigitalEmployeeSkillResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteDigitalEmployeeSkillResponse{}
	_body, _err := client.DeleteDigitalEmployeeSkillWithOptions(name, skillName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a public schema reference from a digital employee UModel.
//
// @param request - DeleteDigitalEmployeeUmodelCommonSchemaRefRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDigitalEmployeeUmodelCommonSchemaRefResponse
func (client *Client) DeleteDigitalEmployeeUmodelCommonSchemaRefWithOptions(name *string, group *string, request *DeleteDigitalEmployeeUmodelCommonSchemaRefRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteDigitalEmployeeUmodelCommonSchemaRefResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDigitalEmployeeUmodelCommonSchemaRef"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/umodel/commonSchemaRefs/" + dara.PercentEncode(dara.StringValue(group))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDigitalEmployeeUmodelCommonSchemaRefResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a public schema reference from a digital employee UModel.
//
// @param request - DeleteDigitalEmployeeUmodelCommonSchemaRefRequest
//
// @return DeleteDigitalEmployeeUmodelCommonSchemaRefResponse
func (client *Client) DeleteDigitalEmployeeUmodelCommonSchemaRef(name *string, group *string, request *DeleteDigitalEmployeeUmodelCommonSchemaRefRequest) (_result *DeleteDigitalEmployeeUmodelCommonSchemaRefResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteDigitalEmployeeUmodelCommonSchemaRefResponse{}
	_body, _err := client.DeleteDigitalEmployeeUmodelCommonSchemaRefWithOptions(name, group, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an MCP service.
//
// @param request - DeleteMcpServiceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteMcpServiceResponse
func (client *Client) DeleteMcpServiceWithOptions(name *string, mcpServiceName *string, request *DeleteMcpServiceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteMcpServiceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteMcpService"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/mcpService/" + dara.PercentEncode(dara.StringValue(mcpServiceName))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteMcpServiceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an MCP service.
//
// @param request - DeleteMcpServiceRequest
//
// @return DeleteMcpServiceResponse
func (client *Client) DeleteMcpService(name *string, mcpServiceName *string, request *DeleteMcpServiceRequest) (_result *DeleteMcpServiceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteMcpServiceResponse{}
	_body, _err := client.DeleteMcpServiceWithOptions(name, mcpServiceName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a mission.
//
// Description:
//
// Deletes the specified mission and its associated scheduling configurations.
//
// @param request - DeleteMissionRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteMissionResponse
func (client *Client) DeleteMissionWithOptions(name *string, request *DeleteMissionRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteMissionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteMission"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/mission/" + dara.PercentEncode(dara.StringValue(name))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteMissionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a mission.
//
// Description:
//
// Deletes the specified mission and its associated scheduling configurations.
//
// @param request - DeleteMissionRequest
//
// @return DeleteMissionResponse
func (client *Client) DeleteMission(name *string, request *DeleteMissionRequest) (_result *DeleteMissionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteMissionResponse{}
	_body, _err := client.DeleteMissionWithOptions(name, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an environment agent.
//
// Description:
//
// Deletes an environment agent under a specified digital employee, dissociates the bound machines, and clears the associated extension configurations.
//
// @param request - DeleteSatelliteRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteSatelliteResponse
func (client *Client) DeleteSatelliteWithOptions(name *string, satelliteId *string, request *DeleteSatelliteRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteSatelliteResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteSatellite"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/satellites/" + dara.PercentEncode(dara.StringValue(satelliteId))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteSatelliteResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an environment agent.
//
// Description:
//
// Deletes an environment agent under a specified digital employee, dissociates the bound machines, and clears the associated extension configurations.
//
// @param request - DeleteSatelliteRequest
//
// @return DeleteSatelliteResponse
func (client *Client) DeleteSatellite(name *string, satelliteId *string, request *DeleteSatelliteRequest) (_result *DeleteSatelliteResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteSatelliteResponse{}
	_body, _err := client.DeleteSatelliteWithOptions(name, satelliteId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an environment agent extension.
//
// Description:
//
// Deletes the extension configuration and tool policies under a specified environment agent.
//
// @param request - DeleteSatelliteExtensionRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteSatelliteExtensionResponse
func (client *Client) DeleteSatelliteExtensionWithOptions(name *string, satelliteId *string, extensionName *string, request *DeleteSatelliteExtensionRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteSatelliteExtensionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteSatelliteExtension"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/satellites/" + dara.PercentEncode(dara.StringValue(satelliteId)) + "/extension/" + dara.PercentEncode(dara.StringValue(extensionName))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteSatelliteExtensionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an environment agent extension.
//
// Description:
//
// Deletes the extension configuration and tool policies under a specified environment agent.
//
// @param request - DeleteSatelliteExtensionRequest
//
// @return DeleteSatelliteExtensionResponse
func (client *Client) DeleteSatelliteExtension(name *string, satelliteId *string, extensionName *string, request *DeleteSatelliteExtensionRequest) (_result *DeleteSatelliteExtensionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteSatelliteExtensionResponse{}
	_body, _err := client.DeleteSatelliteExtensionWithOptions(name, satelliteId, extensionName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// This operation deletes a thread.
//
// Description:
//
// This operation deletes a specified thread.
//
// @param request - DeleteThreadRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteThreadResponse
func (client *Client) DeleteThreadWithOptions(name *string, threadId *string, request *DeleteThreadRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteThreadResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteThread"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/thread/" + dara.PercentEncode(dara.StringValue(threadId))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteThreadResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// This operation deletes a thread.
//
// Description:
//
// This operation deletes a specified thread.
//
// @param request - DeleteThreadRequest
//
// @return DeleteThreadResponse
func (client *Client) DeleteThread(name *string, threadId *string, request *DeleteThreadRequest) (_result *DeleteThreadResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteThreadResponse{}
	_body, _err := client.DeleteThreadWithOptions(name, threadId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the tool list from a remote MCP service.
//
// Description:
//
// Retrieves the tool list from a remote MCP service.
//
// @param request - FetchRemoteMcpToolsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FetchRemoteMcpToolsResponse
func (client *Client) FetchRemoteMcpToolsWithOptions(request *FetchRemoteMcpToolsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *FetchRemoteMcpToolsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Connection) {
		body["connection"] = request.Connection
	}

	if !dara.IsNil(request.Network) {
		body["network"] = request.Network
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FetchRemoteMcpTools"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/mcptools"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &FetchRemoteMcpToolsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the tool list from a remote MCP service.
//
// Description:
//
// Retrieves the tool list from a remote MCP service.
//
// @param request - FetchRemoteMcpToolsRequest
//
// @return FetchRemoteMcpToolsResponse
func (client *Client) FetchRemoteMcpTools(request *FetchRemoteMcpToolsRequest) (_result *FetchRemoteMcpToolsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &FetchRemoteMcpToolsResponse{}
	_body, _err := client.FetchRemoteMcpToolsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the tool catalog of the environment agent extension by using the connection configuration.
//
// Description:
//
// Temporarily connects to a private MCP server and reads the available tool catalog by using the specified connection parameters before saving the configuration.
//
// @param request - FetchSatelliteExtensionToolsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return FetchSatelliteExtensionToolsResponse
func (client *Client) FetchSatelliteExtensionToolsWithOptions(name *string, satelliteId *string, request *FetchSatelliteExtensionToolsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *FetchSatelliteExtensionToolsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Mcp) {
		body["mcp"] = request.Mcp
	}

	if !dara.IsNil(request.Type) {
		body["type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("FetchSatelliteExtensionTools"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/satellites/" + dara.PercentEncode(dara.StringValue(satelliteId)) + "/extensionTools"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &FetchSatelliteExtensionToolsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the tool catalog of the environment agent extension by using the connection configuration.
//
// Description:
//
// Temporarily connects to a private MCP server and reads the available tool catalog by using the specified connection parameters before saving the configuration.
//
// @param request - FetchSatelliteExtensionToolsRequest
//
// @return FetchSatelliteExtensionToolsResponse
func (client *Client) FetchSatelliteExtensionTools(name *string, satelliteId *string, request *FetchSatelliteExtensionToolsRequest) (_result *FetchSatelliteExtensionToolsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &FetchSatelliteExtensionToolsResponse{}
	_body, _err := client.FetchSatelliteExtensionToolsWithOptions(name, satelliteId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the content of an artifact.
//
// Description:
//
// Retrieves the content of an artifact.
//
// @param request - GetArtifactRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetArtifactResponse
func (client *Client) GetArtifactWithOptions(name *string, request *GetArtifactRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetArtifactResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ArtifactPath) {
		query["artifactPath"] = request.ArtifactPath
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetArtifact"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/artifact"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("binary"),
	}
	res := &GetArtifactResponse{}
	callApiTmp, err := client.CallApi(params, req, runtime)
	if err != nil {
		_err = err
		return _result, _err
	}
	tmp := dara.ToMap(callApiTmp)
	if !dara.IsNil(tmp["body"]) {
		respBody := dara.ToReader(tmp["body"])
		res.Body = respBody
	}

	if !dara.IsNil(tmp["headers"]) {
		respHeaders := dara.ToMap(tmp["headers"])
		res.Headers = openapiutil.StringifyMapValue(respHeaders)
	}

	if !dara.IsNil(tmp["statusCode"]) {
		statusCode := dara.ForceInt(tmp["statusCode"])
		res.StatusCode = dara.ToInt32(dara.Int(statusCode))
	}

	_result = res
	return _result, _err
}

// Summary:
//
// Retrieves the content of an artifact.
//
// Description:
//
// Retrieves the content of an artifact.
//
// @param request - GetArtifactRequest
//
// @return GetArtifactResponse
func (client *Client) GetArtifact(name *string, request *GetArtifactRequest) (_result *GetArtifactResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetArtifactResponse{}
	_body, _err := client.GetArtifactWithOptions(name, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the download URL for an artifact.
//
// Description:
//
// Retrieves the download URL for artifact content. This operation is suitable for large files.
//
// @param request - GetArtifactDownloadUrlRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetArtifactDownloadUrlResponse
func (client *Client) GetArtifactDownloadUrlWithOptions(name *string, request *GetArtifactDownloadUrlRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetArtifactDownloadUrlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ArtifactPath) {
		query["artifactPath"] = request.ArtifactPath
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetArtifactDownloadUrl"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/artifacts/downloadUrl"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetArtifactDownloadUrlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the download URL for an artifact.
//
// Description:
//
// Retrieves the download URL for artifact content. This operation is suitable for large files.
//
// @param request - GetArtifactDownloadUrlRequest
//
// @return GetArtifactDownloadUrlResponse
func (client *Client) GetArtifactDownloadUrl(name *string, request *GetArtifactDownloadUrlRequest) (_result *GetArtifactDownloadUrlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetArtifactDownloadUrlResponse{}
	_body, _err := client.GetArtifactDownloadUrlWithOptions(name, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a digital employee.
//
// Description:
//
// Retrieves a digital employee.
//
// @param request - GetDigitalEmployeeRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDigitalEmployeeResponse
func (client *Client) GetDigitalEmployeeWithOptions(name *string, request *GetDigitalEmployeeRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetDigitalEmployeeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDigitalEmployee"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digital-employee/" + dara.PercentEncode(dara.StringValue(name))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDigitalEmployeeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a digital employee.
//
// Description:
//
// Retrieves a digital employee.
//
// @param request - GetDigitalEmployeeRequest
//
// @return GetDigitalEmployeeResponse
func (client *Client) GetDigitalEmployee(name *string, request *GetDigitalEmployeeRequest) (_result *GetDigitalEmployeeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetDigitalEmployeeResponse{}
	_body, _err := client.GetDigitalEmployeeWithOptions(name, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the entity data of a digital human.
//
// Description:
//
// Queries the entity data of a digital human.
//
// @param request - GetDigitalEmployeeEntityDataRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDigitalEmployeeEntityDataResponse
func (client *Client) GetDigitalEmployeeEntityDataWithOptions(name *string, request *GetDigitalEmployeeEntityDataRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetDigitalEmployeeEntityDataResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.From) {
		body["from"] = request.From
	}

	if !dara.IsNil(request.Query) {
		body["query"] = request.Query
	}

	if !dara.IsNil(request.To) {
		body["to"] = request.To
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDigitalEmployeeEntityData"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/entities/query"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDigitalEmployeeEntityDataResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the entity data of a digital human.
//
// Description:
//
// Queries the entity data of a digital human.
//
// @param request - GetDigitalEmployeeEntityDataRequest
//
// @return GetDigitalEmployeeEntityDataResponse
func (client *Client) GetDigitalEmployeeEntityData(name *string, request *GetDigitalEmployeeEntityDataRequest) (_result *GetDigitalEmployeeEntityDataResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetDigitalEmployeeEntityDataResponse{}
	_body, _err := client.GetDigitalEmployeeEntityDataWithOptions(name, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of a skill.
//
// Description:
//
// Retrieves the details of a skill.
//
// @param request - GetDigitalEmployeeSkillRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDigitalEmployeeSkillResponse
func (client *Client) GetDigitalEmployeeSkillWithOptions(name *string, skillName *string, request *GetDigitalEmployeeSkillRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetDigitalEmployeeSkillResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Version) {
		query["version"] = request.Version
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDigitalEmployeeSkill"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/skill/" + dara.PercentEncode(dara.StringValue(skillName))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDigitalEmployeeSkillResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a skill.
//
// Description:
//
// Retrieves the details of a skill.
//
// @param request - GetDigitalEmployeeSkillRequest
//
// @return GetDigitalEmployeeSkillResponse
func (client *Client) GetDigitalEmployeeSkill(name *string, skillName *string, request *GetDigitalEmployeeSkillRequest) (_result *GetDigitalEmployeeSkillResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetDigitalEmployeeSkillResponse{}
	_body, _err := client.GetDigitalEmployeeSkillWithOptions(name, skillName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the UModel of a digital employee.
//
// @param request - GetDigitalEmployeeUmodelRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDigitalEmployeeUmodelResponse
func (client *Client) GetDigitalEmployeeUmodelWithOptions(name *string, request *GetDigitalEmployeeUmodelRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetDigitalEmployeeUmodelResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDigitalEmployeeUmodel"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/umodel"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDigitalEmployeeUmodelResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the UModel of a digital employee.
//
// @param request - GetDigitalEmployeeUmodelRequest
//
// @return GetDigitalEmployeeUmodelResponse
func (client *Client) GetDigitalEmployeeUmodel(name *string, request *GetDigitalEmployeeUmodelRequest) (_result *GetDigitalEmployeeUmodelResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetDigitalEmployeeUmodelResponse{}
	_body, _err := client.GetDigitalEmployeeUmodelWithOptions(name, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries an MCP service.
//
// Description:
//
// Queries the configuration of an MCP service.
//
// @param request - GetMcpServiceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMcpServiceResponse
func (client *Client) GetMcpServiceWithOptions(name *string, mcpServiceName *string, request *GetMcpServiceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetMcpServiceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMcpService"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/mcpService/" + dara.PercentEncode(dara.StringValue(mcpServiceName))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMcpServiceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries an MCP service.
//
// Description:
//
// Queries the configuration of an MCP service.
//
// @param request - GetMcpServiceRequest
//
// @return GetMcpServiceResponse
func (client *Client) GetMcpService(name *string, mcpServiceName *string, request *GetMcpServiceRequest) (_result *GetMcpServiceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetMcpServiceResponse{}
	_body, _err := client.GetMcpServiceWithOptions(name, mcpServiceName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the full configuration of a specified mission.
//
// Description:
//
// Queries the complete definition of a mission by its name, including the basic information, scheduling blueprint, runtime configuration, variables, and notification policies.
//
// @param request - GetMissionRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMissionResponse
func (client *Client) GetMissionWithOptions(name *string, request *GetMissionRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetMissionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMission"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/mission/" + dara.PercentEncode(dara.StringValue(name))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMissionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the full configuration of a specified mission.
//
// Description:
//
// Queries the complete definition of a mission by its name, including the basic information, scheduling blueprint, runtime configuration, variables, and notification policies.
//
// @param request - GetMissionRequest
//
// @return GetMissionResponse
func (client *Client) GetMission(name *string, request *GetMissionRequest) (_result *GetMissionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetMissionResponse{}
	_body, _err := client.GetMissionWithOptions(name, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a specified environment agent.
//
// Description:
//
// Queries the configuration information and binding token of an environment agent under a specified digital worker.
//
// @param request - GetSatelliteRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSatelliteResponse
func (client *Client) GetSatelliteWithOptions(name *string, satelliteId *string, request *GetSatelliteRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetSatelliteResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSatellite"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/satellites/" + dara.PercentEncode(dara.StringValue(satelliteId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSatelliteResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a specified environment agent.
//
// Description:
//
// Queries the configuration information and binding token of an environment agent under a specified digital worker.
//
// @param request - GetSatelliteRequest
//
// @return GetSatelliteResponse
func (client *Client) GetSatellite(name *string, satelliteId *string, request *GetSatelliteRequest) (_result *GetSatelliteResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetSatelliteResponse{}
	_body, _err := client.GetSatelliteWithOptions(name, satelliteId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of an environment agent extension.
//
// Description:
//
// Queries the configuration information, synchronization status, and runtime reported tool catalog of a specified environment agent extension.
//
// @param request - GetSatelliteExtensionRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSatelliteExtensionResponse
func (client *Client) GetSatelliteExtensionWithOptions(name *string, satelliteId *string, extensionName *string, request *GetSatelliteExtensionRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetSatelliteExtensionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSatelliteExtension"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/satellites/" + dara.PercentEncode(dara.StringValue(satelliteId)) + "/extension/" + dara.PercentEncode(dara.StringValue(extensionName))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSatelliteExtensionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of an environment agent extension.
//
// Description:
//
// Queries the configuration information, synchronization status, and runtime reported tool catalog of a specified environment agent extension.
//
// @param request - GetSatelliteExtensionRequest
//
// @return GetSatelliteExtensionResponse
func (client *Client) GetSatelliteExtension(name *string, satelliteId *string, extensionName *string, request *GetSatelliteExtensionRequest) (_result *GetSatelliteExtensionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetSatelliteExtensionResponse{}
	_body, _err := client.GetSatelliteExtensionWithOptions(name, satelliteId, extensionName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a session.
//
// Description:
//
// Retrieves a session.
//
// @param request - GetThreadRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetThreadResponse
func (client *Client) GetThreadWithOptions(name *string, threadId *string, request *GetThreadRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetThreadResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetThread"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/thread/" + dara.PercentEncode(dara.StringValue(threadId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetThreadResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a session.
//
// Description:
//
// Retrieves a session.
//
// @param request - GetThreadRequest
//
// @return GetThreadResponse
func (client *Client) GetThread(name *string, threadId *string, request *GetThreadRequest) (_result *GetThreadResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetThreadResponse{}
	_body, _err := client.GetThreadWithOptions(name, threadId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves session data.
//
// Description:
//
// Retrieves session data.
//
// @param request - GetThreadDataRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetThreadDataResponse
func (client *Client) GetThreadDataWithOptions(name *string, threadId *string, request *GetThreadDataRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetThreadDataResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.MaxResults) {
		query["maxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["nextToken"] = request.NextToken
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetThreadData"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/thread/" + dara.PercentEncode(dara.StringValue(threadId)) + "/data"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetThreadDataResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves session data.
//
// Description:
//
// Retrieves session data.
//
// @param request - GetThreadDataRequest
//
// @return GetThreadDataResponse
func (client *Client) GetThreadData(name *string, threadId *string, request *GetThreadDataRequest) (_result *GetThreadDataResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetThreadDataResponse{}
	_body, _err := client.GetThreadDataWithOptions(name, threadId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the artifacts.
//
// Description:
//
// Lists the artifacts.
//
// @param request - ListArtifactsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListArtifactsResponse
func (client *Client) ListArtifactsWithOptions(name *string, request *ListArtifactsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListArtifactsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ArtifactPath) {
		query["artifactPath"] = request.ArtifactPath
	}

	if !dara.IsNil(request.MaxResults) {
		query["maxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["nextToken"] = request.NextToken
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListArtifacts"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/artifacts"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListArtifactsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the artifacts.
//
// Description:
//
// Lists the artifacts.
//
// @param request - ListArtifactsRequest
//
// @return ListArtifactsResponse
func (client *Client) ListArtifacts(name *string, request *ListArtifactsRequest) (_result *ListArtifactsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListArtifactsResponse{}
	_body, _err := client.ListArtifactsWithOptions(name, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists skill versions.
//
// Description:
//
// Lists historical versions of a skill.
//
// @param request - ListDigitalEmployeeSkillVersionsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDigitalEmployeeSkillVersionsResponse
func (client *Client) ListDigitalEmployeeSkillVersionsWithOptions(name *string, skillName *string, request *ListDigitalEmployeeSkillVersionsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListDigitalEmployeeSkillVersionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDigitalEmployeeSkillVersions"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/skill/" + dara.PercentEncode(dara.StringValue(skillName)) + "/versions"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDigitalEmployeeSkillVersionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists skill versions.
//
// Description:
//
// Lists historical versions of a skill.
//
// @param request - ListDigitalEmployeeSkillVersionsRequest
//
// @return ListDigitalEmployeeSkillVersionsResponse
func (client *Client) ListDigitalEmployeeSkillVersions(name *string, skillName *string, request *ListDigitalEmployeeSkillVersionsRequest) (_result *ListDigitalEmployeeSkillVersionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListDigitalEmployeeSkillVersionsResponse{}
	_body, _err := client.ListDigitalEmployeeSkillVersionsWithOptions(name, skillName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists skills.
//
// Description:
//
// Lists skills.
//
// @param request - ListDigitalEmployeeSkillsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDigitalEmployeeSkillsResponse
func (client *Client) ListDigitalEmployeeSkillsWithOptions(name *string, request *ListDigitalEmployeeSkillsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListDigitalEmployeeSkillsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.MaxResults) {
		query["maxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["nextToken"] = request.NextToken
	}

	if !dara.IsNil(request.SkillName) {
		query["skillName"] = request.SkillName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDigitalEmployeeSkills"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/skills"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDigitalEmployeeSkillsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists skills.
//
// Description:
//
// Lists skills.
//
// @param request - ListDigitalEmployeeSkillsRequest
//
// @return ListDigitalEmployeeSkillsResponse
func (client *Client) ListDigitalEmployeeSkills(name *string, request *ListDigitalEmployeeSkillsRequest) (_result *ListDigitalEmployeeSkillsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListDigitalEmployeeSkillsResponse{}
	_body, _err := client.ListDigitalEmployeeSkillsWithOptions(name, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists digital employees.
//
// Description:
//
// Lists digital employees.
//
// @param tmpReq - ListDigitalEmployeesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDigitalEmployeesResponse
func (client *Client) ListDigitalEmployeesWithOptions(tmpReq *ListDigitalEmployeesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListDigitalEmployeesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListDigitalEmployeesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Tags) {
		request.TagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tags, dara.String("tags"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.Channel) {
		query["channel"] = request.Channel
	}

	if !dara.IsNil(request.DisplayName) {
		query["displayName"] = request.DisplayName
	}

	if !dara.IsNil(request.EmployeeType) {
		query["employeeType"] = request.EmployeeType
	}

	if !dara.IsNil(request.MaxResults) {
		query["maxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.Name) {
		query["name"] = request.Name
	}

	if !dara.IsNil(request.NextToken) {
		query["nextToken"] = request.NextToken
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["resourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.TagsShrink) {
		query["tags"] = request.TagsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDigitalEmployees"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digital-employee"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDigitalEmployeesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists digital employees.
//
// Description:
//
// Lists digital employees.
//
// @param request - ListDigitalEmployeesRequest
//
// @return ListDigitalEmployeesResponse
func (client *Client) ListDigitalEmployees(request *ListDigitalEmployeesRequest) (_result *ListDigitalEmployeesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListDigitalEmployeesResponse{}
	_body, _err := client.ListDigitalEmployeesWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of MCP services.
//
// Description:
//
// Queries the list of MCP services.
//
// @param request - ListMcpServicesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListMcpServicesResponse
func (client *Client) ListMcpServicesWithOptions(name *string, request *ListMcpServicesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListMcpServicesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.MaxResults) {
		query["maxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["nextToken"] = request.NextToken
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListMcpServices"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/mcpServices"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListMcpServicesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of MCP services.
//
// Description:
//
// Queries the list of MCP services.
//
// @param request - ListMcpServicesRequest
//
// @return ListMcpServicesResponse
func (client *Client) ListMcpServices(name *string, request *ListMcpServicesRequest) (_result *ListMcpServicesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListMcpServicesResponse{}
	_body, _err := client.ListMcpServicesWithOptions(name, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists missions.
//
// Description:
//
// Performs a paged query to list missions under the current account. Supports paging and filtering by digital employee name.
//
// @param request - ListMissionsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListMissionsResponse
func (client *Client) ListMissionsWithOptions(request *ListMissionsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListMissionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DigitalEmployeeName) {
		query["digitalEmployeeName"] = request.DigitalEmployeeName
	}

	if !dara.IsNil(request.MaxResults) {
		query["maxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["nextToken"] = request.NextToken
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListMissions"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/missions"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListMissionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists missions.
//
// Description:
//
// Performs a paged query to list missions under the current account. Supports paging and filtering by digital employee name.
//
// @param request - ListMissionsRequest
//
// @return ListMissionsResponse
func (client *Client) ListMissions(request *ListMissionsRequest) (_result *ListMissionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListMissionsResponse{}
	_body, _err := client.ListMissionsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists all extensions under the environment agent.
//
// Description:
//
// Queries the configurations, synchronization progress, and running statuses of all extensions under a specified environment agent.
//
// @param request - ListSatelliteExtensionsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSatelliteExtensionsResponse
func (client *Client) ListSatelliteExtensionsWithOptions(name *string, satelliteId *string, request *ListSatelliteExtensionsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListSatelliteExtensionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListSatelliteExtensions"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/satellites/" + dara.PercentEncode(dara.StringValue(satelliteId)) + "/extensions"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSatelliteExtensionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists all extensions under the environment agent.
//
// Description:
//
// Queries the configurations, synchronization progress, and running statuses of all extensions under a specified environment agent.
//
// @param request - ListSatelliteExtensionsRequest
//
// @return ListSatelliteExtensionsResponse
func (client *Client) ListSatelliteExtensions(name *string, satelliteId *string, request *ListSatelliteExtensionsRequest) (_result *ListSatelliteExtensionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListSatelliteExtensionsResponse{}
	_body, _err := client.ListSatelliteExtensionsWithOptions(name, satelliteId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the machines bound to an environment agent.
//
// Description:
//
// Queries the information, capabilities, and online status of the machines bound to a specified environment agent.
//
// @param request - ListSatelliteMachinesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSatelliteMachinesResponse
func (client *Client) ListSatelliteMachinesWithOptions(name *string, satelliteId *string, request *ListSatelliteMachinesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListSatelliteMachinesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.MaxResults) {
		query["maxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["nextToken"] = request.NextToken
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListSatelliteMachines"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/satellites/" + dara.PercentEncode(dara.StringValue(satelliteId)) + "/machines"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSatelliteMachinesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the machines bound to an environment agent.
//
// Description:
//
// Queries the information, capabilities, and online status of the machines bound to a specified environment agent.
//
// @param request - ListSatelliteMachinesRequest
//
// @return ListSatelliteMachinesResponse
func (client *Client) ListSatelliteMachines(name *string, satelliteId *string, request *ListSatelliteMachinesRequest) (_result *ListSatelliteMachinesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListSatelliteMachinesResponse{}
	_body, _err := client.ListSatelliteMachinesWithOptions(name, satelliteId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the satellites of a digital employee.
//
// Description:
//
// Performs a paged query to list the satellites for a specified digital employee. The list response does not return bound tokens.
//
// @param request - ListSatellitesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSatellitesResponse
func (client *Client) ListSatellitesWithOptions(name *string, request *ListSatellitesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListSatellitesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.MaxResults) {
		query["maxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["nextToken"] = request.NextToken
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListSatellites"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/satellites"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSatellitesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the satellites of a digital employee.
//
// Description:
//
// Performs a paged query to list the satellites for a specified digital employee. The list response does not return bound tokens.
//
// @param request - ListSatellitesRequest
//
// @return ListSatellitesResponse
func (client *Client) ListSatellites(name *string, request *ListSatellitesRequest) (_result *ListSatellitesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListSatellitesResponse{}
	_body, _err := client.ListSatellitesWithOptions(name, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the tasks of a mission.
//
// Description:
//
// Performs a paging query for tasks under a specified mission. Supports filtering by blueprint ID, task status, and trigger time range, and summarizes the number of tasks by status. Tasks are returned in descending order of trigger time.
//
// @param request - ListTasksRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListTasksResponse
func (client *Client) ListTasksWithOptions(name *string, request *ListTasksRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListTasksResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BlueprintId) {
		query["blueprintId"] = request.BlueprintId
	}

	if !dara.IsNil(request.EndTime) {
		query["endTime"] = request.EndTime
	}

	if !dara.IsNil(request.MaxResults) {
		query["maxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["nextToken"] = request.NextToken
	}

	if !dara.IsNil(request.StartTime) {
		query["startTime"] = request.StartTime
	}

	if !dara.IsNil(request.Status) {
		query["status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListTasks"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/mission/" + dara.PercentEncode(dara.StringValue(name)) + "/tasks"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListTasksResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the tasks of a mission.
//
// Description:
//
// Performs a paging query for tasks under a specified mission. Supports filtering by blueprint ID, task status, and trigger time range, and summarizes the number of tasks by status. Tasks are returned in descending order of trigger time.
//
// @param request - ListTasksRequest
//
// @return ListTasksResponse
func (client *Client) ListTasks(name *string, request *ListTasksRequest) (_result *ListTasksResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListTasksResponse{}
	_body, _err := client.ListTasksWithOptions(name, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists sessions.
//
// Description:
//
// Lists sessions.
//
// @param tmpReq - ListThreadsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListThreadsResponse
func (client *Client) ListThreadsWithOptions(name *string, tmpReq *ListThreadsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListThreadsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListThreadsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Filter) {
		request.FilterShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Filter, dara.String("filter"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.FilterShrink) {
		query["filter"] = request.FilterShrink
	}

	if !dara.IsNil(request.IncludeMission) {
		query["includeMission"] = request.IncludeMission
	}

	if !dara.IsNil(request.MaxResults) {
		query["maxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["nextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Status) {
		query["status"] = request.Status
	}

	if !dara.IsNil(request.ThreadId) {
		query["threadId"] = request.ThreadId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListThreads"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/threads"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListThreadsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists sessions.
//
// Description:
//
// Lists sessions.
//
// @param request - ListThreadsRequest
//
// @return ListThreadsResponse
func (client *Client) ListThreads(name *string, request *ListThreadsRequest) (_result *ListThreadsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListThreadsResponse{}
	_body, _err := client.ListThreadsWithOptions(name, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Triggers a recheck of the environment agent extension.
//
// Description:
//
// Notifies the machine to immediately reconnect to the specified environment agent extension, refresh the tool catalog, and report the latest status.
//
// @param request - RecheckSatelliteExtensionRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RecheckSatelliteExtensionResponse
func (client *Client) RecheckSatelliteExtensionWithOptions(name *string, satelliteId *string, extensionName *string, request *RecheckSatelliteExtensionRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RecheckSatelliteExtensionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("RecheckSatelliteExtension"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/satellites/" + dara.PercentEncode(dara.StringValue(satelliteId)) + "/extension/" + dara.PercentEncode(dara.StringValue(extensionName)) + "/recheck"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &RecheckSatelliteExtensionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Triggers a recheck of the environment agent extension.
//
// Description:
//
// Notifies the machine to immediately reconnect to the specified environment agent extension, refresh the tool catalog, and report the latest status.
//
// @param request - RecheckSatelliteExtensionRequest
//
// @return RecheckSatelliteExtensionResponse
func (client *Client) RecheckSatelliteExtension(name *string, satelliteId *string, extensionName *string, request *RecheckSatelliteExtensionRequest) (_result *RecheckSatelliteExtensionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &RecheckSatelliteExtensionResponse{}
	_body, _err := client.RecheckSatelliteExtensionWithOptions(name, satelliteId, extensionName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Runs a Mission blueprint.
//
// Description:
//
// Immediately triggers a task execution for an enabled blueprint under the specified Mission and returns the generated session ID and task ID.
//
// @param request - RunMissionTaskRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RunMissionTaskResponse
func (client *Client) RunMissionTaskWithOptions(name *string, blueprintId *string, request *RunMissionTaskRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RunMissionTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("RunMissionTask"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/mission/" + dara.PercentEncode(dara.StringValue(name)) + "/blueprint/" + dara.PercentEncode(dara.StringValue(blueprintId)) + "/run"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &RunMissionTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Runs a Mission blueprint.
//
// Description:
//
// Immediately triggers a task execution for an enabled blueprint under the specified Mission and returns the generated session ID and task ID.
//
// @param request - RunMissionTaskRequest
//
// @return RunMissionTaskResponse
func (client *Client) RunMissionTask(name *string, blueprintId *string, request *RunMissionTaskRequest) (_result *RunMissionTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &RunMissionTaskResponse{}
	_body, _err := client.RunMissionTaskWithOptions(name, blueprintId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Dissociates a machine from an environment agent.
//
// Description:
//
// Dissociates a specified machine from an environment agent.
//
// @param request - UnbindSatelliteMachineRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UnbindSatelliteMachineResponse
func (client *Client) UnbindSatelliteMachineWithOptions(name *string, satelliteId *string, machineId *string, request *UnbindSatelliteMachineRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UnbindSatelliteMachineResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("UnbindSatelliteMachine"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/satellites/" + dara.PercentEncode(dara.StringValue(satelliteId)) + "/machine/" + dara.PercentEncode(dara.StringValue(machineId))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UnbindSatelliteMachineResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Dissociates a machine from an environment agent.
//
// Description:
//
// Dissociates a specified machine from an environment agent.
//
// @param request - UnbindSatelliteMachineRequest
//
// @return UnbindSatelliteMachineResponse
func (client *Client) UnbindSatelliteMachine(name *string, satelliteId *string, machineId *string, request *UnbindSatelliteMachineRequest) (_result *UnbindSatelliteMachineResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UnbindSatelliteMachineResponse{}
	_body, _err := client.UnbindSatelliteMachineWithOptions(name, satelliteId, machineId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a digital employee.
//
// Description:
//
// Updates a digital employee.
//
// @param request - UpdateDigitalEmployeeRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDigitalEmployeeResponse
func (client *Client) UpdateDigitalEmployeeWithOptions(name *string, request *UpdateDigitalEmployeeRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateDigitalEmployeeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Attributes) {
		body["attributes"] = request.Attributes
	}

	if !dara.IsNil(request.DefaultRule) {
		body["defaultRule"] = request.DefaultRule
	}

	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DisplayName) {
		body["displayName"] = request.DisplayName
	}

	if !dara.IsNil(request.Knowledges) {
		body["knowledges"] = request.Knowledges
	}

	if !dara.IsNil(request.RoleArn) {
		body["roleArn"] = request.RoleArn
	}

	if !dara.IsNil(request.SandboxNetworkPolicy) {
		body["sandboxNetworkPolicy"] = request.SandboxNetworkPolicy
	}

	if !dara.IsNil(request.ToolPolicy) {
		body["toolPolicy"] = request.ToolPolicy
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDigitalEmployee"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digital-employee/" + dara.PercentEncode(dara.StringValue(name))),
		Method:      dara.String("PATCH"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDigitalEmployeeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a digital employee.
//
// Description:
//
// Updates a digital employee.
//
// @param request - UpdateDigitalEmployeeRequest
//
// @return UpdateDigitalEmployeeResponse
func (client *Client) UpdateDigitalEmployee(name *string, request *UpdateDigitalEmployeeRequest) (_result *UpdateDigitalEmployeeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateDigitalEmployeeResponse{}
	_body, _err := client.UpdateDigitalEmployeeWithOptions(name, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a skill for a digital employee.
//
// Description:
//
// This operation updates a skill for a specified digital employee.
//
// @param request - UpdateDigitalEmployeeSkillRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDigitalEmployeeSkillResponse
func (client *Client) UpdateDigitalEmployeeSkillWithOptions(name *string, skillName *string, request *UpdateDigitalEmployeeSkillRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateDigitalEmployeeSkillResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DisplayName) {
		body["displayName"] = request.DisplayName
	}

	if !dara.IsNil(request.Enable) {
		body["enable"] = request.Enable
	}

	if !dara.IsNil(request.Files) {
		body["files"] = request.Files
	}

	if !dara.IsNil(request.Remark) {
		body["remark"] = request.Remark
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDigitalEmployeeSkill"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/skill/" + dara.PercentEncode(dara.StringValue(skillName))),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDigitalEmployeeSkillResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a skill for a digital employee.
//
// Description:
//
// This operation updates a skill for a specified digital employee.
//
// @param request - UpdateDigitalEmployeeSkillRequest
//
// @return UpdateDigitalEmployeeSkillResponse
func (client *Client) UpdateDigitalEmployeeSkill(name *string, skillName *string, request *UpdateDigitalEmployeeSkillRequest) (_result *UpdateDigitalEmployeeSkillResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateDigitalEmployeeSkillResponse{}
	_body, _err := client.UpdateDigitalEmployeeSkillWithOptions(name, skillName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the UModel of a digital human.
//
// @param request - UpdateDigitalEmployeeUmodelRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDigitalEmployeeUmodelResponse
func (client *Client) UpdateDigitalEmployeeUmodelWithOptions(name *string, request *UpdateDigitalEmployeeUmodelRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateDigitalEmployeeUmodelResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDigitalEmployeeUmodel"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/umodel"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDigitalEmployeeUmodelResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the UModel of a digital human.
//
// @param request - UpdateDigitalEmployeeUmodelRequest
//
// @return UpdateDigitalEmployeeUmodelResponse
func (client *Client) UpdateDigitalEmployeeUmodel(name *string, request *UpdateDigitalEmployeeUmodelRequest) (_result *UpdateDigitalEmployeeUmodelResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateDigitalEmployeeUmodelResponse{}
	_body, _err := client.UpdateDigitalEmployeeUmodelWithOptions(name, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates an MCP service.
//
// Description:
//
// Updates the configuration of an MCP service.
//
// @param request - UpdateMcpServiceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateMcpServiceResponse
func (client *Client) UpdateMcpServiceWithOptions(name *string, mcpServiceName *string, request *UpdateMcpServiceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateMcpServiceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Connection) {
		body["connection"] = request.Connection
	}

	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DisplayName) {
		body["displayName"] = request.DisplayName
	}

	if !dara.IsNil(request.Enable) {
		body["enable"] = request.Enable
	}

	if !dara.IsNil(request.Network) {
		body["network"] = request.Network
	}

	if !dara.IsNil(request.Tools) {
		body["tools"] = request.Tools
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateMcpService"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/mcpService/" + dara.PercentEncode(dara.StringValue(mcpServiceName))),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateMcpServiceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates an MCP service.
//
// Description:
//
// Updates the configuration of an MCP service.
//
// @param request - UpdateMcpServiceRequest
//
// @return UpdateMcpServiceResponse
func (client *Client) UpdateMcpService(name *string, mcpServiceName *string, request *UpdateMcpServiceRequest) (_result *UpdateMcpServiceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateMcpServiceResponse{}
	_body, _err := client.UpdateMcpServiceWithOptions(name, mcpServiceName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the configuration of a specified mission.
//
// Description:
//
// Updates the display name, description, enablement status, scheduling blueprint, runtime configuration, and notification configuration of a specified mission. Top-level configuration objects and subfields under configuration that are not provided retain their original values. The digitalEmployeeName and variables fields cannot be modified.
//
// @param request - UpdateMissionRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateMissionResponse
func (client *Client) UpdateMissionWithOptions(name *string, request *UpdateMissionRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateMissionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Blueprint) {
		body["blueprint"] = request.Blueprint
	}

	if !dara.IsNil(request.Configuration) {
		body["configuration"] = request.Configuration
	}

	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DigitalEmployeeName) {
		body["digitalEmployeeName"] = request.DigitalEmployeeName
	}

	if !dara.IsNil(request.DisplayName) {
		body["displayName"] = request.DisplayName
	}

	if !dara.IsNil(request.Enabled) {
		body["enabled"] = request.Enabled
	}

	if !dara.IsNil(request.Notification) {
		body["notification"] = request.Notification
	}

	if !dara.IsNil(request.NotificationPolicy) {
		body["notificationPolicy"] = request.NotificationPolicy
	}

	if !dara.IsNil(request.Variables) {
		body["variables"] = request.Variables
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateMission"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/mission/" + dara.PercentEncode(dara.StringValue(name))),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateMissionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the configuration of a specified mission.
//
// Description:
//
// Updates the display name, description, enablement status, scheduling blueprint, runtime configuration, and notification configuration of a specified mission. Top-level configuration objects and subfields under configuration that are not provided retain their original values. The digitalEmployeeName and variables fields cannot be modified.
//
// @param request - UpdateMissionRequest
//
// @return UpdateMissionResponse
func (client *Client) UpdateMission(name *string, request *UpdateMissionRequest) (_result *UpdateMissionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateMissionResponse{}
	_body, _err := client.UpdateMissionWithOptions(name, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the name and description of an environment agent.
//
// Description:
//
// Modifies the name or description of a specified environment agent. Fields that are not specified remain unchanged.
//
// @param request - UpdateSatelliteRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateSatelliteResponse
func (client *Client) UpdateSatelliteWithOptions(name *string, satelliteId *string, request *UpdateSatelliteRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateSatelliteResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.SatelliteName) {
		body["satelliteName"] = request.SatelliteName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateSatellite"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/satellites/" + dara.PercentEncode(dara.StringValue(satelliteId))),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateSatelliteResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the name and description of an environment agent.
//
// Description:
//
// Modifies the name or description of a specified environment agent. Fields that are not specified remain unchanged.
//
// @param request - UpdateSatelliteRequest
//
// @return UpdateSatelliteResponse
func (client *Client) UpdateSatellite(name *string, satelliteId *string, request *UpdateSatelliteRequest) (_result *UpdateSatelliteResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateSatelliteResponse{}
	_body, _err := client.UpdateSatelliteWithOptions(name, satelliteId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the entire configuration of a satellite extension.
//
// Description:
//
// Replaces the entire configuration and tool policies of a specified satellite extension. Optional fields that are not provided are restored to their default values.
//
// @param request - UpdateSatelliteExtensionRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateSatelliteExtensionResponse
func (client *Client) UpdateSatelliteExtensionWithOptions(name *string, satelliteId *string, extensionName *string, request *UpdateSatelliteExtensionRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateSatelliteExtensionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DefaultToolMode) {
		body["defaultToolMode"] = request.DefaultToolMode
	}

	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.DisplayName) {
		body["displayName"] = request.DisplayName
	}

	if !dara.IsNil(request.Enabled) {
		body["enabled"] = request.Enabled
	}

	if !dara.IsNil(request.ExtensionName) {
		body["extensionName"] = request.ExtensionName
	}

	if !dara.IsNil(request.Mcp) {
		body["mcp"] = request.Mcp
	}

	if !dara.IsNil(request.ToolPolicies) {
		body["toolPolicies"] = request.ToolPolicies
	}

	if !dara.IsNil(request.Type) {
		body["type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateSatelliteExtension"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/satellites/" + dara.PercentEncode(dara.StringValue(satelliteId)) + "/extension/" + dara.PercentEncode(dara.StringValue(extensionName))),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateSatelliteExtensionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the entire configuration of a satellite extension.
//
// Description:
//
// Replaces the entire configuration and tool policies of a specified satellite extension. Optional fields that are not provided are restored to their default values.
//
// @param request - UpdateSatelliteExtensionRequest
//
// @return UpdateSatelliteExtensionResponse
func (client *Client) UpdateSatelliteExtension(name *string, satelliteId *string, extensionName *string, request *UpdateSatelliteExtensionRequest) (_result *UpdateSatelliteExtensionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateSatelliteExtensionResponse{}
	_body, _err := client.UpdateSatelliteExtensionWithOptions(name, satelliteId, extensionName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a session.
//
// Description:
//
// Updates a session.
//
// @param request - UpdateThreadRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateThreadResponse
func (client *Client) UpdateThreadWithOptions(name *string, threadId *string, request *UpdateThreadRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateThreadResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Attributes) {
		body["attributes"] = request.Attributes
	}

	if !dara.IsNil(request.Status) {
		body["status"] = request.Status
	}

	if !dara.IsNil(request.Title) {
		body["title"] = request.Title
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateThread"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/thread/" + dara.PercentEncode(dara.StringValue(threadId))),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateThreadResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a session.
//
// Description:
//
// Updates a session.
//
// @param request - UpdateThreadRequest
//
// @return UpdateThreadResponse
func (client *Client) UpdateThread(name *string, threadId *string, request *UpdateThreadRequest) (_result *UpdateThreadResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateThreadResponse{}
	_body, _err := client.UpdateThreadWithOptions(name, threadId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates or updates a public schema reference for a digital employee UModel.
//
// @param request - UpsertDigitalEmployeeUmodelCommonSchemaRefRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpsertDigitalEmployeeUmodelCommonSchemaRefResponse
func (client *Client) UpsertDigitalEmployeeUmodelCommonSchemaRefWithOptions(name *string, group *string, request *UpsertDigitalEmployeeUmodelCommonSchemaRefRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpsertDigitalEmployeeUmodelCommonSchemaRefResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Version) {
		body["version"] = request.Version
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpsertDigitalEmployeeUmodelCommonSchemaRef"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/digitalEmployee/" + dara.PercentEncode(dara.StringValue(name)) + "/umodel/commonSchemaRefs/" + dara.PercentEncode(dara.StringValue(group))),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpsertDigitalEmployeeUmodelCommonSchemaRefResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates or updates a public schema reference for a digital employee UModel.
//
// @param request - UpsertDigitalEmployeeUmodelCommonSchemaRefRequest
//
// @return UpsertDigitalEmployeeUmodelCommonSchemaRefResponse
func (client *Client) UpsertDigitalEmployeeUmodelCommonSchemaRef(name *string, group *string, request *UpsertDigitalEmployeeUmodelCommonSchemaRefRequest) (_result *UpsertDigitalEmployeeUmodelCommonSchemaRefResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpsertDigitalEmployeeUmodelCommonSchemaRefResponse{}
	_body, _err := client.UpsertDigitalEmployeeUmodelCommonSchemaRefWithOptions(name, group, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) createChatWithSSE_opYieldFunc(_yield chan *CreateChatResponse, _yieldErr chan error, request *CreateChatRequest, headers map[string]*string, runtime *dara.RuntimeOptions) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err := request.Validate()
		if _err != nil {
			_yieldErr <- _err
			return
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Action) {
		body["action"] = request.Action
	}

	if !dara.IsNil(request.DigitalEmployeeName) {
		body["digitalEmployeeName"] = request.DigitalEmployeeName
	}

	if !dara.IsNil(request.Messages) {
		body["messages"] = request.Messages
	}

	if !dara.IsNil(request.ThreadId) {
		body["threadId"] = request.ThreadId
	}

	if !dara.IsNil(request.Variables) {
		body["variables"] = request.Variables
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateChat"),
		Version:     dara.String("2026-04-28"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/chat"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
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
