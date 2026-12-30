// This file is auto-generated, don't edit it. Thanks.
package client

import (
	gatewayclient "github.com/alibabacloud-go/alibabacloud-gateway-pop/client"
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	openapiutil "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	"github.com/alibabacloud-go/tea/dara"
	_uaReflect "reflect"
	_uaDebug "runtime/debug"
	_uaStrings "strings"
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
	_endpointSource := dara.StringValue(client.Endpoint)
	client.ProductId = dara.String("emr-serverless-spark")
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
	client.Endpoint, _err = client.GetEndpoint(dara.String("emr-serverless-spark"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
	if _err != nil {
		return _err
	}

	if client.AttributeMap != nil && client.AttributeMap.Key != nil {
		client.AttributeMap.Key["productVersion"] = dara.String(_darabonbaProductVersion)
		if dara.StringValue(client.Endpoint) == "" {
			client.AttributeMap.Key["endpointSource"] = dara.String("u")
		} else if dara.StringValue(client.Endpoint) != _endpointSource {
			client.AttributeMap.Key["endpointSource"] = dara.String("l")
		} else {
			client.AttributeMap.Key["endpointSource"] = dara.String("p")
		}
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
// Activates the AI center.
//
// @param request - ActivateAICenterRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ActivateAICenterResponse
func (client *Client) ActivateAICenterWithOptions(workspaceId *string, request *ActivateAICenterRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ActivateAICenterResponse, _err error) {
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
		Action:      dara.String("ActivateAICenter"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/activateaicenter"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ActivateAICenterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Activates the AI center.
//
// @param request - ActivateAICenterRequest
//
// @return ActivateAICenterResponse
func (client *Client) ActivateAICenter(workspaceId *string, request *ActivateAICenterRequest) (_result *ActivateAICenterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ActivateAICenterResponse{}
	_body, _err := client.ActivateAICenterWithOptions(workspaceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Invokes AddMembers to add Resource Access Management (RAM) users or RAM roles to a workspace as new members.
//
// @param request - AddMembersRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddMembersResponse
func (client *Client) AddMembersWithOptions(request *AddMembersRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *AddMembersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.MemberArns) {
		body["memberArns"] = request.MemberArns
	}

	if !dara.IsNil(request.WorkspaceId) {
		body["workspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddMembers"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/auth/members"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &AddMembersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Invokes AddMembers to add Resource Access Management (RAM) users or RAM roles to a workspace as new members.
//
// @param request - AddMembersRequest
//
// @return AddMembersResponse
func (client *Client) AddMembers(request *AddMembersRequest) (_result *AddMembersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &AddMembersResponse{}
	_body, _err := client.AddMembersWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Terminates a running Spark job.
//
// @param request - CancelJobRunRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CancelJobRunResponse
func (client *Client) CancelJobRunWithOptions(workspaceId *string, jobRunId *string, request *CancelJobRunRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CancelJobRunResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CancelJobRun"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/jobRuns/" + dara.PercentEncode(dara.StringValue(jobRunId))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CancelJobRunResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Terminates a running Spark job.
//
// @param request - CancelJobRunRequest
//
// @return CancelJobRunResponse
func (client *Client) CancelJobRun(workspaceId *string, jobRunId *string, request *CancelJobRunRequest) (_result *CancelJobRunResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CancelJobRunResponse{}
	_body, _err := client.CancelJobRunWithOptions(workspaceId, jobRunId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Cancels a Spark application submitted by Kyuubi.
//
// @param request - CancelKyuubiSparkApplicationRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CancelKyuubiSparkApplicationResponse
func (client *Client) CancelKyuubiSparkApplicationWithOptions(workspaceId *string, kyuubiServiceId *string, applicationId *string, request *CancelKyuubiSparkApplicationRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CancelKyuubiSparkApplicationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CancelKyuubiSparkApplication"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/kyuubi/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/" + dara.PercentEncode(dara.StringValue(kyuubiServiceId)) + "/application/" + dara.PercentEncode(dara.StringValue(applicationId))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CancelKyuubiSparkApplicationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Cancels a Spark application submitted by Kyuubi.
//
// @param request - CancelKyuubiSparkApplicationRequest
//
// @return CancelKyuubiSparkApplicationResponse
func (client *Client) CancelKyuubiSparkApplication(workspaceId *string, kyuubiServiceId *string, applicationId *string, request *CancelKyuubiSparkApplicationRequest) (_result *CancelKyuubiSparkApplicationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CancelKyuubiSparkApplicationResponse{}
	_body, _err := client.CancelKyuubiSparkApplicationWithOptions(workspaceId, kyuubiServiceId, applicationId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Stops a Ray job.
//
// @param request - CancelRayJobRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CancelRayJobResponse
func (client *Client) CancelRayJobWithOptions(workspaceId *string, submissionId *string, request *CancelRayJobRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CancelRayJobResponse, _err error) {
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
		Action:      dara.String("CancelRayJob"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/rayJob/" + dara.PercentEncode(dara.StringValue(submissionId)) + "/cancel"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CancelRayJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Stops a Ray job.
//
// @param request - CancelRayJobRequest
//
// @return CancelRayJobResponse
func (client *Client) CancelRayJob(workspaceId *string, submissionId *string, request *CancelRayJobRequest) (_result *CancelRayJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CancelRayJobResponse{}
	_body, _err := client.CancelRayJobWithOptions(workspaceId, submissionId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the resource group of an instance.
//
// @param request - ChangeResourceGroupRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ChangeResourceGroupResponse
func (client *Client) ChangeResourceGroupWithOptions(request *ChangeResourceGroupRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ChangeResourceGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["resourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.ResourceId) {
		query["resourceId"] = request.ResourceId
	}

	if !dara.IsNil(request.ResourceType) {
		query["resourceType"] = request.ResourceType
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ChangeResourceGroup"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/changeResourceGroup"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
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
// Updates the resource group of an instance.
//
// @param request - ChangeResourceGroupRequest
//
// @return ChangeResourceGroupResponse
func (client *Client) ChangeResourceGroup(request *ChangeResourceGroupRequest) (_result *ChangeResourceGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ChangeResourceGroupResponse{}
	_body, _err := client.ChangeResourceGroupWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a Kyuubi Gateway.
//
// @param request - CreateKyuubiServiceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateKyuubiServiceResponse
func (client *Client) CreateKyuubiServiceWithOptions(workspaceId *string, request *CreateKyuubiServiceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateKyuubiServiceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ComputeInstance) {
		body["computeInstance"] = request.ComputeInstance
	}

	if !dara.IsNil(request.KyuubiConfigs) {
		body["kyuubiConfigs"] = request.KyuubiConfigs
	}

	if !dara.IsNil(request.KyuubiReleaseVersion) {
		body["kyuubiReleaseVersion"] = request.KyuubiReleaseVersion
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.PublicEndpointEnabled) {
		body["publicEndpointEnabled"] = request.PublicEndpointEnabled
	}

	if !dara.IsNil(request.Queue) {
		body["queue"] = request.Queue
	}

	if !dara.IsNil(request.ReleaseVersion) {
		body["releaseVersion"] = request.ReleaseVersion
	}

	if !dara.IsNil(request.Replica) {
		body["replica"] = request.Replica
	}

	if !dara.IsNil(request.SparkConfigs) {
		body["sparkConfigs"] = request.SparkConfigs
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateKyuubiService"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/kyuubi/" + dara.PercentEncode(dara.StringValue(workspaceId))),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateKyuubiServiceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a Kyuubi Gateway.
//
// @param request - CreateKyuubiServiceRequest
//
// @return CreateKyuubiServiceResponse
func (client *Client) CreateKyuubiService(workspaceId *string, request *CreateKyuubiServiceRequest) (_result *CreateKyuubiServiceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateKyuubiServiceResponse{}
	_body, _err := client.CreateKyuubiServiceWithOptions(workspaceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a Kyuubi Gateway authentication token.
//
// @param request - CreateKyuubiTokenRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateKyuubiTokenResponse
func (client *Client) CreateKyuubiTokenWithOptions(workspaceId *string, kyuubiServiceId *string, request *CreateKyuubiTokenRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateKyuubiTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AutoExpireConfiguration) {
		body["autoExpireConfiguration"] = request.AutoExpireConfiguration
	}

	if !dara.IsNil(request.MemberArns) {
		body["memberArns"] = request.MemberArns
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.SparkRole) {
		body["sparkRole"] = request.SparkRole
	}

	if !dara.IsNil(request.Token) {
		body["token"] = request.Token
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateKyuubiToken"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/kyuubiService/" + dara.PercentEncode(dara.StringValue(kyuubiServiceId)) + "/token"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateKyuubiTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a Kyuubi Gateway authentication token.
//
// @param request - CreateKyuubiTokenRequest
//
// @return CreateKyuubiTokenResponse
func (client *Client) CreateKyuubiToken(workspaceId *string, kyuubiServiceId *string, request *CreateKyuubiTokenRequest) (_result *CreateKyuubiTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateKyuubiTokenResponse{}
	_body, _err := client.CreateKyuubiTokenWithOptions(workspaceId, kyuubiServiceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a Livy compute.
//
// @param request - CreateLivyComputeRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateLivyComputeResponse
func (client *Client) CreateLivyComputeWithOptions(workspaceBizId *string, request *CreateLivyComputeRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateLivyComputeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AuthType) {
		body["authType"] = request.AuthType
	}

	if !dara.IsNil(request.AutoStartConfiguration) {
		body["autoStartConfiguration"] = request.AutoStartConfiguration
	}

	if !dara.IsNil(request.AutoStopConfiguration) {
		body["autoStopConfiguration"] = request.AutoStopConfiguration
	}

	if !dara.IsNil(request.CpuLimit) {
		body["cpuLimit"] = request.CpuLimit
	}

	if !dara.IsNil(request.DisplayReleaseVersion) {
		body["displayReleaseVersion"] = request.DisplayReleaseVersion
	}

	if !dara.IsNil(request.EnablePublic) {
		body["enablePublic"] = request.EnablePublic
	}

	if !dara.IsNil(request.EnvironmentId) {
		body["environmentId"] = request.EnvironmentId
	}

	if !dara.IsNil(request.Fusion) {
		body["fusion"] = request.Fusion
	}

	if !dara.IsNil(request.LivyReleaseVersion) {
		body["livyReleaseVersion"] = request.LivyReleaseVersion
	}

	if !dara.IsNil(request.LivyServerConf) {
		body["livyServerConf"] = request.LivyServerConf
	}

	if !dara.IsNil(request.LivyVersion) {
		body["livyVersion"] = request.LivyVersion
	}

	if !dara.IsNil(request.MemoryLimit) {
		body["memoryLimit"] = request.MemoryLimit
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.NetworkName) {
		body["networkName"] = request.NetworkName
	}

	if !dara.IsNil(request.QueueName) {
		body["queueName"] = request.QueueName
	}

	if !dara.IsNil(request.ReleaseVersion) {
		body["releaseVersion"] = request.ReleaseVersion
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateLivyCompute"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/interactive/v1/workspace/" + dara.PercentEncode(dara.StringValue(workspaceBizId)) + "/livycompute"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateLivyComputeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a Livy compute.
//
// @param request - CreateLivyComputeRequest
//
// @return CreateLivyComputeResponse
func (client *Client) CreateLivyCompute(workspaceBizId *string, request *CreateLivyComputeRequest) (_result *CreateLivyComputeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateLivyComputeResponse{}
	_body, _err := client.CreateLivyComputeWithOptions(workspaceBizId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a token for Livy Gateway.
//
// @param request - CreateLivyComputeTokenRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateLivyComputeTokenResponse
func (client *Client) CreateLivyComputeTokenWithOptions(workspaceBizId *string, livyComputeId *string, request *CreateLivyComputeTokenRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateLivyComputeTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AutoExpireConfiguration) {
		body["autoExpireConfiguration"] = request.AutoExpireConfiguration
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.Token) {
		body["token"] = request.Token
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateLivyComputeToken"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/interactive/v1/workspace/" + dara.PercentEncode(dara.StringValue(workspaceBizId)) + "/livycompute/" + dara.PercentEncode(dara.StringValue(livyComputeId)) + "/token"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateLivyComputeTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a token for Livy Gateway.
//
// @param request - CreateLivyComputeTokenRequest
//
// @return CreateLivyComputeTokenResponse
func (client *Client) CreateLivyComputeToken(workspaceBizId *string, livyComputeId *string, request *CreateLivyComputeTokenRequest) (_result *CreateLivyComputeTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateLivyComputeTokenResponse{}
	_body, _err := client.CreateLivyComputeTokenWithOptions(workspaceBizId, livyComputeId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates network connectivity.
//
// @param request - CreateNetworkServiceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateNetworkServiceResponse
func (client *Client) CreateNetworkServiceWithOptions(workspaceId *string, request *CreateNetworkServiceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateNetworkServiceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["clientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.SecurityGroupId) {
		body["securityGroupId"] = request.SecurityGroupId
	}

	if !dara.IsNil(request.Type) {
		body["type"] = request.Type
	}

	if !dara.IsNil(request.VpcId) {
		body["vpcId"] = request.VpcId
	}

	if !dara.IsNil(request.VswitchIds) {
		body["vswitchIds"] = request.VswitchIds
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateNetworkService"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/networkServices"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateNetworkServiceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates network connectivity.
//
// @param request - CreateNetworkServiceRequest
//
// @return CreateNetworkServiceResponse
func (client *Client) CreateNetworkService(workspaceId *string, request *CreateNetworkServiceRequest) (_result *CreateNetworkServiceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateNetworkServiceResponse{}
	_body, _err := client.CreateNetworkServiceWithOptions(workspaceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a workflow definition.
//
// @param tmpReq - CreateProcessDefinitionWithScheduleRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateProcessDefinitionWithScheduleResponse
func (client *Client) CreateProcessDefinitionWithScheduleWithOptions(bizId *string, tmpReq *CreateProcessDefinitionWithScheduleRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateProcessDefinitionWithScheduleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateProcessDefinitionWithScheduleShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.GlobalParams) {
		request.GlobalParamsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.GlobalParams, dara.String("globalParams"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Schedule) {
		request.ScheduleShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Schedule, dara.String("schedule"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Tags) {
		request.TagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tags, dara.String("tags"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.TaskDefinitionJson) {
		request.TaskDefinitionJsonShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TaskDefinitionJson, dara.String("taskDefinitionJson"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.TaskRelationJson) {
		request.TaskRelationJsonShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TaskRelationJson, dara.String("taskRelationJson"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AlertEmailAddress) {
		query["alertEmailAddress"] = request.AlertEmailAddress
	}

	if !dara.IsNil(request.Description) {
		query["description"] = request.Description
	}

	if !dara.IsNil(request.ExecutionType) {
		query["executionType"] = request.ExecutionType
	}

	if !dara.IsNil(request.GlobalParamsShrink) {
		query["globalParams"] = request.GlobalParamsShrink
	}

	if !dara.IsNil(request.Name) {
		query["name"] = request.Name
	}

	if !dara.IsNil(request.ProductNamespace) {
		query["productNamespace"] = request.ProductNamespace
	}

	if !dara.IsNil(request.Publish) {
		query["publish"] = request.Publish
	}

	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceQueue) {
		query["resourceQueue"] = request.ResourceQueue
	}

	if !dara.IsNil(request.RetryTimes) {
		query["retryTimes"] = request.RetryTimes
	}

	if !dara.IsNil(request.RunAs) {
		query["runAs"] = request.RunAs
	}

	if !dara.IsNil(request.ScheduleShrink) {
		query["schedule"] = request.ScheduleShrink
	}

	if !dara.IsNil(request.TagsShrink) {
		query["tags"] = request.TagsShrink
	}

	if !dara.IsNil(request.TaskDefinitionJsonShrink) {
		query["taskDefinitionJson"] = request.TaskDefinitionJsonShrink
	}

	if !dara.IsNil(request.TaskParallelism) {
		query["taskParallelism"] = request.TaskParallelism
	}

	if !dara.IsNil(request.TaskRelationJsonShrink) {
		query["taskRelationJson"] = request.TaskRelationJsonShrink
	}

	if !dara.IsNil(request.Timeout) {
		query["timeout"] = request.Timeout
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateProcessDefinitionWithSchedule"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/dolphinscheduler/projects/" + dara.PercentEncode(dara.StringValue(bizId)) + "/process-definition"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateProcessDefinitionWithScheduleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a workflow definition.
//
// @param request - CreateProcessDefinitionWithScheduleRequest
//
// @return CreateProcessDefinitionWithScheduleResponse
func (client *Client) CreateProcessDefinitionWithSchedule(bizId *string, request *CreateProcessDefinitionWithScheduleRequest) (_result *CreateProcessDefinitionWithScheduleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateProcessDefinitionWithScheduleResponse{}
	_body, _err := client.CreateProcessDefinitionWithScheduleWithOptions(bizId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a Ray cluster.
//
// @param request - CreateRayClusterRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateRayClusterResponse
func (client *Client) CreateRayClusterWithOptions(workspaceId *string, request *CreateRayClusterRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateRayClusterResponse, _err error) {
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

	if !dara.IsNil(request.DisplayReleaseVersion) {
		body["displayReleaseVersion"] = request.DisplayReleaseVersion
	}

	if !dara.IsNil(request.EnableMetricsUpload) {
		body["enableMetricsUpload"] = request.EnableMetricsUpload
	}

	if !dara.IsNil(request.ExtraParam) {
		body["extraParam"] = request.ExtraParam
	}

	if !dara.IsNil(request.HeadSpec) {
		body["headSpec"] = request.HeadSpec
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.NetworkServiceName) {
		body["networkServiceName"] = request.NetworkServiceName
	}

	if !dara.IsNil(request.SlsLogStore) {
		body["slsLogStore"] = request.SlsLogStore
	}

	if !dara.IsNil(request.SlsProject) {
		body["slsProject"] = request.SlsProject
	}

	if !dara.IsNil(request.VolumeIds) {
		body["volumeIds"] = request.VolumeIds
	}

	if !dara.IsNil(request.WorkerSpec) {
		body["workerSpec"] = request.WorkerSpec
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateRayCluster"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/rayCluster"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateRayClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a Ray cluster.
//
// @param request - CreateRayClusterRequest
//
// @return CreateRayClusterResponse
func (client *Client) CreateRayCluster(workspaceId *string, request *CreateRayClusterRequest) (_result *CreateRayClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateRayClusterResponse{}
	_body, _err := client.CreateRayClusterWithOptions(workspaceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a ciphertext.
//
// @param request - CreateSecretValueRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSecretValueResponse
func (client *Client) CreateSecretValueWithOptions(workspaceId *string, request *CreateSecretValueRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateSecretValueResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Comment) {
		body["comment"] = request.Comment
	}

	if !dara.IsNil(request.Content) {
		body["content"] = request.Content
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSecretValue"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/secret"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSecretValueResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a ciphertext.
//
// @param request - CreateSecretValueRequest
//
// @return CreateSecretValueResponse
func (client *Client) CreateSecretValue(workspaceId *string, request *CreateSecretValueRequest) (_result *CreateSecretValueResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateSecretValueResponse{}
	_body, _err := client.CreateSecretValueWithOptions(workspaceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a session.
//
// @param request - CreateSessionClusterRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSessionClusterResponse
func (client *Client) CreateSessionClusterWithOptions(workspaceId *string, request *CreateSessionClusterRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateSessionClusterResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationConfigs) {
		body["applicationConfigs"] = request.ApplicationConfigs
	}

	if !dara.IsNil(request.AutoStartConfiguration) {
		body["autoStartConfiguration"] = request.AutoStartConfiguration
	}

	if !dara.IsNil(request.AutoStopConfiguration) {
		body["autoStopConfiguration"] = request.AutoStopConfiguration
	}

	if !dara.IsNil(request.ClientToken) {
		body["clientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DisplayReleaseVersion) {
		body["displayReleaseVersion"] = request.DisplayReleaseVersion
	}

	if !dara.IsNil(request.EnvId) {
		body["envId"] = request.EnvId
	}

	if !dara.IsNil(request.Fusion) {
		body["fusion"] = request.Fusion
	}

	if !dara.IsNil(request.Kind) {
		body["kind"] = request.Kind
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.PublicEndpointEnabled) {
		body["publicEndpointEnabled"] = request.PublicEndpointEnabled
	}

	if !dara.IsNil(request.QueueName) {
		body["queueName"] = request.QueueName
	}

	if !dara.IsNil(request.ReleaseVersion) {
		body["releaseVersion"] = request.ReleaseVersion
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSessionCluster"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/sessionClusters"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSessionClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a session.
//
// @param request - CreateSessionClusterRequest
//
// @return CreateSessionClusterResponse
func (client *Client) CreateSessionCluster(workspaceId *string, request *CreateSessionClusterRequest) (_result *CreateSessionClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateSessionClusterResponse{}
	_body, _err := client.CreateSessionClusterWithOptions(workspaceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a SQL query.
//
// @param request - CreateSqlStatementRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSqlStatementResponse
func (client *Client) CreateSqlStatementWithOptions(workspaceId *string, request *CreateSqlStatementRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateSqlStatementResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.CodeContent) {
		body["codeContent"] = request.CodeContent
	}

	if !dara.IsNil(request.DefaultCatalog) {
		body["defaultCatalog"] = request.DefaultCatalog
	}

	if !dara.IsNil(request.DefaultDatabase) {
		body["defaultDatabase"] = request.DefaultDatabase
	}

	if !dara.IsNil(request.Limit) {
		body["limit"] = request.Limit
	}

	if !dara.IsNil(request.SqlComputeId) {
		body["sqlComputeId"] = request.SqlComputeId
	}

	if !dara.IsNil(request.TaskBizId) {
		body["taskBizId"] = request.TaskBizId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSqlStatement"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/interactive/v1/workspace/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/statement"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSqlStatementResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a SQL query.
//
// @param request - CreateSqlStatementRequest
//
// @return CreateSqlStatementResponse
func (client *Client) CreateSqlStatement(workspaceId *string, request *CreateSqlStatementRequest) (_result *CreateSqlStatementResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateSqlStatementResponse{}
	_body, _err := client.CreateSqlStatementWithOptions(workspaceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a workspace.
//
// @param request - CreateWorkspaceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateWorkspaceResponse
func (client *Client) CreateWorkspaceWithOptions(request *CreateWorkspaceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateWorkspaceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AutoRenew) {
		body["autoRenew"] = request.AutoRenew
	}

	if !dara.IsNil(request.AutoRenewPeriod) {
		body["autoRenewPeriod"] = request.AutoRenewPeriod
	}

	if !dara.IsNil(request.AutoRenewPeriodUnit) {
		body["autoRenewPeriodUnit"] = request.AutoRenewPeriodUnit
	}

	if !dara.IsNil(request.AutoStartSessionCluster) {
		body["autoStartSessionCluster"] = request.AutoStartSessionCluster
	}

	if !dara.IsNil(request.ClientToken) {
		body["clientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.DlfCatalogId) {
		body["dlfCatalogId"] = request.DlfCatalogId
	}

	if !dara.IsNil(request.DlfType) {
		body["dlfType"] = request.DlfType
	}

	if !dara.IsNil(request.Duration) {
		body["duration"] = request.Duration
	}

	if !dara.IsNil(request.GpuSpec) {
		body["gpuSpec"] = request.GpuSpec
	}

	if !dara.IsNil(request.OssBucket) {
		body["ossBucket"] = request.OssBucket
	}

	if !dara.IsNil(request.PaymentDurationUnit) {
		body["paymentDurationUnit"] = request.PaymentDurationUnit
	}

	if !dara.IsNil(request.PaymentType) {
		body["paymentType"] = request.PaymentType
	}

	if !dara.IsNil(request.PromotionOptionNo) {
		body["promotionOptionNo"] = request.PromotionOptionNo
	}

	if !dara.IsNil(request.RamRoleName) {
		body["ramRoleName"] = request.RamRoleName
	}

	if !dara.IsNil(request.ReleaseType) {
		body["releaseType"] = request.ReleaseType
	}

	if !dara.IsNil(request.ResourceGroupId) {
		body["resourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.ResourceSpec) {
		body["resourceSpec"] = request.ResourceSpec
	}

	if !dara.IsNil(request.Tag) {
		body["tag"] = request.Tag
	}

	if !dara.IsNil(request.WorkspaceName) {
		body["workspaceName"] = request.WorkspaceName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateWorkspace"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateWorkspaceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a workspace.
//
// @param request - CreateWorkspaceRequest
//
// @return CreateWorkspaceResponse
func (client *Client) CreateWorkspace(request *CreateWorkspaceRequest) (_result *CreateWorkspaceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateWorkspaceResponse{}
	_body, _err := client.CreateWorkspaceWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a workspace queue.
//
// Description:
//
// Creates a queue in a specified workspace. You can use resourceSpec.exclusive and resourceSpec.minCu to declare exclusivity and reserved capacity for a CPU sub-queue.
//
// @param request - CreateWorkspaceQueueRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateWorkspaceQueueResponse
func (client *Client) CreateWorkspaceQueueWithOptions(request *CreateWorkspaceQueueRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *CreateWorkspaceQueueResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.GpuSpec) {
		body["gpuSpec"] = request.GpuSpec
	}

	if !dara.IsNil(request.InstanceId) {
		body["instanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PaymentType) {
		body["paymentType"] = request.PaymentType
	}

	if !dara.IsNil(request.Preheat) {
		body["preheat"] = request.Preheat
	}

	if !dara.IsNil(request.QueueCategory) {
		body["queueCategory"] = request.QueueCategory
	}

	if !dara.IsNil(request.ResourceSpec) {
		body["resourceSpec"] = request.ResourceSpec
	}

	if !dara.IsNil(request.WorkspaceId) {
		body["workspaceId"] = request.WorkspaceId
	}

	if !dara.IsNil(request.WorkspaceQueueName) {
		body["workspaceQueueName"] = request.WorkspaceQueueName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateWorkspaceQueue"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/queues"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateWorkspaceQueueResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a workspace queue.
//
// Description:
//
// Creates a queue in a specified workspace. You can use resourceSpec.exclusive and resourceSpec.minCu to declare exclusivity and reserved capacity for a CPU sub-queue.
//
// @param request - CreateWorkspaceQueueRequest
//
// @return CreateWorkspaceQueueResponse
func (client *Client) CreateWorkspaceQueue(request *CreateWorkspaceQueueRequest) (_result *CreateWorkspaceQueueResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &CreateWorkspaceQueueResponse{}
	_body, _err := client.CreateWorkspaceQueueWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a Kyuubi gateway.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteKyuubiServiceResponse
func (client *Client) DeleteKyuubiServiceWithOptions(workspaceId *string, kyuubiServiceId *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteKyuubiServiceResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteKyuubiService"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/kyuubi/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/" + dara.PercentEncode(dara.StringValue(kyuubiServiceId))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteKyuubiServiceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a Kyuubi gateway.
//
// @return DeleteKyuubiServiceResponse
func (client *Client) DeleteKyuubiService(workspaceId *string, kyuubiServiceId *string) (_result *DeleteKyuubiServiceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteKyuubiServiceResponse{}
	_body, _err := client.DeleteKyuubiServiceWithOptions(workspaceId, kyuubiServiceId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes the Kyuubi Gateway authentication token.
//
// @param request - DeleteKyuubiTokenRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteKyuubiTokenResponse
func (client *Client) DeleteKyuubiTokenWithOptions(workspaceId *string, kyuubiServiceId *string, tokenId *string, request *DeleteKyuubiTokenRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteKyuubiTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteKyuubiToken"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/kyuubiService/" + dara.PercentEncode(dara.StringValue(kyuubiServiceId)) + "/token/" + dara.PercentEncode(dara.StringValue(tokenId))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteKyuubiTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes the Kyuubi Gateway authentication token.
//
// @param request - DeleteKyuubiTokenRequest
//
// @return DeleteKyuubiTokenResponse
func (client *Client) DeleteKyuubiToken(workspaceId *string, kyuubiServiceId *string, tokenId *string, request *DeleteKyuubiTokenRequest) (_result *DeleteKyuubiTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteKyuubiTokenResponse{}
	_body, _err := client.DeleteKyuubiTokenWithOptions(workspaceId, kyuubiServiceId, tokenId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a Livy gateway.
//
// @param request - DeleteLivyComputeRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteLivyComputeResponse
func (client *Client) DeleteLivyComputeWithOptions(workspaceBizId *string, livyComputeId *string, request *DeleteLivyComputeRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteLivyComputeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteLivyCompute"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/interactive/v1/workspace/" + dara.PercentEncode(dara.StringValue(workspaceBizId)) + "/livycompute/" + dara.PercentEncode(dara.StringValue(livyComputeId))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteLivyComputeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a Livy gateway.
//
// @param request - DeleteLivyComputeRequest
//
// @return DeleteLivyComputeResponse
func (client *Client) DeleteLivyCompute(workspaceBizId *string, livyComputeId *string, request *DeleteLivyComputeRequest) (_result *DeleteLivyComputeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteLivyComputeResponse{}
	_body, _err := client.DeleteLivyComputeWithOptions(workspaceBizId, livyComputeId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a Livy Gateway token.
//
// @param request - DeleteLivyComputeTokenRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteLivyComputeTokenResponse
func (client *Client) DeleteLivyComputeTokenWithOptions(workspaceBizId *string, livyComputeId *string, tokenId *string, request *DeleteLivyComputeTokenRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteLivyComputeTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteLivyComputeToken"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/interactive/v1/workspace/" + dara.PercentEncode(dara.StringValue(workspaceBizId)) + "/livycompute/" + dara.PercentEncode(dara.StringValue(livyComputeId)) + "/token/" + dara.PercentEncode(dara.StringValue(tokenId))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteLivyComputeTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a Livy Gateway token.
//
// @param request - DeleteLivyComputeTokenRequest
//
// @return DeleteLivyComputeTokenResponse
func (client *Client) DeleteLivyComputeToken(workspaceBizId *string, livyComputeId *string, tokenId *string, request *DeleteLivyComputeTokenRequest) (_result *DeleteLivyComputeTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteLivyComputeTokenResponse{}
	_body, _err := client.DeleteLivyComputeTokenWithOptions(workspaceBizId, livyComputeId, tokenId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a Ray cluster.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteRayClusterResponse
func (client *Client) DeleteRayClusterWithOptions(workspaceId *string, clusterId *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteRayClusterResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteRayCluster"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/rayCluster/" + dara.PercentEncode(dara.StringValue(clusterId))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteRayClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a Ray cluster.
//
// @return DeleteRayClusterResponse
func (client *Client) DeleteRayCluster(workspaceId *string, clusterId *string) (_result *DeleteRayClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteRayClusterResponse{}
	_body, _err := client.DeleteRayClusterWithOptions(workspaceId, clusterId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes the ciphertext.
//
// @param request - DeleteSecretValueRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteSecretValueResponse
func (client *Client) DeleteSecretValueWithOptions(workspaceId *string, secretId *string, request *DeleteSecretValueRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteSecretValueResponse, _err error) {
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
		Action:      dara.String("DeleteSecretValue"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/secret/" + dara.PercentEncode(dara.StringValue(secretId))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteSecretValueResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes the ciphertext.
//
// @param request - DeleteSecretValueRequest
//
// @return DeleteSecretValueResponse
func (client *Client) DeleteSecretValue(workspaceId *string, secretId *string, request *DeleteSecretValueRequest) (_result *DeleteSecretValueResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteSecretValueResponse{}
	_body, _err := client.DeleteSecretValueWithOptions(workspaceId, secretId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a workspace.
//
// @param request - DeleteWorkspaceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteWorkspaceResponse
func (client *Client) DeleteWorkspaceWithOptions(workspaceId *string, request *DeleteWorkspaceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteWorkspaceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteWorkspace"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteWorkspaceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a workspace.
//
// @param request - DeleteWorkspaceRequest
//
// @return DeleteWorkspaceResponse
func (client *Client) DeleteWorkspace(workspaceId *string, request *DeleteWorkspaceRequest) (_result *DeleteWorkspaceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteWorkspaceResponse{}
	_body, _err := client.DeleteWorkspaceWithOptions(workspaceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a workspace queue.
//
// @param request - DeleteWorkspaceQueueRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteWorkspaceQueueResponse
func (client *Client) DeleteWorkspaceQueueWithOptions(workspaceId *string, workspaceQueueName *string, request *DeleteWorkspaceQueueRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *DeleteWorkspaceQueueResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteWorkspaceQueue"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/queues/" + dara.PercentEncode(dara.StringValue(workspaceQueueName))),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteWorkspaceQueueResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a workspace queue.
//
// @param request - DeleteWorkspaceQueueRequest
//
// @return DeleteWorkspaceQueueResponse
func (client *Client) DeleteWorkspaceQueue(workspaceId *string, workspaceQueueName *string, request *DeleteWorkspaceQueueRequest) (_result *DeleteWorkspaceQueueResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &DeleteWorkspaceQueueResponse{}
	_body, _err := client.DeleteWorkspaceQueueWithOptions(workspaceId, workspaceQueueName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies a workspace queue.
//
// Description:
//
// Modifies the queue of a specified workspace. Submit only the fields that need to be changed. Unsubmitted exclusive-related fields retain their original values.
//
// @param request - EditWorkspaceQueueRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EditWorkspaceQueueResponse
func (client *Client) EditWorkspaceQueueWithOptions(request *EditWorkspaceQueueRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *EditWorkspaceQueueResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Description) {
		body["description"] = request.Description
	}

	if !dara.IsNil(request.Environments) {
		body["environments"] = request.Environments
	}

	if !dara.IsNil(request.GpuSpec) {
		body["gpuSpec"] = request.GpuSpec
	}

	if !dara.IsNil(request.InstanceId) {
		body["instanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ResourceSpec) {
		body["resourceSpec"] = request.ResourceSpec
	}

	if !dara.IsNil(request.WorkspaceId) {
		body["workspaceId"] = request.WorkspaceId
	}

	if !dara.IsNil(request.WorkspaceQueueName) {
		body["workspaceQueueName"] = request.WorkspaceQueueName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EditWorkspaceQueue"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/queues/action/edit"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &EditWorkspaceQueueResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies a workspace queue.
//
// Description:
//
// Modifies the queue of a specified workspace. Submit only the fields that need to be changed. Unsubmitted exclusive-related fields retain their original values.
//
// @param request - EditWorkspaceQueueRequest
//
// @return EditWorkspaceQueueResponse
func (client *Client) EditWorkspaceQueue(request *EditWorkspaceQueueRequest) (_result *EditWorkspaceQueueResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &EditWorkspaceQueueResponse{}
	_body, _err := client.EditWorkspaceQueueWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Publishes a workflow and its schedule.
//
// @param request - GenerateTaskCodesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GenerateTaskCodesResponse
func (client *Client) GenerateTaskCodesWithOptions(bizId *string, request *GenerateTaskCodesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GenerateTaskCodesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GenNum) {
		query["genNum"] = request.GenNum
	}

	if !dara.IsNil(request.ProductNamespace) {
		query["productNamespace"] = request.ProductNamespace
	}

	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GenerateTaskCodes"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/dolphinscheduler/projects/" + dara.PercentEncode(dara.StringValue(bizId)) + "/task-definition/gen-task-codes"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GenerateTaskCodesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Publishes a workflow and its schedule.
//
// @param request - GenerateTaskCodesRequest
//
// @return GenerateTaskCodesResponse
func (client *Client) GenerateTaskCodes(bizId *string, request *GenerateTaskCodesRequest) (_result *GenerateTaskCodesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GenerateTaskCodesResponse{}
	_body, _err := client.GenerateTaskCodesWithOptions(bizId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the status of AI Hub.
//
// @param request - GetAICenterStateRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAICenterStateResponse
func (client *Client) GetAICenterStateWithOptions(workspaceId *string, request *GetAICenterStateRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetAICenterStateResponse, _err error) {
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
		Action:      dara.String("GetAICenterState"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/aicenter"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAICenterStateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the status of AI Hub.
//
// @param request - GetAICenterStateRequest
//
// @return GetAICenterStateResponse
func (client *Client) GetAICenterState(workspaceId *string, request *GetAICenterStateRequest) (_result *GetAICenterStateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetAICenterStateResponse{}
	_body, _err := client.GetAICenterStateWithOptions(workspaceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of a cache cluster.
//
// @param request - GetCacheClusterRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCacheClusterResponse
func (client *Client) GetCacheClusterWithOptions(cacheClusterId *string, request *GetCacheClusterRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetCacheClusterResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetCacheCluster"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/cache/" + dara.PercentEncode(dara.StringValue(cacheClusterId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCacheClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a cache cluster.
//
// @param request - GetCacheClusterRequest
//
// @return GetCacheClusterResponse
func (client *Client) GetCacheCluster(cacheClusterId *string, request *GetCacheClusterRequest) (_result *GetCacheClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetCacheClusterResponse{}
	_body, _err := client.GetCacheClusterWithOptions(cacheClusterId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the CU hours of a workspace queue.
//
// @param request - GetCuHoursRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCuHoursResponse
func (client *Client) GetCuHoursWithOptions(workspaceId *string, queue *string, request *GetCuHoursRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetCuHoursResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EndTime) {
		query["endTime"] = request.EndTime
	}

	if !dara.IsNil(request.StartTime) {
		query["startTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetCuHours"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/metric/cuHours/" + dara.PercentEncode(dara.StringValue(queue))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCuHoursResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the CU hours of a workspace queue.
//
// @param request - GetCuHoursRequest
//
// @return GetCuHoursResponse
func (client *Client) GetCuHours(workspaceId *string, queue *string, request *GetCuHoursRequest) (_result *GetCuHoursResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetCuHoursResponse{}
	_body, _err := client.GetCuHoursWithOptions(workspaceId, queue, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the diagnostic information for a Serverless Spark job.
//
// @param request - GetDoctorApplicationRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDoctorApplicationResponse
func (client *Client) GetDoctorApplicationWithOptions(workspaceId *string, runId *string, request *GetDoctorApplicationRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetDoctorApplicationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Locale) {
		query["locale"] = request.Locale
	}

	if !dara.IsNil(request.QueryTime) {
		query["queryTime"] = request.QueryTime
	}

	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDoctorApplication"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/runs/" + dara.PercentEncode(dara.StringValue(runId)) + "/action/getDoctorApplication"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDoctorApplicationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the diagnostic information for a Serverless Spark job.
//
// @param request - GetDoctorApplicationRequest
//
// @return GetDoctorApplicationResponse
func (client *Client) GetDoctorApplication(workspaceId *string, runId *string, request *GetDoctorApplicationRequest) (_result *GetDoctorApplicationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetDoctorApplicationResponse{}
	_body, _err := client.GetDoctorApplicationWithOptions(workspaceId, runId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of a job run.
//
// @param request - GetJobRunRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetJobRunResponse
func (client *Client) GetJobRunWithOptions(workspaceId *string, jobRunId *string, request *GetJobRunRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetJobRunResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetJobRun"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/jobRuns/" + dara.PercentEncode(dara.StringValue(jobRunId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetJobRunResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a job run.
//
// @param request - GetJobRunRequest
//
// @return GetJobRunResponse
func (client *Client) GetJobRun(workspaceId *string, jobRunId *string, request *GetJobRunRequest) (_result *GetJobRunResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetJobRunResponse{}
	_body, _err := client.GetJobRunWithOptions(workspaceId, jobRunId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the Kyuubi Gateway.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetKyuubiServiceResponse
func (client *Client) GetKyuubiServiceWithOptions(workspaceId *string, kyuubiServiceId *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetKyuubiServiceResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetKyuubiService"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/kyuubi/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/" + dara.PercentEncode(dara.StringValue(kyuubiServiceId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetKyuubiServiceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the Kyuubi Gateway.
//
// @return GetKyuubiServiceResponse
func (client *Client) GetKyuubiService(workspaceId *string, kyuubiServiceId *string) (_result *GetKyuubiServiceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetKyuubiServiceResponse{}
	_body, _err := client.GetKyuubiServiceWithOptions(workspaceId, kyuubiServiceId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the Kyuubi Gateway authentication token.
//
// @param request - GetKyuubiTokenRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetKyuubiTokenResponse
func (client *Client) GetKyuubiTokenWithOptions(workspaceId *string, kyuubiServiceId *string, tokenId *string, request *GetKyuubiTokenRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetKyuubiTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetKyuubiToken"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/kyuubiService/" + dara.PercentEncode(dara.StringValue(kyuubiServiceId)) + "/token/" + dara.PercentEncode(dara.StringValue(tokenId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetKyuubiTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the Kyuubi Gateway authentication token.
//
// @param request - GetKyuubiTokenRequest
//
// @return GetKyuubiTokenResponse
func (client *Client) GetKyuubiToken(workspaceId *string, kyuubiServiceId *string, tokenId *string, request *GetKyuubiTokenRequest) (_result *GetKyuubiTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetKyuubiTokenResponse{}
	_body, _err := client.GetKyuubiTokenWithOptions(workspaceId, kyuubiServiceId, tokenId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of a Livy gateway.
//
// @param request - GetLivyComputeRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetLivyComputeResponse
func (client *Client) GetLivyComputeWithOptions(workspaceBizId *string, livyComputeId *string, request *GetLivyComputeRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetLivyComputeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetLivyCompute"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/interactive/v1/workspace/" + dara.PercentEncode(dara.StringValue(workspaceBizId)) + "/livycompute/" + dara.PercentEncode(dara.StringValue(livyComputeId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetLivyComputeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a Livy gateway.
//
// @param request - GetLivyComputeRequest
//
// @return GetLivyComputeResponse
func (client *Client) GetLivyCompute(workspaceBizId *string, livyComputeId *string, request *GetLivyComputeRequest) (_result *GetLivyComputeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetLivyComputeResponse{}
	_body, _err := client.GetLivyComputeWithOptions(workspaceBizId, livyComputeId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the token for the Livy Gateway.
//
// @param request - GetLivyComputeTokenRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetLivyComputeTokenResponse
func (client *Client) GetLivyComputeTokenWithOptions(workspaceBizId *string, livyComputeId *string, tokenId *string, request *GetLivyComputeTokenRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetLivyComputeTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetLivyComputeToken"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/interactive/v1/workspace/" + dara.PercentEncode(dara.StringValue(workspaceBizId)) + "/livycompute/" + dara.PercentEncode(dara.StringValue(livyComputeId)) + "/token/" + dara.PercentEncode(dara.StringValue(tokenId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetLivyComputeTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the token for the Livy Gateway.
//
// @param request - GetLivyComputeTokenRequest
//
// @return GetLivyComputeTokenResponse
func (client *Client) GetLivyComputeToken(workspaceBizId *string, livyComputeId *string, tokenId *string, request *GetLivyComputeTokenRequest) (_result *GetLivyComputeTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetLivyComputeTokenResponse{}
	_body, _err := client.GetLivyComputeTokenWithOptions(workspaceBizId, livyComputeId, tokenId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a Ray cluster.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetRayClusterResponse
func (client *Client) GetRayClusterWithOptions(workspaceId *string, clusterId *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetRayClusterResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetRayCluster"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/rayCluster/" + dara.PercentEncode(dara.StringValue(clusterId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetRayClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a Ray cluster.
//
// @return GetRayClusterResponse
func (client *Client) GetRayCluster(workspaceId *string, clusterId *string) (_result *GetRayClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetRayClusterResponse{}
	_body, _err := client.GetRayClusterWithOptions(workspaceId, clusterId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves Ray job information.
//
// @param request - GetRayJobRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetRayJobResponse
func (client *Client) GetRayJobWithOptions(workspaceId *string, submissionId *string, request *GetRayJobRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetRayJobResponse, _err error) {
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
		Action:      dara.String("GetRayJob"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/rayJob/" + dara.PercentEncode(dara.StringValue(submissionId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetRayJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves Ray job information.
//
// @param request - GetRayJobRequest
//
// @return GetRayJobResponse
func (client *Client) GetRayJob(workspaceId *string, submissionId *string, request *GetRayJobRequest) (_result *GetRayJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetRayJobResponse{}
	_body, _err := client.GetRayJobWithOptions(workspaceId, submissionId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the log of a Ray job.
//
// @param request - GetRayLogRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetRayLogResponse
func (client *Client) GetRayLogWithOptions(workspaceId *string, instanceId *string, request *GetRayLogRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetRayLogResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BucketName) {
		query["bucketName"] = request.BucketName
	}

	if !dara.IsNil(request.Path) {
		query["path"] = request.Path
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetRayLog"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/interactive/v1/workspace/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/ray/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/log"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetRayLogResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the log of a Ray job.
//
// @param request - GetRayLogRequest
//
// @return GetRayLogResponse
func (client *Client) GetRayLog(workspaceId *string, instanceId *string, request *GetRayLogRequest) (_result *GetRayLogResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetRayLogResponse{}
	_body, _err := client.GetRayLogWithOptions(workspaceId, instanceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the configuration of a Spark task.
//
// @param request - GetRunConfigurationRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetRunConfigurationResponse
func (client *Client) GetRunConfigurationWithOptions(workspaceId *string, runId *string, request *GetRunConfigurationRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetRunConfigurationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetRunConfiguration"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/runs/" + dara.PercentEncode(dara.StringValue(runId)) + "/action/getRunConfiguration"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetRunConfigurationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the configuration of a Spark task.
//
// @param request - GetRunConfigurationRequest
//
// @return GetRunConfigurationResponse
func (client *Client) GetRunConfiguration(workspaceId *string, runId *string, request *GetRunConfigurationRequest) (_result *GetRunConfigurationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetRunConfigurationResponse{}
	_body, _err := client.GetRunConfigurationWithOptions(workspaceId, runId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of a session.
//
// @param request - GetSessionClusterRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSessionClusterResponse
func (client *Client) GetSessionClusterWithOptions(workspaceId *string, sessionClusterId *string, request *GetSessionClusterRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetSessionClusterResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSessionCluster"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/sessionClusters/" + dara.PercentEncode(dara.StringValue(sessionClusterId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSessionClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a session.
//
// @param request - GetSessionClusterRequest
//
// @return GetSessionClusterResponse
func (client *Client) GetSessionCluster(workspaceId *string, sessionClusterId *string, request *GetSessionClusterRequest) (_result *GetSessionClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetSessionClusterResponse{}
	_body, _err := client.GetSessionClusterWithOptions(workspaceId, sessionClusterId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of an SQL query.
//
// @param request - GetSqlStatementRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSqlStatementResponse
func (client *Client) GetSqlStatementWithOptions(workspaceId *string, statementId *string, request *GetSqlStatementRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetSqlStatementResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSqlStatement"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/interactive/v1/workspace/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/statement/" + dara.PercentEncode(dara.StringValue(statementId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSqlStatementResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of an SQL query.
//
// @param request - GetSqlStatementRequest
//
// @return GetSqlStatementResponse
func (client *Client) GetSqlStatement(workspaceId *string, statementId *string, request *GetSqlStatementRequest) (_result *GetSqlStatementResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetSqlStatementResponse{}
	_body, _err := client.GetSqlStatementWithOptions(workspaceId, statementId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a task template.
//
// @param request - GetTemplateRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetTemplateResponse
func (client *Client) GetTemplateWithOptions(workspaceBizId *string, request *GetTemplateRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	if !dara.IsNil(request.TemplateBizId) {
		query["templateBizId"] = request.TemplateBizId
	}

	if !dara.IsNil(request.TemplateType) {
		query["templateType"] = request.TemplateType
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetTemplate"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/interactive/v1/workspace/" + dara.PercentEncode(dara.StringValue(workspaceBizId)) + "/template"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a task template.
//
// @param request - GetTemplateRequest
//
// @return GetTemplateResponse
func (client *Client) GetTemplate(workspaceBizId *string, request *GetTemplateRequest) (_result *GetTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetTemplateResponse{}
	_body, _err := client.GetTemplateWithOptions(workspaceBizId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of a workspace.
//
// @param request - GetWorkspaceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetWorkspaceResponse
func (client *Client) GetWorkspaceWithOptions(workspaceId *string, request *GetWorkspaceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetWorkspaceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetWorkspace"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetWorkspaceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a workspace.
//
// @param request - GetWorkspaceRequest
//
// @return GetWorkspaceResponse
func (client *Client) GetWorkspace(workspaceId *string, request *GetWorkspaceRequest) (_result *GetWorkspaceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetWorkspaceResponse{}
	_body, _err := client.GetWorkspaceWithOptions(workspaceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a workspace operation.
//
// @param request - GetWorkspaceOperationRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetWorkspaceOperationResponse
func (client *Client) GetWorkspaceOperationWithOptions(workspaceId *string, request *GetWorkspaceOperationRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GetWorkspaceOperationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.OperationId) {
		query["operationId"] = request.OperationId
	}

	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetWorkspaceOperation"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/action/getWorkspaceOperation"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GetWorkspaceOperationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a workspace operation.
//
// @param request - GetWorkspaceOperationRequest
//
// @return GetWorkspaceOperationResponse
func (client *Client) GetWorkspaceOperation(workspaceId *string, request *GetWorkspaceOperationRequest) (_result *GetWorkspaceOperationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GetWorkspaceOperationResponse{}
	_body, _err := client.GetWorkspaceOperationWithOptions(workspaceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Grants the specified role permissions to users.
//
// @param request - GrantRoleToUsersRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GrantRoleToUsersResponse
func (client *Client) GrantRoleToUsersWithOptions(request *GrantRoleToUsersRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *GrantRoleToUsersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.RoleArn) {
		body["roleArn"] = request.RoleArn
	}

	if !dara.IsNil(request.UserArns) {
		body["userArns"] = request.UserArns
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GrantRoleToUsers"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/auth/roles/grant"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &GrantRoleToUsersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Grants the specified role permissions to users.
//
// @param request - GrantRoleToUsersRequest
//
// @return GrantRoleToUsersResponse
func (client *Client) GrantRoleToUsers(request *GrantRoleToUsersRequest) (_result *GrantRoleToUsersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &GrantRoleToUsersResponse{}
	_body, _err := client.GrantRoleToUsersWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of data catalogs.
//
// @param request - ListCatalogsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListCatalogsResponse
func (client *Client) ListCatalogsWithOptions(workspaceId *string, request *ListCatalogsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListCatalogsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Environment) {
		query["environment"] = request.Environment
	}

	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListCatalogs"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/catalogs"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListCatalogsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of data catalogs.
//
// @param request - ListCatalogsRequest
//
// @return ListCatalogsResponse
func (client *Client) ListCatalogs(workspaceId *string, request *ListCatalogsRequest) (_result *ListCatalogsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListCatalogsResponse{}
	_body, _err := client.ListCatalogsWithOptions(workspaceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the log files of a job executor.
//
// @param request - ListExecutorLogsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListExecutorLogsResponse
func (client *Client) ListExecutorLogsWithOptions(workspaceId *string, jobRunId *string, executorId *string, request *ListExecutorLogsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListExecutorLogsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.LogType) {
		query["logType"] = request.LogType
	}

	if !dara.IsNil(request.MaxResults) {
		query["maxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["nextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListExecutorLogs"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/jobRuns/" + dara.PercentEncode(dara.StringValue(jobRunId)) + "/executors/" + dara.PercentEncode(dara.StringValue(executorId)) + "/logs"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListExecutorLogsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the log files of a job executor.
//
// @param request - ListExecutorLogsRequest
//
// @return ListExecutorLogsResponse
func (client *Client) ListExecutorLogs(workspaceId *string, jobRunId *string, executorId *string, request *ListExecutorLogsRequest) (_result *ListExecutorLogsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListExecutorLogsResponse{}
	_body, _err := client.ListExecutorLogsWithOptions(workspaceId, jobRunId, executorId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the executors of a job.
//
// @param request - ListJobExecutorsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListJobExecutorsResponse
func (client *Client) ListJobExecutorsWithOptions(workspaceId *string, jobRunId *string, request *ListJobExecutorsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListJobExecutorsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ExecutorType) {
		query["executorType"] = request.ExecutorType
	}

	if !dara.IsNil(request.MaxResults) {
		query["maxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["nextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	if !dara.IsNil(request.Status) {
		query["status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListJobExecutors"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/jobRuns/" + dara.PercentEncode(dara.StringValue(jobRunId)) + "/executors"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListJobExecutorsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the executors of a job.
//
// @param request - ListJobExecutorsRequest
//
// @return ListJobExecutorsResponse
func (client *Client) ListJobExecutors(workspaceId *string, jobRunId *string, request *ListJobExecutorsRequest) (_result *ListJobExecutorsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListJobExecutorsResponse{}
	_body, _err := client.ListJobExecutorsWithOptions(workspaceId, jobRunId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of Spark job runs.
//
// @param tmpReq - ListJobRunsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListJobRunsResponse
func (client *Client) ListJobRunsWithOptions(workspaceId *string, tmpReq *ListJobRunsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListJobRunsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListJobRunsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.EndTime) {
		request.EndTimeShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.EndTime, dara.String("endTime"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.StartTime) {
		request.StartTimeShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.StartTime, dara.String("startTime"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.States) {
		request.StatesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.States, dara.String("states"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Tags) {
		request.TagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tags, dara.String("tags"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationConfigs) {
		query["applicationConfigs"] = request.ApplicationConfigs
	}

	if !dara.IsNil(request.Creator) {
		query["creator"] = request.Creator
	}

	if !dara.IsNil(request.EndTimeShrink) {
		query["endTime"] = request.EndTimeShrink
	}

	if !dara.IsNil(request.GroupByState) {
		query["groupByState"] = request.GroupByState
	}

	if !dara.IsNil(request.IsWorkflow) {
		query["isWorkflow"] = request.IsWorkflow
	}

	if !dara.IsNil(request.JobRunDeploymentId) {
		query["jobRunDeploymentId"] = request.JobRunDeploymentId
	}

	if !dara.IsNil(request.JobRunId) {
		query["jobRunId"] = request.JobRunId
	}

	if !dara.IsNil(request.MaxResults) {
		query["maxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.MinDuration) {
		query["minDuration"] = request.MinDuration
	}

	if !dara.IsNil(request.Name) {
		query["name"] = request.Name
	}

	if !dara.IsNil(request.NextToken) {
		query["nextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceQueueId) {
		query["resourceQueueId"] = request.ResourceQueueId
	}

	if !dara.IsNil(request.RuntimeConfigs) {
		query["runtimeConfigs"] = request.RuntimeConfigs
	}

	if !dara.IsNil(request.StartTimeShrink) {
		query["startTime"] = request.StartTimeShrink
	}

	if !dara.IsNil(request.StatesShrink) {
		query["states"] = request.StatesShrink
	}

	if !dara.IsNil(request.TagsShrink) {
		query["tags"] = request.TagsShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListJobRuns"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/jobRuns"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListJobRunsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of Spark job runs.
//
// @param request - ListJobRunsRequest
//
// @return ListJobRunsResponse
func (client *Client) ListJobRuns(workspaceId *string, request *ListJobRunsRequest) (_result *ListJobRunsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListJobRunsResponse{}
	_body, _err := client.ListJobRunsWithOptions(workspaceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists Kyuubi Gateways.
//
// @param request - ListKyuubiServicesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListKyuubiServicesResponse
func (client *Client) ListKyuubiServicesWithOptions(workspaceId *string, request *ListKyuubiServicesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListKyuubiServicesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Token) {
		query["token"] = request.Token
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListKyuubiServices"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/kyuubi/" + dara.PercentEncode(dara.StringValue(workspaceId))),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListKyuubiServicesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists Kyuubi Gateways.
//
// @param request - ListKyuubiServicesRequest
//
// @return ListKyuubiServicesResponse
func (client *Client) ListKyuubiServices(workspaceId *string, request *ListKyuubiServicesRequest) (_result *ListKyuubiServicesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListKyuubiServicesResponse{}
	_body, _err := client.ListKyuubiServicesWithOptions(workspaceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of Spark applications submitted by Kyuubi.
//
// @param tmpReq - ListKyuubiSparkApplicationsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListKyuubiSparkApplicationsResponse
func (client *Client) ListKyuubiSparkApplicationsWithOptions(workspaceId *string, kyuubiServiceId *string, tmpReq *ListKyuubiSparkApplicationsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListKyuubiSparkApplicationsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListKyuubiSparkApplicationsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.EndTime) {
		request.EndTimeShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.EndTime, dara.String("endTime"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.OrderBy) {
		request.OrderByShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.OrderBy, dara.String("orderBy"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.StartTime) {
		request.StartTimeShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.StartTime, dara.String("startTime"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.ApplicationId) {
		query["applicationId"] = request.ApplicationId
	}

	if !dara.IsNil(request.ApplicationName) {
		query["applicationName"] = request.ApplicationName
	}

	if !dara.IsNil(request.EndTimeShrink) {
		query["endTime"] = request.EndTimeShrink
	}

	if !dara.IsNil(request.LatestSqlStatementStatuses) {
		query["latestSqlStatementStatuses"] = request.LatestSqlStatementStatuses
	}

	if !dara.IsNil(request.MaxResults) {
		query["maxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.MinDuration) {
		query["minDuration"] = request.MinDuration
	}

	if !dara.IsNil(request.NextToken) {
		query["nextToken"] = request.NextToken
	}

	if !dara.IsNil(request.OrderByShrink) {
		query["orderBy"] = request.OrderByShrink
	}

	if !dara.IsNil(request.ResourceQueueId) {
		query["resourceQueueId"] = request.ResourceQueueId
	}

	if !dara.IsNil(request.Sort) {
		query["sort"] = request.Sort
	}

	if !dara.IsNil(request.StartTimeShrink) {
		query["startTime"] = request.StartTimeShrink
	}

	if !dara.IsNil(request.States) {
		query["states"] = request.States
	}

	if !dara.IsNil(request.UserName) {
		query["userName"] = request.UserName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListKyuubiSparkApplications"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/kyuubi/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/" + dara.PercentEncode(dara.StringValue(kyuubiServiceId)) + "/applications"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListKyuubiSparkApplicationsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of Spark applications submitted by Kyuubi.
//
// @param request - ListKyuubiSparkApplicationsRequest
//
// @return ListKyuubiSparkApplicationsResponse
func (client *Client) ListKyuubiSparkApplications(workspaceId *string, kyuubiServiceId *string, request *ListKyuubiSparkApplicationsRequest) (_result *ListKyuubiSparkApplicationsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListKyuubiSparkApplicationsResponse{}
	_body, _err := client.ListKyuubiSparkApplicationsWithOptions(workspaceId, kyuubiServiceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the authentication tokens for Kyuubi Server.
//
// @param request - ListKyuubiTokenRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListKyuubiTokenResponse
func (client *Client) ListKyuubiTokenWithOptions(workspaceId *string, kyuubiServiceId *string, request *ListKyuubiTokenRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListKyuubiTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListKyuubiToken"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/kyuubiService/" + dara.PercentEncode(dara.StringValue(kyuubiServiceId)) + "/token"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListKyuubiTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the authentication tokens for Kyuubi Server.
//
// @param request - ListKyuubiTokenRequest
//
// @return ListKyuubiTokenResponse
func (client *Client) ListKyuubiToken(workspaceId *string, kyuubiServiceId *string, request *ListKyuubiTokenRequest) (_result *ListKyuubiTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListKyuubiTokenResponse{}
	_body, _err := client.ListKyuubiTokenWithOptions(workspaceId, kyuubiServiceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists Livy gateways.
//
// @param request - ListLivyComputeRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListLivyComputeResponse
func (client *Client) ListLivyComputeWithOptions(workspaceBizId *string, request *ListLivyComputeRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListLivyComputeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EnvironmentId) {
		query["environmentId"] = request.EnvironmentId
	}

	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListLivyCompute"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/interactive/v1/workspace/" + dara.PercentEncode(dara.StringValue(workspaceBizId)) + "/livycompute"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListLivyComputeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists Livy gateways.
//
// @param request - ListLivyComputeRequest
//
// @return ListLivyComputeResponse
func (client *Client) ListLivyCompute(workspaceBizId *string, request *ListLivyComputeRequest) (_result *ListLivyComputeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListLivyComputeResponse{}
	_body, _err := client.ListLivyComputeWithOptions(workspaceBizId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the historical sessions of a Livy gateway.
//
// @param request - ListLivyComputeSessionsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListLivyComputeSessionsResponse
func (client *Client) ListLivyComputeSessionsWithOptions(workspaceId *string, livyComputeId *string, request *ListLivyComputeSessionsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListLivyComputeSessionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PageNum) {
		query["pageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListLivyComputeSessions"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/livycompute/" + dara.PercentEncode(dara.StringValue(livyComputeId)) + "/session"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListLivyComputeSessionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the historical sessions of a Livy gateway.
//
// @param request - ListLivyComputeSessionsRequest
//
// @return ListLivyComputeSessionsResponse
func (client *Client) ListLivyComputeSessions(workspaceId *string, livyComputeId *string, request *ListLivyComputeSessionsRequest) (_result *ListLivyComputeSessionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListLivyComputeSessionsResponse{}
	_body, _err := client.ListLivyComputeSessionsWithOptions(workspaceId, livyComputeId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the tokens of Livy Gateway.
//
// @param request - ListLivyComputeTokenRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListLivyComputeTokenResponse
func (client *Client) ListLivyComputeTokenWithOptions(workspaceBizId *string, livyComputeId *string, request *ListLivyComputeTokenRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListLivyComputeTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListLivyComputeToken"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/interactive/v1/workspace/" + dara.PercentEncode(dara.StringValue(workspaceBizId)) + "/livycompute/" + dara.PercentEncode(dara.StringValue(livyComputeId)) + "/token"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListLivyComputeTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the tokens of Livy Gateway.
//
// @param request - ListLivyComputeTokenRequest
//
// @return ListLivyComputeTokenResponse
func (client *Client) ListLivyComputeToken(workspaceBizId *string, livyComputeId *string, request *ListLivyComputeTokenRequest) (_result *ListLivyComputeTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListLivyComputeTokenResponse{}
	_body, _err := client.ListLivyComputeTokenWithOptions(workspaceBizId, livyComputeId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the log content.
//
// @param request - ListLogContentsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListLogContentsResponse
func (client *Client) ListLogContentsWithOptions(workspaceId *string, request *ListLogContentsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListLogContentsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FileName) {
		query["fileName"] = request.FileName
	}

	if !dara.IsNil(request.Length) {
		query["length"] = request.Length
	}

	if !dara.IsNil(request.Offset) {
		query["offset"] = request.Offset
	}

	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListLogContents"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/action/listLogContents"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListLogContentsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the log content.
//
// @param request - ListLogContentsRequest
//
// @return ListLogContentsResponse
func (client *Client) ListLogContents(workspaceId *string, request *ListLogContentsRequest) (_result *ListLogContentsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListLogContentsResponse{}
	_body, _err := client.ListLogContentsWithOptions(workspaceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the members of a workspace.
//
// @param request - ListMembersRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListMembersResponse
func (client *Client) ListMembersWithOptions(workspaceId *string, request *ListMembersRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListMembersResponse, _err error) {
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

	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListMembers"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/auth/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/members"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListMembersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the members of a workspace.
//
// @param request - ListMembersRequest
//
// @return ListMembersResponse
func (client *Client) ListMembers(workspaceId *string, request *ListMembersRequest) (_result *ListMembersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListMembersResponse{}
	_body, _err := client.ListMembersWithOptions(workspaceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of network connectivity.
//
// @param request - ListNetworkServicesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListNetworkServicesResponse
func (client *Client) ListNetworkServicesWithOptions(workspaceId *string, request *ListNetworkServicesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListNetworkServicesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListNetworkServices"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/networkServices"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListNetworkServicesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of network connectivity.
//
// @param request - ListNetworkServicesRequest
//
// @return ListNetworkServicesResponse
func (client *Client) ListNetworkServices(workspaceId *string, request *ListNetworkServicesRequest) (_result *ListNetworkServicesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListNetworkServicesResponse{}
	_body, _err := client.ListNetworkServicesWithOptions(workspaceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the jobs with the highest CU usage in a queue.
//
// @param request - ListQueueTopJobsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListQueueTopJobsResponse
func (client *Client) ListQueueTopJobsWithOptions(workspaceId *string, queueName *string, request *ListQueueTopJobsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListQueueTopJobsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	if !dara.IsNil(request.TopN) {
		query["topN"] = request.TopN
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListQueueTopJobs"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/queues/" + dara.PercentEncode(dara.StringValue(queueName)) + "/topJobs"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListQueueTopJobsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the jobs with the highest CU usage in a queue.
//
// @param request - ListQueueTopJobsRequest
//
// @return ListQueueTopJobsResponse
func (client *Client) ListQueueTopJobs(workspaceId *string, queueName *string, request *ListQueueTopJobsRequest) (_result *ListQueueTopJobsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListQueueTopJobsResponse{}
	_body, _err := client.ListQueueTopJobsWithOptions(workspaceId, queueName, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists Ray clusters.
//
// @param request - ListRayClusterRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListRayClusterResponse
func (client *Client) ListRayClusterWithOptions(workspaceId *string, request *ListRayClusterRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListRayClusterResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.PageNum) {
		query["pageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListRayCluster"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/rayCluster"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListRayClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists Ray clusters.
//
// @param request - ListRayClusterRequest
//
// @return ListRayClusterResponse
func (client *Client) ListRayCluster(workspaceId *string, request *ListRayClusterRequest) (_result *ListRayClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListRayClusterResponse{}
	_body, _err := client.ListRayClusterWithOptions(workspaceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists Ray job information.
//
// @param tmpReq - ListRayJobRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListRayJobResponse
func (client *Client) ListRayJobWithOptions(workspaceId *string, tmpReq *ListRayJobRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListRayJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListRayJobShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.SubmitTime) {
		request.SubmitTimeShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SubmitTime, dara.String("submitTime"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.Name) {
		query["name"] = request.Name
	}

	if !dara.IsNil(request.PageNum) {
		query["pageNum"] = request.PageNum
	}

	if !dara.IsNil(request.PageSize) {
		query["pageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SubmissionId) {
		query["submissionId"] = request.SubmissionId
	}

	if !dara.IsNil(request.SubmitTimeShrink) {
		query["submitTime"] = request.SubmitTimeShrink
	}

	if !dara.IsNil(request.TaskBizId) {
		query["taskBizId"] = request.TaskBizId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListRayJob"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/rayJob"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListRayJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists Ray job information.
//
// @param request - ListRayJobRequest
//
// @return ListRayJobResponse
func (client *Client) ListRayJob(workspaceId *string, request *ListRayJobRequest) (_result *ListRayJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListRayJobResponse{}
	_body, _err := client.ListRayJobWithOptions(workspaceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists Ray logs.
//
// @param request - ListRayLogsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListRayLogsResponse
func (client *Client) ListRayLogsWithOptions(workspaceId *string, instanceId *string, request *ListRayLogsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListRayLogsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BucketName) {
		query["bucketName"] = request.BucketName
	}

	if !dara.IsNil(request.Delimiter) {
		query["delimiter"] = request.Delimiter
	}

	if !dara.IsNil(request.Marker) {
		query["marker"] = request.Marker
	}

	if !dara.IsNil(request.MaxKeys) {
		query["maxKeys"] = request.MaxKeys
	}

	if !dara.IsNil(request.Prefix) {
		query["prefix"] = request.Prefix
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListRayLogs"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/interactive/v1/workspace/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/ray/" + dara.PercentEncode(dara.StringValue(instanceId)) + "/logs"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListRayLogsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists Ray logs.
//
// @param request - ListRayLogsRequest
//
// @return ListRayLogsResponse
func (client *Client) ListRayLogs(workspaceId *string, instanceId *string, request *ListRayLogsRequest) (_result *ListRayLogsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListRayLogsResponse{}
	_body, _err := client.ListRayLogsWithOptions(workspaceId, instanceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the list of available regions.
//
// @param request - ListRegionsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListRegionsResponse
func (client *Client) ListRegionsWithOptions(request *ListRegionsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListRegionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListRegions"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/action/listRegions"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListRegionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the list of available regions.
//
// @param request - ListRegionsRequest
//
// @return ListRegionsResponse
func (client *Client) ListRegions(request *ListRegionsRequest) (_result *ListRegionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListRegionsResponse{}
	_body, _err := client.ListRegionsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of release versions.
//
// @param request - ListReleaseVersionsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListReleaseVersionsResponse
func (client *Client) ListReleaseVersionsWithOptions(request *ListReleaseVersionsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListReleaseVersionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	if !dara.IsNil(request.ReleaseType) {
		query["releaseType"] = request.ReleaseType
	}

	if !dara.IsNil(request.ReleaseVersion) {
		query["releaseVersion"] = request.ReleaseVersion
	}

	if !dara.IsNil(request.ReleaseVersionStatus) {
		query["releaseVersionStatus"] = request.ReleaseVersionStatus
	}

	if !dara.IsNil(request.ServiceFilter) {
		query["serviceFilter"] = request.ServiceFilter
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["workspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListReleaseVersions"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/releaseVersions"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListReleaseVersionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of release versions.
//
// @param request - ListReleaseVersionsRequest
//
// @return ListReleaseVersionsResponse
func (client *Client) ListReleaseVersions(request *ListReleaseVersionsRequest) (_result *ListReleaseVersionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListReleaseVersionsResponse{}
	_body, _err := client.ListReleaseVersionsWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists ciphertexts.
//
// @param request - ListSecretValueRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSecretValueResponse
func (client *Client) ListSecretValueWithOptions(workspaceId *string, request *ListSecretValueRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListSecretValueResponse, _err error) {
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
		Action:      dara.String("ListSecretValue"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/secret"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSecretValueResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists ciphertexts.
//
// @param request - ListSecretValueRequest
//
// @return ListSecretValueResponse
func (client *Client) ListSecretValue(workspaceId *string, request *ListSecretValueRequest) (_result *ListSecretValueResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListSecretValueResponse{}
	_body, _err := client.ListSecretValueWithOptions(workspaceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of sessions.
//
// @param request - ListSessionClustersRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSessionClustersResponse
func (client *Client) ListSessionClustersWithOptions(workspaceId *string, request *ListSessionClustersRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListSessionClustersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Kind) {
		query["kind"] = request.Kind
	}

	if !dara.IsNil(request.MaxResults) {
		query["maxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["nextToken"] = request.NextToken
	}

	if !dara.IsNil(request.QueueName) {
		query["queueName"] = request.QueueName
	}

	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	if !dara.IsNil(request.SessionClusterId) {
		query["sessionClusterId"] = request.SessionClusterId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListSessionClusters"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/sessionClusters"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSessionClustersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of sessions.
//
// @param request - ListSessionClustersRequest
//
// @return ListSessionClustersResponse
func (client *Client) ListSessionClusters(workspaceId *string, request *ListSessionClustersRequest) (_result *ListSessionClustersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListSessionClustersResponse{}
	_body, _err := client.ListSessionClustersWithOptions(workspaceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the content of SQL statements.
//
// @param request - ListSqlStatementContentsRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListSqlStatementContentsResponse
func (client *Client) ListSqlStatementContentsWithOptions(workspaceId *string, request *ListSqlStatementContentsRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListSqlStatementContentsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FileName) {
		query["fileName"] = request.FileName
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
		Action:      dara.String("ListSqlStatementContents"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/action/listSqlStatementContents"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListSqlStatementContentsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the content of SQL statements.
//
// @param request - ListSqlStatementContentsRequest
//
// @return ListSqlStatementContentsResponse
func (client *Client) ListSqlStatementContents(workspaceId *string, request *ListSqlStatementContentsRequest) (_result *ListSqlStatementContentsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListSqlStatementContentsResponse{}
	_body, _err := client.ListSqlStatementContentsWithOptions(workspaceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries tags.
//
// @param tmpReq - ListTagResourcesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListTagResourcesResponse
func (client *Client) ListTagResourcesWithOptions(tmpReq *ListTagResourcesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListTagResourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListTagResourcesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ResourceId) {
		request.ResourceIdShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ResourceId, dara.String("resourceId"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Tag) {
		request.TagShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tag, dara.String("tag"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.NextToken) {
		query["nextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceIdShrink) {
		query["resourceId"] = request.ResourceIdShrink
	}

	if !dara.IsNil(request.ResourceType) {
		query["resourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.TagShrink) {
		query["tag"] = request.TagShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListTagResources"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/tags"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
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
// Queries tags.
//
// @param request - ListTagResourcesRequest
//
// @return ListTagResourcesResponse
func (client *Client) ListTagResources(request *ListTagResourcesRequest) (_result *ListTagResourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListTagResourcesResponse{}
	_body, _err := client.ListTagResourcesWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of task templates.
//
// @param request - ListTemplateRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListTemplateResponse
func (client *Client) ListTemplateWithOptions(workspaceBizId *string, request *ListTemplateRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListTemplate"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/interactive/v1/workspace/" + dara.PercentEncode(dara.StringValue(workspaceBizId)) + "/template/listing"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListTemplateResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of task templates.
//
// @param request - ListTemplateRequest
//
// @return ListTemplateResponse
func (client *Client) ListTemplate(workspaceBizId *string, request *ListTemplateRequest) (_result *ListTemplateResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListTemplateResponse{}
	_body, _err := client.ListTemplateWithOptions(workspaceBizId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of queues in a workspace.
//
// Description:
//
// Queries the list of queues in a specified workspace and returns the exclusive flag and resource specifications of the queues.
//
// @param request - ListWorkspaceQueuesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListWorkspaceQueuesResponse
func (client *Client) ListWorkspaceQueuesWithOptions(workspaceId *string, request *ListWorkspaceQueuesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListWorkspaceQueuesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Environment) {
		query["environment"] = request.Environment
	}

	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListWorkspaceQueues"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/queues"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListWorkspaceQueuesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of queues in a workspace.
//
// Description:
//
// Queries the list of queues in a specified workspace and returns the exclusive flag and resource specifications of the queues.
//
// @param request - ListWorkspaceQueuesRequest
//
// @return ListWorkspaceQueuesResponse
func (client *Client) ListWorkspaceQueues(workspaceId *string, request *ListWorkspaceQueuesRequest) (_result *ListWorkspaceQueuesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListWorkspaceQueuesResponse{}
	_body, _err := client.ListWorkspaceQueuesWithOptions(workspaceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves a list of workspaces.
//
// @param tmpReq - ListWorkspacesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListWorkspacesResponse
func (client *Client) ListWorkspacesWithOptions(tmpReq *ListWorkspacesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *ListWorkspacesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListWorkspacesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Tag) {
		request.TagShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tag, dara.String("tag"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.MaxResults) {
		query["maxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.Name) {
		query["name"] = request.Name
	}

	if !dara.IsNil(request.NextToken) {
		query["nextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["resourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.State) {
		query["state"] = request.State
	}

	if !dara.IsNil(request.TagShrink) {
		query["tag"] = request.TagShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListWorkspaces"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &ListWorkspacesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of workspaces.
//
// @param request - ListWorkspacesRequest
//
// @return ListWorkspacesResponse
func (client *Client) ListWorkspaces(request *ListWorkspacesRequest) (_result *ListWorkspacesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &ListWorkspacesResponse{}
	_body, _err := client.ListWorkspacesWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries APM Grafana panel data for Serverless Spark.
//
// @param tmpReq - QueryApmGrafanaDataRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return QueryApmGrafanaDataResponse
func (client *Client) QueryApmGrafanaDataWithOptions(tmpReq *QueryApmGrafanaDataRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *QueryApmGrafanaDataResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &QueryApmGrafanaDataShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.QueryParams) {
		request.QueryParamsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.QueryParams, dara.String("queryParams"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.ComponentName) {
		query["componentName"] = request.ComponentName
	}

	if !dara.IsNil(request.DashboardId) {
		query["dashboardId"] = request.DashboardId
	}

	if !dara.IsNil(request.End) {
		query["end"] = request.End
	}

	if !dara.IsNil(request.Provider) {
		query["provider"] = request.Provider
	}

	if !dara.IsNil(request.Query) {
		query["query"] = request.Query
	}

	if !dara.IsNil(request.QueryParamsShrink) {
		query["queryParams"] = request.QueryParamsShrink
	}

	if !dara.IsNil(request.QueryUrl) {
		query["queryUrl"] = request.QueryUrl
	}

	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	if !dara.IsNil(request.Start) {
		query["start"] = request.Start
	}

	if !dara.IsNil(request.Step) {
		query["step"] = request.Step
	}

	if !dara.IsNil(request.Time) {
		query["time"] = request.Time
	}

	if !dara.IsNil(request.Variables) {
		query["variables"] = request.Variables
	}

	if !dara.IsNil(request.WorkspaceId) {
		query["workspaceId"] = request.WorkspaceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("QueryApmGrafanaData"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/apm/action/queryApmGrafanaData"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &QueryApmGrafanaDataResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries APM Grafana panel data for Serverless Spark.
//
// @param request - QueryApmGrafanaDataRequest
//
// @return QueryApmGrafanaDataResponse
func (client *Client) QueryApmGrafanaData(request *QueryApmGrafanaDataRequest) (_result *QueryApmGrafanaDataResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &QueryApmGrafanaDataResponse{}
	_body, _err := client.QueryApmGrafanaDataWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the token of a Livy gateway.
//
// @param request - RefreshLivyComputeTokenRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RefreshLivyComputeTokenResponse
func (client *Client) RefreshLivyComputeTokenWithOptions(workspaceBizId *string, livyComputeId *string, tokenId *string, request *RefreshLivyComputeTokenRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RefreshLivyComputeTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AutoExpireConfiguration) {
		body["autoExpireConfiguration"] = request.AutoExpireConfiguration
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.Token) {
		body["token"] = request.Token
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RefreshLivyComputeToken"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/interactive/v1/workspace/" + dara.PercentEncode(dara.StringValue(workspaceBizId)) + "/livycompute/" + dara.PercentEncode(dara.StringValue(livyComputeId)) + "/token/" + dara.PercentEncode(dara.StringValue(tokenId))),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &RefreshLivyComputeTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the token of a Livy gateway.
//
// @param request - RefreshLivyComputeTokenRequest
//
// @return RefreshLivyComputeTokenResponse
func (client *Client) RefreshLivyComputeToken(workspaceBizId *string, livyComputeId *string, tokenId *string, request *RefreshLivyComputeTokenRequest) (_result *RefreshLivyComputeTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &RefreshLivyComputeTokenResponse{}
	_body, _err := client.RefreshLivyComputeTokenWithOptions(workspaceBizId, livyComputeId, tokenId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a user.
//
// @param request - RemoveMemberRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RemoveMemberResponse
func (client *Client) RemoveMemberWithOptions(request *RemoveMemberRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RemoveMemberResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.MemberArn) {
		query["memberArn"] = request.MemberArn
	}

	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RemoveMember"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/auth/member"),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &RemoveMemberResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a user.
//
// @param request - RemoveMemberRequest
//
// @return RemoveMemberResponse
func (client *Client) RemoveMember(request *RemoveMemberRequest) (_result *RemoveMemberResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &RemoveMemberResponse{}
	_body, _err := client.RemoveMemberWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Revokes a list of roles from a user.
//
// @param request - RevokeRoleFromUsersRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RevokeRoleFromUsersResponse
func (client *Client) RevokeRoleFromUsersWithOptions(request *RevokeRoleFromUsersRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *RevokeRoleFromUsersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.RoleArn) {
		body["roleArn"] = request.RoleArn
	}

	if !dara.IsNil(request.UserArns) {
		body["userArns"] = request.UserArns
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RevokeRoleFromUsers"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/auth/roles/revoke"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &RevokeRoleFromUsersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Revokes a list of roles from a user.
//
// @param request - RevokeRoleFromUsersRequest
//
// @return RevokeRoleFromUsersResponse
func (client *Client) RevokeRoleFromUsers(request *RevokeRoleFromUsersRequest) (_result *RevokeRoleFromUsersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &RevokeRoleFromUsersResponse{}
	_body, _err := client.RevokeRoleFromUsersWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Starts a cache cluster.
//
// @param request - StartCacheClusterRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StartCacheClusterResponse
func (client *Client) StartCacheClusterWithOptions(cacheClusterId *string, request *StartCacheClusterRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *StartCacheClusterResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StartCacheCluster"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/cache/" + dara.PercentEncode(dara.StringValue(cacheClusterId)) + "/start"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &StartCacheClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Starts a cache cluster.
//
// @param request - StartCacheClusterRequest
//
// @return StartCacheClusterResponse
func (client *Client) StartCacheCluster(cacheClusterId *string, request *StartCacheClusterRequest) (_result *StartCacheClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &StartCacheClusterResponse{}
	_body, _err := client.StartCacheClusterWithOptions(cacheClusterId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Starts a Spark job.
//
// @param request - StartJobRunRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StartJobRunResponse
func (client *Client) StartJobRunWithOptions(workspaceId *string, request *StartJobRunRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *StartJobRunResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["clientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.CodeType) {
		body["codeType"] = request.CodeType
	}

	if !dara.IsNil(request.ConfigurationOverrides) {
		body["configurationOverrides"] = request.ConfigurationOverrides
	}

	if !dara.IsNil(request.DisplayReleaseVersion) {
		body["displayReleaseVersion"] = request.DisplayReleaseVersion
	}

	if !dara.IsNil(request.ExecutionTimeoutSeconds) {
		body["executionTimeoutSeconds"] = request.ExecutionTimeoutSeconds
	}

	if !dara.IsNil(request.Fusion) {
		body["fusion"] = request.Fusion
	}

	if !dara.IsNil(request.JobDriver) {
		body["jobDriver"] = request.JobDriver
	}

	if !dara.IsNil(request.JobId) {
		body["jobId"] = request.JobId
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.ReleaseVersion) {
		body["releaseVersion"] = request.ReleaseVersion
	}

	if !dara.IsNil(request.ResourceQueueId) {
		body["resourceQueueId"] = request.ResourceQueueId
	}

	if !dara.IsNil(request.Tags) {
		body["tags"] = request.Tags
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StartJobRun"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/jobRuns"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &StartJobRunResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Starts a Spark job.
//
// @param request - StartJobRunRequest
//
// @return StartJobRunResponse
func (client *Client) StartJobRun(workspaceId *string, request *StartJobRunRequest) (_result *StartJobRunResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &StartJobRunResponse{}
	_body, _err := client.StartJobRunWithOptions(workspaceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Starts Kyuubi Gateway.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StartKyuubiServiceResponse
func (client *Client) StartKyuubiServiceWithOptions(workspaceId *string, kyuubiServiceId *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *StartKyuubiServiceResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("StartKyuubiService"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/kyuubi/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/" + dara.PercentEncode(dara.StringValue(kyuubiServiceId)) + "/start"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &StartKyuubiServiceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Starts Kyuubi Gateway.
//
// @return StartKyuubiServiceResponse
func (client *Client) StartKyuubiService(workspaceId *string, kyuubiServiceId *string) (_result *StartKyuubiServiceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &StartKyuubiServiceResponse{}
	_body, _err := client.StartKyuubiServiceWithOptions(workspaceId, kyuubiServiceId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Starts Livy Gateway.
//
// @param request - StartLivyComputeRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StartLivyComputeResponse
func (client *Client) StartLivyComputeWithOptions(workspaceBizId *string, livyComputeId *string, request *StartLivyComputeRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *StartLivyComputeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StartLivyCompute"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/interactive/v1/workspace/" + dara.PercentEncode(dara.StringValue(workspaceBizId)) + "/livycompute/" + dara.PercentEncode(dara.StringValue(livyComputeId)) + "/start"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &StartLivyComputeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Starts Livy Gateway.
//
// @param request - StartLivyComputeRequest
//
// @return StartLivyComputeResponse
func (client *Client) StartLivyCompute(workspaceBizId *string, livyComputeId *string, request *StartLivyComputeRequest) (_result *StartLivyComputeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &StartLivyComputeResponse{}
	_body, _err := client.StartLivyComputeWithOptions(workspaceBizId, livyComputeId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Manually runs a workflow.
//
// @param request - StartProcessInstanceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StartProcessInstanceResponse
func (client *Client) StartProcessInstanceWithOptions(bizId *string, request *StartProcessInstanceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *StartProcessInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Action) {
		query["action"] = request.Action
	}

	if !dara.IsNil(request.Comments) {
		query["comments"] = request.Comments
	}

	if !dara.IsNil(request.Email) {
		query["email"] = request.Email
	}

	if !dara.IsNil(request.ExpectedParallelismNumber) {
		query["expectedParallelismNumber"] = request.ExpectedParallelismNumber
	}

	if !dara.IsNil(request.Interval) {
		query["interval"] = request.Interval
	}

	if !dara.IsNil(request.IsProd) {
		query["isProd"] = request.IsProd
	}

	if !dara.IsNil(request.ProcessDefinitionCode) {
		query["processDefinitionCode"] = request.ProcessDefinitionCode
	}

	if !dara.IsNil(request.ProductNamespace) {
		query["productNamespace"] = request.ProductNamespace
	}

	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	if !dara.IsNil(request.RunMode) {
		query["runMode"] = request.RunMode
	}

	if !dara.IsNil(request.RuntimeQueue) {
		query["runtimeQueue"] = request.RuntimeQueue
	}

	if !dara.IsNil(request.VersionHashCode) {
		query["versionHashCode"] = request.VersionHashCode
	}

	if !dara.IsNil(request.VersionNumber) {
		query["versionNumber"] = request.VersionNumber
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StartProcessInstance"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/dolphinscheduler/projects/" + dara.PercentEncode(dara.StringValue(bizId)) + "/executors/start-process-instance"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &StartProcessInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Manually runs a workflow.
//
// @param request - StartProcessInstanceRequest
//
// @return StartProcessInstanceResponse
func (client *Client) StartProcessInstance(bizId *string, request *StartProcessInstanceRequest) (_result *StartProcessInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &StartProcessInstanceResponse{}
	_body, _err := client.StartProcessInstanceWithOptions(bizId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Starts a Ray cluster.
//
// @param request - StartRayClusterRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StartRayClusterResponse
func (client *Client) StartRayClusterWithOptions(workspaceId *string, clusterId *string, request *StartRayClusterRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *StartRayClusterResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		body["clientToken"] = request.ClientToken
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StartRayCluster"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/rayCluster/" + dara.PercentEncode(dara.StringValue(clusterId)) + "/start"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &StartRayClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Starts a Ray cluster.
//
// @param request - StartRayClusterRequest
//
// @return StartRayClusterResponse
func (client *Client) StartRayCluster(workspaceId *string, clusterId *string, request *StartRayClusterRequest) (_result *StartRayClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &StartRayClusterResponse{}
	_body, _err := client.StartRayClusterWithOptions(workspaceId, clusterId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Starts a session cluster.
//
// @param request - StartSessionClusterRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StartSessionClusterResponse
func (client *Client) StartSessionClusterWithOptions(workspaceId *string, request *StartSessionClusterRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *StartSessionClusterResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.QueueName) {
		body["queueName"] = request.QueueName
	}

	if !dara.IsNil(request.SessionClusterId) {
		body["sessionClusterId"] = request.SessionClusterId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StartSessionCluster"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/sessionClusters/action/startSessionCluster"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &StartSessionClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Starts a session cluster.
//
// @param request - StartSessionClusterRequest
//
// @return StartSessionClusterResponse
func (client *Client) StartSessionCluster(workspaceId *string, request *StartSessionClusterRequest) (_result *StartSessionClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &StartSessionClusterResponse{}
	_body, _err := client.StartSessionClusterWithOptions(workspaceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Stops a cache cluster.
//
// @param request - StopCacheClusterRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StopCacheClusterResponse
func (client *Client) StopCacheClusterWithOptions(cacheClusterId *string, request *StopCacheClusterRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *StopCacheClusterResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StopCacheCluster"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/cache/" + dara.PercentEncode(dara.StringValue(cacheClusterId)) + "/stop"),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &StopCacheClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Stops a cache cluster.
//
// @param request - StopCacheClusterRequest
//
// @return StopCacheClusterResponse
func (client *Client) StopCacheCluster(cacheClusterId *string, request *StopCacheClusterRequest) (_result *StopCacheClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &StopCacheClusterResponse{}
	_body, _err := client.StopCacheClusterWithOptions(cacheClusterId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Stops Kyuubi Gateway.
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StopKyuubiServiceResponse
func (client *Client) StopKyuubiServiceWithOptions(workspaceId *string, kyuubiServiceId *string, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *StopKyuubiServiceResponse, _err error) {
	req := &openapiutil.OpenApiRequest{
		Headers: headers,
	}
	params := &openapiutil.Params{
		Action:      dara.String("StopKyuubiService"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/kyuubi/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/" + dara.PercentEncode(dara.StringValue(kyuubiServiceId)) + "/stop"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &StopKyuubiServiceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Stops Kyuubi Gateway.
//
// @return StopKyuubiServiceResponse
func (client *Client) StopKyuubiService(workspaceId *string, kyuubiServiceId *string) (_result *StopKyuubiServiceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &StopKyuubiServiceResponse{}
	_body, _err := client.StopKyuubiServiceWithOptions(workspaceId, kyuubiServiceId, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Stops the Livy Gateway.
//
// @param request - StopLivyComputeRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StopLivyComputeResponse
func (client *Client) StopLivyComputeWithOptions(workspaceBizId *string, livyComputeId *string, request *StopLivyComputeRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *StopLivyComputeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StopLivyCompute"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/interactive/v1/workspace/" + dara.PercentEncode(dara.StringValue(workspaceBizId)) + "/livycompute/" + dara.PercentEncode(dara.StringValue(livyComputeId)) + "/stop"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &StopLivyComputeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Stops the Livy Gateway.
//
// @param request - StopLivyComputeRequest
//
// @return StopLivyComputeResponse
func (client *Client) StopLivyCompute(workspaceBizId *string, livyComputeId *string, request *StopLivyComputeRequest) (_result *StopLivyComputeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &StopLivyComputeResponse{}
	_body, _err := client.StopLivyComputeWithOptions(workspaceBizId, livyComputeId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Stops a Ray cluster.
//
// @param request - StopRayClusterRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StopRayClusterResponse
func (client *Client) StopRayClusterWithOptions(workspaceId *string, clusterId *string, request *StopRayClusterRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *StopRayClusterResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		body["instanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StopRayCluster"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/rayCluster/" + dara.PercentEncode(dara.StringValue(clusterId)) + "/stop"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &StopRayClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Stops a Ray cluster.
//
// @param request - StopRayClusterRequest
//
// @return StopRayClusterResponse
func (client *Client) StopRayCluster(workspaceId *string, clusterId *string, request *StopRayClusterRequest) (_result *StopRayClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &StopRayClusterResponse{}
	_body, _err := client.StopRayClusterWithOptions(workspaceId, clusterId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Stops a session cluster.
//
// @param request - StopSessionClusterRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StopSessionClusterResponse
func (client *Client) StopSessionClusterWithOptions(workspaceId *string, request *StopSessionClusterRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *StopSessionClusterResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.QueueName) {
		body["queueName"] = request.QueueName
	}

	if !dara.IsNil(request.SessionClusterId) {
		body["sessionClusterId"] = request.SessionClusterId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StopSessionCluster"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/sessionClusters/action/stopSessionCluster"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &StopSessionClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Stops a session cluster.
//
// @param request - StopSessionClusterRequest
//
// @return StopSessionClusterResponse
func (client *Client) StopSessionCluster(workspaceId *string, request *StopSessionClusterRequest) (_result *StopSessionClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &StopSessionClusterResponse{}
	_body, _err := client.StopSessionClusterWithOptions(workspaceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Submits a Ray job.
//
// @param request - SubmitRayJobRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SubmitRayJobResponse
func (client *Client) SubmitRayJobWithOptions(workspaceId *string, request *SubmitRayJobRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *SubmitRayJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ActiveDeadlineSeconds) {
		body["activeDeadlineSeconds"] = request.ActiveDeadlineSeconds
	}

	if !dara.IsNil(request.ClusterId) {
		body["clusterId"] = request.ClusterId
	}

	if !dara.IsNil(request.DisplayReleaseVersion) {
		body["displayReleaseVersion"] = request.DisplayReleaseVersion
	}

	if !dara.IsNil(request.Entrypoint) {
		body["entrypoint"] = request.Entrypoint
	}

	if !dara.IsNil(request.EntrypointMemory) {
		body["entrypointMemory"] = request.EntrypointMemory
	}

	if !dara.IsNil(request.EntrypointNumCpus) {
		body["entrypointNumCpus"] = request.EntrypointNumCpus
	}

	if !dara.IsNil(request.EntrypointNumGpus) {
		body["entrypointNumGpus"] = request.EntrypointNumGpus
	}

	if !dara.IsNil(request.EntrypointResources) {
		body["entrypointResources"] = request.EntrypointResources
	}

	if !dara.IsNil(request.ExtraParam) {
		body["extraParam"] = request.ExtraParam
	}

	if !dara.IsNil(request.HeadSpec) {
		body["headSpec"] = request.HeadSpec
	}

	if !dara.IsNil(request.MetadataJson) {
		body["metadataJson"] = request.MetadataJson
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.NetworkServiceName) {
		body["networkServiceName"] = request.NetworkServiceName
	}

	if !dara.IsNil(request.RuntimeEnvJson) {
		body["runtimeEnvJson"] = request.RuntimeEnvJson
	}

	if !dara.IsNil(request.ShutdownAfterJobFinishes) {
		body["shutdownAfterJobFinishes"] = request.ShutdownAfterJobFinishes
	}

	if !dara.IsNil(request.SubmissionMode) {
		body["submissionMode"] = request.SubmissionMode
	}

	if !dara.IsNil(request.Tags) {
		body["tags"] = request.Tags
	}

	if !dara.IsNil(request.TtlSecondsAfterFinished) {
		body["ttlSecondsAfterFinished"] = request.TtlSecondsAfterFinished
	}

	if !dara.IsNil(request.VolumeIds) {
		body["volumeIds"] = request.VolumeIds
	}

	if !dara.IsNil(request.WorkerSpec) {
		body["workerSpec"] = request.WorkerSpec
	}

	if !dara.IsNil(request.WorkingDir) {
		body["workingDir"] = request.WorkingDir
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SubmitRayJob"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/rayJob"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &SubmitRayJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Submits a Ray job.
//
// @param request - SubmitRayJobRequest
//
// @return SubmitRayJobResponse
func (client *Client) SubmitRayJob(workspaceId *string, request *SubmitRayJobRequest) (_result *SubmitRayJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &SubmitRayJobResponse{}
	_body, _err := client.SubmitRayJobWithOptions(workspaceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Tags resources.
//
// @param request - TagResourcesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return TagResourcesResponse
func (client *Client) TagResourcesWithOptions(request *TagResourcesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *TagResourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		body["regionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceId) {
		body["resourceId"] = request.ResourceId
	}

	if !dara.IsNil(request.ResourceType) {
		body["resourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.Tag) {
		body["tag"] = request.Tag
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("TagResources"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/tags"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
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
// Tags resources.
//
// @param request - TagResourcesRequest
//
// @return TagResourcesResponse
func (client *Client) TagResources(request *TagResourcesRequest) (_result *TagResourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &TagResourcesResponse{}
	_body, _err := client.TagResourcesWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Terminates an SQL query task.
//
// @param request - TerminateSqlStatementRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return TerminateSqlStatementResponse
func (client *Client) TerminateSqlStatementWithOptions(workspaceId *string, statementId *string, request *TerminateSqlStatementRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *TerminateSqlStatementResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("TerminateSqlStatement"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/interactive/v1/workspace/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/statement/" + dara.PercentEncode(dara.StringValue(statementId)) + "/terminate"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &TerminateSqlStatementResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Terminates an SQL query task.
//
// @param request - TerminateSqlStatementRequest
//
// @return TerminateSqlStatementResponse
func (client *Client) TerminateSqlStatement(workspaceId *string, statementId *string, request *TerminateSqlStatementRequest) (_result *TerminateSqlStatementResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &TerminateSqlStatementResponse{}
	_body, _err := client.TerminateSqlStatementWithOptions(workspaceId, statementId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes tags.
//
// @param tmpReq - UntagResourcesRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UntagResourcesResponse
func (client *Client) UntagResourcesWithOptions(tmpReq *UntagResourcesRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UntagResourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UntagResourcesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ResourceId) {
		request.ResourceIdShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ResourceId, dara.String("resourceId"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.TagKey) {
		request.TagKeyShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TagKey, dara.String("tagKey"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.All) {
		query["all"] = request.All
	}

	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResourceIdShrink) {
		query["resourceId"] = request.ResourceIdShrink
	}

	if !dara.IsNil(request.ResourceType) {
		query["resourceType"] = request.ResourceType
	}

	if !dara.IsNil(request.TagKeyShrink) {
		query["tagKey"] = request.TagKeyShrink
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UntagResources"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/tags"),
		Method:      dara.String("DELETE"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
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
// Deletes tags.
//
// @param request - UntagResourcesRequest
//
// @return UntagResourcesResponse
func (client *Client) UntagResources(request *UntagResourcesRequest) (_result *UntagResourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UntagResourcesResponse{}
	_body, _err := client.UntagResourcesWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates Kyuubi Gateway.
//
// @param request - UpdateKyuubiServiceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateKyuubiServiceResponse
func (client *Client) UpdateKyuubiServiceWithOptions(workspaceId *string, kyuubiServiceId *string, request *UpdateKyuubiServiceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateKyuubiServiceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ComputeInstance) {
		body["computeInstance"] = request.ComputeInstance
	}

	if !dara.IsNil(request.ExpectedReplica) {
		body["expectedReplica"] = request.ExpectedReplica
	}

	if !dara.IsNil(request.KyuubiConfigs) {
		body["kyuubiConfigs"] = request.KyuubiConfigs
	}

	if !dara.IsNil(request.KyuubiReleaseVersion) {
		body["kyuubiReleaseVersion"] = request.KyuubiReleaseVersion
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.PublicEndpointEnabled) {
		body["publicEndpointEnabled"] = request.PublicEndpointEnabled
	}

	if !dara.IsNil(request.Queue) {
		body["queue"] = request.Queue
	}

	if !dara.IsNil(request.Refresh) {
		body["refresh"] = request.Refresh
	}

	if !dara.IsNil(request.ReleaseVersion) {
		body["releaseVersion"] = request.ReleaseVersion
	}

	if !dara.IsNil(request.Replica) {
		body["replica"] = request.Replica
	}

	if !dara.IsNil(request.Restart) {
		body["restart"] = request.Restart
	}

	if !dara.IsNil(request.Scale) {
		body["scale"] = request.Scale
	}

	if !dara.IsNil(request.SparkConfigs) {
		body["sparkConfigs"] = request.SparkConfigs
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateKyuubiService"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/kyuubi/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/" + dara.PercentEncode(dara.StringValue(kyuubiServiceId))),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateKyuubiServiceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates Kyuubi Gateway.
//
// @param request - UpdateKyuubiServiceRequest
//
// @return UpdateKyuubiServiceResponse
func (client *Client) UpdateKyuubiService(workspaceId *string, kyuubiServiceId *string, request *UpdateKyuubiServiceRequest) (_result *UpdateKyuubiServiceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateKyuubiServiceResponse{}
	_body, _err := client.UpdateKyuubiServiceWithOptions(workspaceId, kyuubiServiceId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the authentication token for Kyuubi Gateway.
//
// @param request - UpdateKyuubiTokenRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateKyuubiTokenResponse
func (client *Client) UpdateKyuubiTokenWithOptions(workspaceId *string, kyuubiServiceId *string, tokenId *string, request *UpdateKyuubiTokenRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateKyuubiTokenResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AutoExpireConfiguration) {
		body["autoExpireConfiguration"] = request.AutoExpireConfiguration
	}

	if !dara.IsNil(request.MemberArns) {
		body["memberArns"] = request.MemberArns
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.SparkRole) {
		body["sparkRole"] = request.SparkRole
	}

	if !dara.IsNil(request.Token) {
		body["token"] = request.Token
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateKyuubiToken"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/kyuubiService/" + dara.PercentEncode(dara.StringValue(kyuubiServiceId)) + "/token/" + dara.PercentEncode(dara.StringValue(tokenId))),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateKyuubiTokenResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the authentication token for Kyuubi Gateway.
//
// @param request - UpdateKyuubiTokenRequest
//
// @return UpdateKyuubiTokenResponse
func (client *Client) UpdateKyuubiToken(workspaceId *string, kyuubiServiceId *string, tokenId *string, request *UpdateKyuubiTokenRequest) (_result *UpdateKyuubiTokenResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateKyuubiTokenResponse{}
	_body, _err := client.UpdateKyuubiTokenWithOptions(workspaceId, kyuubiServiceId, tokenId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a Livy gateway.
//
// @param request - UpdateLivyComputeRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateLivyComputeResponse
func (client *Client) UpdateLivyComputeWithOptions(workspaceBizId *string, livyComputeId *string, request *UpdateLivyComputeRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateLivyComputeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AuthType) {
		body["authType"] = request.AuthType
	}

	if !dara.IsNil(request.AutoStartConfiguration) {
		body["autoStartConfiguration"] = request.AutoStartConfiguration
	}

	if !dara.IsNil(request.AutoStopConfiguration) {
		body["autoStopConfiguration"] = request.AutoStopConfiguration
	}

	if !dara.IsNil(request.CpuLimit) {
		body["cpuLimit"] = request.CpuLimit
	}

	if !dara.IsNil(request.DisplayReleaseVersion) {
		body["displayReleaseVersion"] = request.DisplayReleaseVersion
	}

	if !dara.IsNil(request.EnablePublic) {
		body["enablePublic"] = request.EnablePublic
	}

	if !dara.IsNil(request.EnvironmentId) {
		body["environmentId"] = request.EnvironmentId
	}

	if !dara.IsNil(request.Fusion) {
		body["fusion"] = request.Fusion
	}

	if !dara.IsNil(request.LivyReleaseVersion) {
		body["livyReleaseVersion"] = request.LivyReleaseVersion
	}

	if !dara.IsNil(request.LivyServerConf) {
		body["livyServerConf"] = request.LivyServerConf
	}

	if !dara.IsNil(request.LivyVersion) {
		body["livyVersion"] = request.LivyVersion
	}

	if !dara.IsNil(request.MemoryLimit) {
		body["memoryLimit"] = request.MemoryLimit
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.NetworkName) {
		body["networkName"] = request.NetworkName
	}

	if !dara.IsNil(request.QueueName) {
		body["queueName"] = request.QueueName
	}

	if !dara.IsNil(request.ReleaseVersion) {
		body["releaseVersion"] = request.ReleaseVersion
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateLivyCompute"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/interactive/v1/workspace/" + dara.PercentEncode(dara.StringValue(workspaceBizId)) + "/livycompute/" + dara.PercentEncode(dara.StringValue(livyComputeId))),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateLivyComputeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a Livy gateway.
//
// @param request - UpdateLivyComputeRequest
//
// @return UpdateLivyComputeResponse
func (client *Client) UpdateLivyCompute(workspaceBizId *string, livyComputeId *string, request *UpdateLivyComputeRequest) (_result *UpdateLivyComputeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateLivyComputeResponse{}
	_body, _err := client.UpdateLivyComputeWithOptions(workspaceBizId, livyComputeId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a workflow definition and scheduling.
//
// @param tmpReq - UpdateProcessDefinitionWithScheduleRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateProcessDefinitionWithScheduleResponse
func (client *Client) UpdateProcessDefinitionWithScheduleWithOptions(bizId *string, code *string, tmpReq *UpdateProcessDefinitionWithScheduleRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateProcessDefinitionWithScheduleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateProcessDefinitionWithScheduleShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.GlobalParams) {
		request.GlobalParamsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.GlobalParams, dara.String("globalParams"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Schedule) {
		request.ScheduleShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Schedule, dara.String("schedule"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Tags) {
		request.TagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tags, dara.String("tags"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.TaskDefinitionJson) {
		request.TaskDefinitionJsonShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TaskDefinitionJson, dara.String("taskDefinitionJson"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.TaskRelationJson) {
		request.TaskRelationJsonShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.TaskRelationJson, dara.String("taskRelationJson"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AlertEmailAddress) {
		query["alertEmailAddress"] = request.AlertEmailAddress
	}

	if !dara.IsNil(request.Description) {
		query["description"] = request.Description
	}

	if !dara.IsNil(request.ExecutionType) {
		query["executionType"] = request.ExecutionType
	}

	if !dara.IsNil(request.GlobalParamsShrink) {
		query["globalParams"] = request.GlobalParamsShrink
	}

	if !dara.IsNil(request.Name) {
		query["name"] = request.Name
	}

	if !dara.IsNil(request.ProductNamespace) {
		query["productNamespace"] = request.ProductNamespace
	}

	if !dara.IsNil(request.Publish) {
		query["publish"] = request.Publish
	}

	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	if !dara.IsNil(request.ReleaseState) {
		query["releaseState"] = request.ReleaseState
	}

	if !dara.IsNil(request.ResourceQueue) {
		query["resourceQueue"] = request.ResourceQueue
	}

	if !dara.IsNil(request.RetryTimes) {
		query["retryTimes"] = request.RetryTimes
	}

	if !dara.IsNil(request.RunAs) {
		query["runAs"] = request.RunAs
	}

	if !dara.IsNil(request.ScheduleShrink) {
		query["schedule"] = request.ScheduleShrink
	}

	if !dara.IsNil(request.TagsShrink) {
		query["tags"] = request.TagsShrink
	}

	if !dara.IsNil(request.TaskDefinitionJsonShrink) {
		query["taskDefinitionJson"] = request.TaskDefinitionJsonShrink
	}

	if !dara.IsNil(request.TaskParallelism) {
		query["taskParallelism"] = request.TaskParallelism
	}

	if !dara.IsNil(request.TaskRelationJsonShrink) {
		query["taskRelationJson"] = request.TaskRelationJsonShrink
	}

	if !dara.IsNil(request.Timeout) {
		query["timeout"] = request.Timeout
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateProcessDefinitionWithSchedule"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/dolphinscheduler/projects/" + dara.PercentEncode(dara.StringValue(bizId)) + "/process-definition/" + dara.PercentEncode(dara.StringValue(code))),
		Method:      dara.String("PUT"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateProcessDefinitionWithScheduleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a workflow definition and scheduling.
//
// @param request - UpdateProcessDefinitionWithScheduleRequest
//
// @return UpdateProcessDefinitionWithScheduleResponse
func (client *Client) UpdateProcessDefinitionWithSchedule(bizId *string, code *string, request *UpdateProcessDefinitionWithScheduleRequest) (_result *UpdateProcessDefinitionWithScheduleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateProcessDefinitionWithScheduleResponse{}
	_body, _err := client.UpdateProcessDefinitionWithScheduleWithOptions(bizId, code, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates a Ray cluster.
//
// @param request - UpdateRayClusterRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateRayClusterResponse
func (client *Client) UpdateRayClusterWithOptions(workspaceId *string, clusterId *string, request *UpdateRayClusterRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateRayClusterResponse, _err error) {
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

	if !dara.IsNil(request.DisplayReleaseVersion) {
		body["displayReleaseVersion"] = request.DisplayReleaseVersion
	}

	if !dara.IsNil(request.EnableMetricsUpload) {
		body["enableMetricsUpload"] = request.EnableMetricsUpload
	}

	if !dara.IsNil(request.ExtraParam) {
		body["extraParam"] = request.ExtraParam
	}

	if !dara.IsNil(request.HeadSpec) {
		body["headSpec"] = request.HeadSpec
	}

	if !dara.IsNil(request.Name) {
		body["name"] = request.Name
	}

	if !dara.IsNil(request.NetworkServiceName) {
		body["networkServiceName"] = request.NetworkServiceName
	}

	if !dara.IsNil(request.SlsLogStore) {
		body["slsLogStore"] = request.SlsLogStore
	}

	if !dara.IsNil(request.SlsProject) {
		body["slsProject"] = request.SlsProject
	}

	if !dara.IsNil(request.VolumeIds) {
		body["volumeIds"] = request.VolumeIds
	}

	if !dara.IsNil(request.WorkerSpec) {
		body["workerSpec"] = request.WorkerSpec
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateRayCluster"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/" + dara.PercentEncode(dara.StringValue(workspaceId)) + "/rayCluster/" + dara.PercentEncode(dara.StringValue(clusterId))),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateRayClusterResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a Ray cluster.
//
// @param request - UpdateRayClusterRequest
//
// @return UpdateRayClusterResponse
func (client *Client) UpdateRayCluster(workspaceId *string, clusterId *string, request *UpdateRayClusterRequest) (_result *UpdateRayClusterResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateRayClusterResponse{}
	_body, _err := client.UpdateRayClusterWithOptions(workspaceId, clusterId, request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates the attributes of a workspace.
//
// @param request - UpdateWorkspaceRequest
//
// @param headers - map
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateWorkspaceResponse
func (client *Client) UpdateWorkspaceWithOptions(request *UpdateWorkspaceRequest, headers map[string]*string, runtime *dara.RuntimeOptions) (_result *UpdateWorkspaceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["regionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Cu) {
		body["cu"] = request.Cu
	}

	if !dara.IsNil(request.Gpu) {
		body["gpu"] = request.Gpu
	}

	if !dara.IsNil(request.GpuSpec) {
		body["gpuSpec"] = request.GpuSpec
	}

	if !dara.IsNil(request.GpuSubscription) {
		body["gpuSubscription"] = request.GpuSubscription
	}

	if !dara.IsNil(request.IpWhiteList) {
		body["ipWhiteList"] = request.IpWhiteList
	}

	if !dara.IsNil(request.ResourceGroupId) {
		body["resourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.Subscription) {
		body["subscription"] = request.Subscription
	}

	if !dara.IsNil(request.WorkspaceId) {
		body["workspaceId"] = request.WorkspaceId
	}

	if !dara.IsNil(request.WorkspaceName) {
		body["workspaceName"] = request.WorkspaceName
	}

	req := &openapiutil.OpenApiRequest{
		Headers: headers,
		Query:   openapiutil.Query(query),
		Body:    openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateWorkspace"),
		Version:     dara.String("2023-08-08"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/api/v1/workspaces/update"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("ROA"),
		ReqBodyType: dara.String("json"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateWorkspaceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the attributes of a workspace.
//
// @param request - UpdateWorkspaceRequest
//
// @return UpdateWorkspaceResponse
func (client *Client) UpdateWorkspace(request *UpdateWorkspaceRequest) (_result *UpdateWorkspaceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	headers := make(map[string]*string)
	_result = &UpdateWorkspaceResponse{}
	_body, _err := client.UpdateWorkspaceWithOptions(request, headers, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

var _darabonbaProductVersion = func() string {
	info, ok := _uaDebug.ReadBuildInfo()
	if !ok {
		return "u"
	}
	pkg := _uaReflect.TypeOf((*Client)(nil)).Elem().PkgPath()
	for _, dep := range info.Deps {
		if dep.Path != pkg && dep.Path+"/client" != pkg {
			continue
		}
		if dep.Replace != nil {
			dep = dep.Replace
		}
		if _uaStrings.HasPrefix(dep.Version, "v") {
			return dep.Version
		}
	}
	return "u"
}()
