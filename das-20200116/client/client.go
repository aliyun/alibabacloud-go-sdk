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
	client.ProductId = dara.String("DAS")
	gatewayClient, _err := gatewayclient.NewClient()
	if _err != nil {
		return _err
	}

	client.Spi = gatewayClient
	client.EndpointRule = dara.String("central")
	client.EndpointMap = map[string]*string{
		"cn-shanghai":           dara.String("das.cn-shanghai.aliyuncs.com"),
		"cn-beijing":            dara.String("das.cn-beijing.aliyuncs.com"),
		"cn-wulanchabu":         dara.String("das.cn-wulanchabu.aliyuncs.com"),
		"cn-qingdao":            dara.String("das.cn-qingdao.aliyuncs.com"),
		"cn-hongkong":           dara.String("das.cn-hongkong.aliyuncs.com"),
		"cn-heyuan":             dara.String("das.cn-heyuan.aliyuncs.com"),
		"cn-zhangjiakou":        dara.String("das.cn-zhangjiakou.aliyuncs.com"),
		"cn-shenzhen":           dara.String("das.cn-shenzhen.aliyuncs.com"),
		"ap-northeast-2":        dara.String("das.ap-northeast-2.aliyuncs.com"),
		"ap-northeast-1":        dara.String("das.ap-northeast-1.aliyuncs.com"),
		"cn-chengdu":            dara.String("das.cn-chengdu.aliyuncs.com"),
		"cn-guangzhou":          dara.String("das.cn-guangzhou.aliyuncs.com"),
		"ap-southeast-1":        dara.String("das.ap-southeast-1.aliyuncs.com"),
		"ap-southeast-3":        dara.String("das.ap-southeast-3.aliyuncs.com"),
		"cn-huhehaote":          dara.String("das.cn-huhehaote.aliyuncs.com"),
		"ap-southeast-5":        dara.String("das.ap-southeast-5.aliyuncs.com"),
		"ap-southeast-6":        dara.String("das.ap-southeast-6.aliyuncs.com"),
		"ap-southeast-7":        dara.String("das.ap-southeast-7.aliyuncs.com"),
		"ap-southeast-8":        dara.String("das.ap-southeast-8.aliyuncs.com"),
		"cn-hangzhou":           dara.String("das.cn-hangzhou.aliyuncs.com"),
		"us-east-1":             dara.String("das.us-east-1.aliyuncs.com"),
		"sa-east-1":             dara.String("das.sa-east-1.aliyuncs.com"),
		"eu-west-1":             dara.String("das.eu-west-1.aliyuncs.com"),
		"eu-west-2":             dara.String("das.eu-west-2.aliyuncs.com"),
		"us-west-1":             dara.String("das.us-west-1.aliyuncs.com"),
		"eu-central-1":          dara.String("das.eu-central-1.aliyuncs.com"),
		"na-south-1":            dara.String("das.na-south-1.aliyuncs.com"),
		"me-east-1":             dara.String("das.me-east-1.aliyuncs.com"),
		"me-central-1":          dara.String("das.me-central-1.aliyuncs.com"),
		"cn-hangzhou-finance":   dara.String("das.cn-hangzhou-finance.aliyuncs.com"),
		"cn-shenzhen-finance-1": dara.String("das.cn-shenzhen-finance-1.aliyuncs.com"),
		"cn-beijing-finance-1":  dara.String("das.cn-beijing-finance-1.aliyuncs.com"),
		"cn-shanghai-finance-1": dara.String("das.cn-shanghai-finance-1.aliyuncs.com"),
		"cn-north-2-gov-1":      dara.String("das.cn-north-2-gov-1.aliyuncs.com"),
	}
	_err = client.CheckConfig(config)
	if _err != nil {
		return _err
	}
	client.Endpoint, _err = client.GetEndpoint(dara.String("das"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// Calls the AddHDMInstance operation to connect a database instance to Database Autonomy Service (DAS).
//
// Description:
//
// Before you begin:
//
// - Use the latest version of the Alibaba Cloud or DAS SDK.
//
// - When calling DAS by using the SDK, set the region to cn-shanghai.
//
// @param request - AddHDMInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AddHDMInstanceResponse
func (client *Client) AddHDMInstanceWithOptions(request *AddHDMInstanceRequest, runtime *dara.RuntimeOptions) (_result *AddHDMInstanceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Engine) {
		query["Engine"] = request.Engine
	}

	if !dara.IsNil(request.FlushAccount) {
		query["FlushAccount"] = request.FlushAccount
	}

	if !dara.IsNil(request.InstanceAlias) {
		query["InstanceAlias"] = request.InstanceAlias
	}

	if !dara.IsNil(request.InstanceArea) {
		query["InstanceArea"] = request.InstanceArea
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Ip) {
		query["Ip"] = request.Ip
	}

	if !dara.IsNil(request.NetworkType) {
		query["NetworkType"] = request.NetworkType
	}

	if !dara.IsNil(request.Password) {
		query["Password"] = request.Password
	}

	if !dara.IsNil(request.Port) {
		query["Port"] = request.Port
	}

	if !dara.IsNil(request.Region) {
		query["Region"] = request.Region
	}

	if !dara.IsNil(request.Username) {
		query["Username"] = request.Username
	}

	if !dara.IsNil(request.VpcId) {
		query["VpcId"] = request.VpcId
	}

	if !dara.IsNil(request.Context) {
		query["__context"] = request.Context
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AddHDMInstance"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AddHDMInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Calls the AddHDMInstance operation to connect a database instance to Database Autonomy Service (DAS).
//
// Description:
//
// Before you begin:
//
// - Use the latest version of the Alibaba Cloud or DAS SDK.
//
// - When calling DAS by using the SDK, set the region to cn-shanghai.
//
// @param request - AddHDMInstanceRequest
//
// @return AddHDMInstanceResponse
func (client *Client) AddHDMInstance(request *AddHDMInstanceRequest) (_result *AddHDMInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AddHDMInstanceResponse{}
	_body, _err := client.AddHDMInstanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Provides an asynchronous logic interface for DAS large language model capabilities.
//
// Description:
//
// Before you begin:
//
// - Use the latest version of the Alibaba Cloud or DAS SDK.
//
// - When you use the SDK to call DAS, set the region to cn-shanghai.
//
// - Only database instances with DAS Enterprise Edition enabled support creating offline tasks. For the databases and regions supported by each edition of DAS Enterprise Edition, see [DAS editions and supported features](https://help.aliyun.com/document_detail/156204.html).
//
// For more methods and examples of using the Chat API to interact with DAS Agent, see [Best practices for DAS Agent interaction (Chat API integration)](https://www.alibabacloud.com/help/en/das/developer-reference/chat-api-best-practice).
//
// @param request - ChatRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ChatResponse
func (client *Client) ChatWithSSE(request *ChatRequest, runtime *dara.RuntimeOptions, _yield chan *ChatResponse, _yieldErr chan error) {
	defer close(_yield)
	client.chatWithSSE_opYieldFunc(_yield, _yieldErr, request, runtime)
	return
}

// Summary:
//
// Provides an asynchronous logic interface for DAS large language model capabilities.
//
// Description:
//
// Before you begin:
//
// - Use the latest version of the Alibaba Cloud or DAS SDK.
//
// - When you use the SDK to call DAS, set the region to cn-shanghai.
//
// - Only database instances with DAS Enterprise Edition enabled support creating offline tasks. For the databases and regions supported by each edition of DAS Enterprise Edition, see [DAS editions and supported features](https://help.aliyun.com/document_detail/156204.html).
//
// For more methods and examples of using the Chat API to interact with DAS Agent, see [Best practices for DAS Agent interaction (Chat API integration)](https://www.alibabacloud.com/help/en/das/developer-reference/chat-api-best-practice).
//
// @param request - ChatRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ChatResponse
func (client *Client) ChatWithOptions(request *ChatRequest, runtime *dara.RuntimeOptions) (_result *ChatResponse, _err error) {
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

	if !dara.IsNil(request.ForwardedProps) {
		query["ForwardedProps"] = request.ForwardedProps
	}

	if !dara.IsNil(request.Message) {
		query["Message"] = request.Message
	}

	if !dara.IsNil(request.Resume) {
		query["Resume"] = request.Resume
	}

	if !dara.IsNil(request.SessionId) {
		query["SessionId"] = request.SessionId
	}

	if !dara.IsNil(request.Summary) {
		query["Summary"] = request.Summary
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("Chat"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ChatResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Provides an asynchronous logic interface for DAS large language model capabilities.
//
// Description:
//
// Before you begin:
//
// - Use the latest version of the Alibaba Cloud or DAS SDK.
//
// - When you use the SDK to call DAS, set the region to cn-shanghai.
//
// - Only database instances with DAS Enterprise Edition enabled support creating offline tasks. For the databases and regions supported by each edition of DAS Enterprise Edition, see [DAS editions and supported features](https://help.aliyun.com/document_detail/156204.html).
//
// For more methods and examples of using the Chat API to interact with DAS Agent, see [Best practices for DAS Agent interaction (Chat API integration)](https://www.alibabacloud.com/help/en/das/developer-reference/chat-api-best-practice).
//
// @param request - ChatRequest
//
// @return ChatResponse
func (client *Client) Chat(request *ChatRequest) (_result *ChatResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ChatResponse{}
	_body, _err := client.ChatWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a cache analysis task by calling the CreateCacheAnalysisJob operation.
//
// Description:
//
// Before you begin:
//
// - Use the latest version of the Alibaba Cloud or DAS SDK.
//
// - When calling DAS by using the SDK, set the region to cn-shanghai.
//
// - Only Redis data structures and the following Tair-developed data structures are supported for analysis: TairString, TairHash, TairGIS, TairBloom, TairDoc, TairCpc, and TairZset. Other Tair-developed data structures are not supported.
//
// - If the specifications of the target instance have been changed, backup files generated before the change cannot be analyzed.
//
// - Tair ESSD-based instances are not supported.
//
// @param request - CreateCacheAnalysisJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCacheAnalysisJobResponse
func (client *Client) CreateCacheAnalysisJobWithOptions(request *CreateCacheAnalysisJobRequest, runtime *dara.RuntimeOptions) (_result *CreateCacheAnalysisJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BackupSetId) {
		query["BackupSetId"] = request.BackupSetId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		query["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.Separators) {
		query["Separators"] = request.Separators
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCacheAnalysisJob"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCacheAnalysisJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a cache analysis task by calling the CreateCacheAnalysisJob operation.
//
// Description:
//
// Before you begin:
//
// - Use the latest version of the Alibaba Cloud or DAS SDK.
//
// - When calling DAS by using the SDK, set the region to cn-shanghai.
//
// - Only Redis data structures and the following Tair-developed data structures are supported for analysis: TairString, TairHash, TairGIS, TairBloom, TairDoc, TairCpc, and TairZset. Other Tair-developed data structures are not supported.
//
// - If the specifications of the target instance have been changed, backup files generated before the change cannot be analyzed.
//
// - Tair ESSD-based instances are not supported.
//
// @param request - CreateCacheAnalysisJobRequest
//
// @return CreateCacheAnalysisJobResponse
func (client *Client) CreateCacheAnalysisJob(request *CreateCacheAnalysisJobRequest) (_result *CreateCacheAnalysisJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateCacheAnalysisJobResponse{}
	_body, _err := client.CreateCacheAnalysisJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a stress testing task.
//
// Description:
//
// Database Autonomy Service (DAS) provides intelligent stress testing features to help you authenticate whether your instance specifications need to be scaled up to effectively handle service traffic peaks. For more information, see [Intelligent stress testing](https://help.aliyun.com/document_detail/155068.html). The database must meet the following prerequisites:
//
//   - The source database supports only ApsaraDB RDS for MySQL high availability series or RDS Enterprise Edition, or PolarDB for MySQL Cluster Edition.
//
//   - The target database instance is an ApsaraDB RDS for MySQL or PolarDB for MySQL instance.
//
//   - The instance is connected to DAS. For details, see [Connect an Alibaba Cloud database instance](https://help.aliyun.com/document_detail/65405.html).
//
//   - DAS Enterprise Edition must be active. For details, see [DAS Enterprise Edition](https://help.aliyun.com/document_detail/190912.html).
//
// @param request - CreateCloudBenchTasksRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCloudBenchTasksResponse
func (client *Client) CreateCloudBenchTasksWithOptions(request *CreateCloudBenchTasksRequest, runtime *dara.RuntimeOptions) (_result *CreateCloudBenchTasksResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Amount) {
		query["Amount"] = request.Amount
	}

	if !dara.IsNil(request.BackupId) {
		query["BackupId"] = request.BackupId
	}

	if !dara.IsNil(request.BackupTime) {
		query["BackupTime"] = request.BackupTime
	}

	if !dara.IsNil(request.ClientType) {
		query["ClientType"] = request.ClientType
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.DstConnectionString) {
		query["DstConnectionString"] = request.DstConnectionString
	}

	if !dara.IsNil(request.DstInstanceId) {
		query["DstInstanceId"] = request.DstInstanceId
	}

	if !dara.IsNil(request.DstPort) {
		query["DstPort"] = request.DstPort
	}

	if !dara.IsNil(request.DstSuperAccount) {
		query["DstSuperAccount"] = request.DstSuperAccount
	}

	if !dara.IsNil(request.DstSuperPassword) {
		query["DstSuperPassword"] = request.DstSuperPassword
	}

	if !dara.IsNil(request.DstType) {
		query["DstType"] = request.DstType
	}

	if !dara.IsNil(request.DtsJobClass) {
		query["DtsJobClass"] = request.DtsJobClass
	}

	if !dara.IsNil(request.DtsJobId) {
		query["DtsJobId"] = request.DtsJobId
	}

	if !dara.IsNil(request.EndState) {
		query["EndState"] = request.EndState
	}

	if !dara.IsNil(request.GatewayVpcId) {
		query["GatewayVpcId"] = request.GatewayVpcId
	}

	if !dara.IsNil(request.GatewayVpcIp) {
		query["GatewayVpcIp"] = request.GatewayVpcIp
	}

	if !dara.IsNil(request.Rate) {
		query["Rate"] = request.Rate
	}

	if !dara.IsNil(request.RequestDuration) {
		query["RequestDuration"] = request.RequestDuration
	}

	if !dara.IsNil(request.RequestEndTime) {
		query["RequestEndTime"] = request.RequestEndTime
	}

	if !dara.IsNil(request.RequestStartTime) {
		query["RequestStartTime"] = request.RequestStartTime
	}

	if !dara.IsNil(request.SmartPressureTime) {
		query["SmartPressureTime"] = request.SmartPressureTime
	}

	if !dara.IsNil(request.SrcInstanceId) {
		query["SrcInstanceId"] = request.SrcInstanceId
	}

	if !dara.IsNil(request.SrcPublicIp) {
		query["SrcPublicIp"] = request.SrcPublicIp
	}

	if !dara.IsNil(request.SrcSuperAccount) {
		query["SrcSuperAccount"] = request.SrcSuperAccount
	}

	if !dara.IsNil(request.SrcSuperPassword) {
		query["SrcSuperPassword"] = request.SrcSuperPassword
	}

	if !dara.IsNil(request.TaskType) {
		query["TaskType"] = request.TaskType
	}

	if !dara.IsNil(request.WorkDir) {
		query["WorkDir"] = request.WorkDir
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCloudBenchTasks"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCloudBenchTasksResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a stress testing task.
//
// Description:
//
// Database Autonomy Service (DAS) provides intelligent stress testing features to help you authenticate whether your instance specifications need to be scaled up to effectively handle service traffic peaks. For more information, see [Intelligent stress testing](https://help.aliyun.com/document_detail/155068.html). The database must meet the following prerequisites:
//
//   - The source database supports only ApsaraDB RDS for MySQL high availability series or RDS Enterprise Edition, or PolarDB for MySQL Cluster Edition.
//
//   - The target database instance is an ApsaraDB RDS for MySQL or PolarDB for MySQL instance.
//
//   - The instance is connected to DAS. For details, see [Connect an Alibaba Cloud database instance](https://help.aliyun.com/document_detail/65405.html).
//
//   - DAS Enterprise Edition must be active. For details, see [DAS Enterprise Edition](https://help.aliyun.com/document_detail/190912.html).
//
// @param request - CreateCloudBenchTasksRequest
//
// @return CreateCloudBenchTasksResponse
func (client *Client) CreateCloudBenchTasks(request *CreateCloudBenchTasksRequest) (_result *CreateCloudBenchTasksResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateCloudBenchTasksResponse{}
	_body, _err := client.CreateCloudBenchTasksWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a diagnostic report.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
// - If you use an Alibaba Cloud SDK, make sure that the aliyun-sdk-core version is later than 4.3.3. We recommend that you use the latest version.
//
// - The version of Database Autonomy Service (DAS) SDK must be 1.0.3 or later.
//
// - If you use an SDK to call DAS, you must set the region to cn-shanghai.
//
// - This operation supports the following database engines:
//
//   - RDS MySQL
//
//   - PolarDB for MySQL
//
//   - Redis
//
// @param request - CreateDiagnosticReportRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDiagnosticReportResponse
func (client *Client) CreateDiagnosticReportWithOptions(request *CreateDiagnosticReportRequest, runtime *dara.RuntimeOptions) (_result *CreateDiagnosticReportResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceId) {
		query["DBInstanceId"] = request.DBInstanceId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDiagnosticReport"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDiagnosticReportResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a diagnostic report.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
// - If you use an Alibaba Cloud SDK, make sure that the aliyun-sdk-core version is later than 4.3.3. We recommend that you use the latest version.
//
// - The version of Database Autonomy Service (DAS) SDK must be 1.0.3 or later.
//
// - If you use an SDK to call DAS, you must set the region to cn-shanghai.
//
// - This operation supports the following database engines:
//
//   - RDS MySQL
//
//   - PolarDB for MySQL
//
//   - Redis
//
// @param request - CreateDiagnosticReportRequest
//
// @return CreateDiagnosticReportResponse
func (client *Client) CreateDiagnosticReport(request *CreateDiagnosticReportRequest) (_result *CreateDiagnosticReportResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateDiagnosticReportResponse{}
	_body, _err := client.CreateDiagnosticReportWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a task to terminate sessions.
//
// Description:
//
// - This operation is applicable only to ApsaraDB RDS for MySQL and PolarDB for MySQL instances.
//
// - When you use the Alibaba Cloud SDK or the DAS SDK, use the latest version.
//
// - When you use an SDK to call DAS, you must specify the region as cn-shanghai.
//
// @param request - CreateKillInstanceSessionTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateKillInstanceSessionTaskResponse
func (client *Client) CreateKillInstanceSessionTaskWithOptions(request *CreateKillInstanceSessionTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateKillInstanceSessionTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DbUser) {
		query["DbUser"] = request.DbUser
	}

	if !dara.IsNil(request.DbUserPassword) {
		query["DbUserPassword"] = request.DbUserPassword
	}

	if !dara.IsNil(request.IgnoredUsers) {
		query["IgnoredUsers"] = request.IgnoredUsers
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.KillAllSessions) {
		query["KillAllSessions"] = request.KillAllSessions
	}

	if !dara.IsNil(request.NodeId) {
		query["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.SessionIds) {
		query["SessionIds"] = request.SessionIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateKillInstanceSessionTask"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateKillInstanceSessionTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a task to terminate sessions.
//
// Description:
//
// - This operation is applicable only to ApsaraDB RDS for MySQL and PolarDB for MySQL instances.
//
// - When you use the Alibaba Cloud SDK or the DAS SDK, use the latest version.
//
// - When you use an SDK to call DAS, you must specify the region as cn-shanghai.
//
// @param request - CreateKillInstanceSessionTaskRequest
//
// @return CreateKillInstanceSessionTaskResponse
func (client *Client) CreateKillInstanceSessionTask(request *CreateKillInstanceSessionTaskRequest) (_result *CreateKillInstanceSessionTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateKillInstanceSessionTaskResponse{}
	_body, _err := client.CreateKillInstanceSessionTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// 创建结束会话的任务
//
// @param request - CreateKillInstanceSessionTaskWithMaintainUserRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateKillInstanceSessionTaskWithMaintainUserResponse
func (client *Client) CreateKillInstanceSessionTaskWithMaintainUserWithOptions(request *CreateKillInstanceSessionTaskWithMaintainUserRequest, runtime *dara.RuntimeOptions) (_result *CreateKillInstanceSessionTaskWithMaintainUserResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.IgnoredUsers) {
		query["IgnoredUsers"] = request.IgnoredUsers
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.KillAllSessions) {
		query["KillAllSessions"] = request.KillAllSessions
	}

	if !dara.IsNil(request.NodeId) {
		query["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.SessionIds) {
		query["SessionIds"] = request.SessionIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateKillInstanceSessionTaskWithMaintainUser"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateKillInstanceSessionTaskWithMaintainUserResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// 创建结束会话的任务
//
// @param request - CreateKillInstanceSessionTaskWithMaintainUserRequest
//
// @return CreateKillInstanceSessionTaskWithMaintainUserResponse
func (client *Client) CreateKillInstanceSessionTaskWithMaintainUser(request *CreateKillInstanceSessionTaskWithMaintainUserRequest) (_result *CreateKillInstanceSessionTaskWithMaintainUserResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateKillInstanceSessionTaskWithMaintainUserResponse{}
	_body, _err := client.CreateKillInstanceSessionTaskWithMaintainUserWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a recent deadlock analysis task.
//
// Description:
//
// This operation creates a recent deadlock analysis task. Database Autonomy Service (DAS) analyzes the most recent deadlock log returned by SHOW ENGINE INNODB STATUS. If multiple deadlocks have occurred, DAS analyzes only the most recent one. For more information, see [Recent deadlock analysis](https://help.aliyun.com/document_detail/2858236.html).
//
// Before you begin, make sure the following prerequisites are met:
//
// - The database engine is one of the following: ApsaraDB RDS for MySQL, self-managed MySQL, PolarDB for MySQL, or PolarDB-X 2.0.
//
// - If you use the China site (Chinese) or DAS SDK, use the latest version.
//
// - When you call DAS by using the SDK, set the region to cn-shanghai.
//
// @param request - CreateLatestDeadLockAnalysisRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateLatestDeadLockAnalysisResponse
func (client *Client) CreateLatestDeadLockAnalysisWithOptions(request *CreateLatestDeadLockAnalysisRequest, runtime *dara.RuntimeOptions) (_result *CreateLatestDeadLockAnalysisResponse, _err error) {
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

	if !dara.IsNil(request.NodeId) {
		body["NodeId"] = request.NodeId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateLatestDeadLockAnalysis"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateLatestDeadLockAnalysisResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a recent deadlock analysis task.
//
// Description:
//
// This operation creates a recent deadlock analysis task. Database Autonomy Service (DAS) analyzes the most recent deadlock log returned by SHOW ENGINE INNODB STATUS. If multiple deadlocks have occurred, DAS analyzes only the most recent one. For more information, see [Recent deadlock analysis](https://help.aliyun.com/document_detail/2858236.html).
//
// Before you begin, make sure the following prerequisites are met:
//
// - The database engine is one of the following: ApsaraDB RDS for MySQL, self-managed MySQL, PolarDB for MySQL, or PolarDB-X 2.0.
//
// - If you use the China site (Chinese) or DAS SDK, use the latest version.
//
// - When you call DAS by using the SDK, set the region to cn-shanghai.
//
// @param request - CreateLatestDeadLockAnalysisRequest
//
// @return CreateLatestDeadLockAnalysisResponse
func (client *Client) CreateLatestDeadLockAnalysis(request *CreateLatestDeadLockAnalysisRequest) (_result *CreateLatestDeadLockAnalysisResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateLatestDeadLockAnalysisResponse{}
	_body, _err := client.CreateLatestDeadLockAnalysisWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Calls the CreateQueryOptimizeTag operation to add tags to target SQL statements.
//
// Description:
//
// - When using the Alibaba Cloud or DAS SDK, use the latest version.
//
// - When calling DAS by using the SDK, set the region to cn-shanghai.
//
// - This operation supports the following database engines:
//
//   - RDS MySQL
//
//   - PolarDB for MySQL
//
//   - RDS PostgreSQL
//
// @param request - CreateQueryOptimizeTagRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateQueryOptimizeTagResponse
func (client *Client) CreateQueryOptimizeTagWithOptions(request *CreateQueryOptimizeTagRequest, runtime *dara.RuntimeOptions) (_result *CreateQueryOptimizeTagResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Comments) {
		query["Comments"] = request.Comments
	}

	if !dara.IsNil(request.Engine) {
		query["Engine"] = request.Engine
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.SqlIds) {
		query["SqlIds"] = request.SqlIds
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	if !dara.IsNil(request.Tags) {
		query["Tags"] = request.Tags
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateQueryOptimizeTag"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateQueryOptimizeTagResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Calls the CreateQueryOptimizeTag operation to add tags to target SQL statements.
//
// Description:
//
// - When using the Alibaba Cloud or DAS SDK, use the latest version.
//
// - When calling DAS by using the SDK, set the region to cn-shanghai.
//
// - This operation supports the following database engines:
//
//   - RDS MySQL
//
//   - PolarDB for MySQL
//
//   - RDS PostgreSQL
//
// @param request - CreateQueryOptimizeTagRequest
//
// @return CreateQueryOptimizeTagResponse
func (client *Client) CreateQueryOptimizeTag(request *CreateQueryOptimizeTagRequest) (_result *CreateQueryOptimizeTagResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateQueryOptimizeTagResponse{}
	_body, _err := client.CreateQueryOptimizeTagWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Initiates an SQL statement diagnostics request.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
// - If you use an SDK to call Database Autonomy Service (DAS), you must set the region to cn-shanghai.
//
// - This operation supports the following database engines:
//
//   - ApsaraDB RDS for MySQL
//
//   - ApsaraDB RDS for PostgreSQL
//
//   - ApsaraDB RDS for SQL Server
//
//   - PolarDB for MySQL
//
//   - PolarDB for PostgreSQL (compatible with Oracle)
//
//   - ApsaraDB for MongoDB
//
// > The minor engine version of ApsaraDB RDS for PostgreSQL instances must be 20221230 or later. For more information about how to check and update the minor engine version of an ApsaraDB RDS for PostgreSQL instance, see [Update the minor engine version of an ApsaraDB RDS for PostgreSQL instance](https://help.aliyun.com/document_detail/146895.html).
//
// @param request - CreateRequestDiagnosisRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateRequestDiagnosisResponse
func (client *Client) CreateRequestDiagnosisWithOptions(request *CreateRequestDiagnosisRequest, runtime *dara.RuntimeOptions) (_result *CreateRequestDiagnosisResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Database) {
		query["Database"] = request.Database
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		query["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.Sql) {
		query["Sql"] = request.Sql
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateRequestDiagnosis"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateRequestDiagnosisResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Initiates an SQL statement diagnostics request.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
// - If you use an SDK to call Database Autonomy Service (DAS), you must set the region to cn-shanghai.
//
// - This operation supports the following database engines:
//
//   - ApsaraDB RDS for MySQL
//
//   - ApsaraDB RDS for PostgreSQL
//
//   - ApsaraDB RDS for SQL Server
//
//   - PolarDB for MySQL
//
//   - PolarDB for PostgreSQL (compatible with Oracle)
//
//   - ApsaraDB for MongoDB
//
// > The minor engine version of ApsaraDB RDS for PostgreSQL instances must be 20221230 or later. For more information about how to check and update the minor engine version of an ApsaraDB RDS for PostgreSQL instance, see [Update the minor engine version of an ApsaraDB RDS for PostgreSQL instance](https://help.aliyun.com/document_detail/146895.html).
//
// @param request - CreateRequestDiagnosisRequest
//
// @return CreateRequestDiagnosisResponse
func (client *Client) CreateRequestDiagnosis(request *CreateRequestDiagnosisRequest) (_result *CreateRequestDiagnosisResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateRequestDiagnosisResponse{}
	_body, _err := client.CreateRequestDiagnosisWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a cross-service whitelist template for a user.
//
// Description:
//
// Before you begin:
//
// - If you use the Alibaba Cloud or DAS SDK, use the latest version.
//
// - When you call DAS by using the SDK, set the region to cn-shanghai.
//
// - Only database instances with DAS Enterprise Edition activated support creating batch tasks. For information about the databases and regions supported by each DAS Enterprise Edition version, see [DAS editions and supported features](https://help.aliyun.com/document_detail/156204.html).
//
// Limits:
//
// The maximum number of concurrent executions is 10.
//
// @param request - CreateSecurityIPGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSecurityIPGroupResponse
func (client *Client) CreateSecurityIPGroupWithOptions(request *CreateSecurityIPGroupRequest, runtime *dara.RuntimeOptions) (_result *CreateSecurityIPGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GIpList) {
		query["GIpList"] = request.GIpList
	}

	if !dara.IsNil(request.GlobalIgName) {
		query["GlobalIgName"] = request.GlobalIgName
	}

	if !dara.IsNil(request.RegionName) {
		query["RegionName"] = request.RegionName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSecurityIPGroup"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSecurityIPGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a cross-service whitelist template for a user.
//
// Description:
//
// Before you begin:
//
// - If you use the Alibaba Cloud or DAS SDK, use the latest version.
//
// - When you call DAS by using the SDK, set the region to cn-shanghai.
//
// - Only database instances with DAS Enterprise Edition activated support creating batch tasks. For information about the databases and regions supported by each DAS Enterprise Edition version, see [DAS editions and supported features](https://help.aliyun.com/document_detail/156204.html).
//
// Limits:
//
// The maximum number of concurrent executions is 10.
//
// @param request - CreateSecurityIPGroupRequest
//
// @return CreateSecurityIPGroupResponse
func (client *Client) CreateSecurityIPGroup(request *CreateSecurityIPGroupRequest) (_result *CreateSecurityIPGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateSecurityIPGroupResponse{}
	_body, _err := client.CreateSecurityIPGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an asynchronous task for detailed data.
//
// Description:
//
// Before you begin:
//
// - Use the latest version of the Alibaba Cloud or DAS SDK.
//
// - When you call DAS operations by using the SDK, set the region to cn-shanghai.
//
// - Only database instances with DAS Enterprise Edition enabled support creating batch tasks. For information about the databases and regions supported by each DAS Enterprise Edition version, see [DAS editions and supported features](https://help.aliyun.com/document_detail/156204.html).
//
// Rate limit:
//
// The maximum number of concurrent tasks is 10.
//
// @param request - CreateSqlLogTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateSqlLogTaskResponse
func (client *Client) CreateSqlLogTaskWithOptions(request *CreateSqlLogTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateSqlLogTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Filters) {
		query["Filters"] = request.Filters
	}

	if !dara.IsNil(request.Role) {
		query["Role"] = request.Role
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.EndTime) {
		body["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceId) {
		body["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Name) {
		body["Name"] = request.Name
	}

	if !dara.IsNil(request.NodeId) {
		body["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.StartTime) {
		body["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.Type) {
		body["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateSqlLogTask"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateSqlLogTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an asynchronous task for detailed data.
//
// Description:
//
// Before you begin:
//
// - Use the latest version of the Alibaba Cloud or DAS SDK.
//
// - When you call DAS operations by using the SDK, set the region to cn-shanghai.
//
// - Only database instances with DAS Enterprise Edition enabled support creating batch tasks. For information about the databases and regions supported by each DAS Enterprise Edition version, see [DAS editions and supported features](https://help.aliyun.com/document_detail/156204.html).
//
// Rate limit:
//
// The maximum number of concurrent tasks is 10.
//
// @param request - CreateSqlLogTaskRequest
//
// @return CreateSqlLogTaskResponse
func (client *Client) CreateSqlLogTask(request *CreateSqlLogTaskRequest) (_result *CreateSqlLogTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateSqlLogTaskResponse{}
	_body, _err := client.CreateSqlLogTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a storage analysis task to query the usage details of one or more databases and tables.
//
// Description:
//
// - This operation is applicable only to ApsaraDB RDS for MySQL instances, PolarDB for MySQL clusters, and ApsaraDB for MongoDB instances.
//
// - For ApsaraDB RDS for MySQL instances and PolarDB for MySQL clusters, this operation works the same as the storage analysis feature of the previous version. Tasks generated by this operation cannot be viewed on the Storage Analysis page of the new version in the Database Autonomy Service (DAS) console. If you want to view the tasks and results, call the related API operation to obtain data and save data to your computer.
//
// - If you use an Alibaba Cloud SDK or DAS SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call operations of DAS, you must set the region ID to cn-shanghai.
//
// @param request - CreateStorageAnalysisTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateStorageAnalysisTaskResponse
func (client *Client) CreateStorageAnalysisTaskWithOptions(request *CreateStorageAnalysisTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateStorageAnalysisTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DbName) {
		query["DbName"] = request.DbName
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		query["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.TableName) {
		query["TableName"] = request.TableName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateStorageAnalysisTask"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateStorageAnalysisTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a storage analysis task to query the usage details of one or more databases and tables.
//
// Description:
//
// - This operation is applicable only to ApsaraDB RDS for MySQL instances, PolarDB for MySQL clusters, and ApsaraDB for MongoDB instances.
//
// - For ApsaraDB RDS for MySQL instances and PolarDB for MySQL clusters, this operation works the same as the storage analysis feature of the previous version. Tasks generated by this operation cannot be viewed on the Storage Analysis page of the new version in the Database Autonomy Service (DAS) console. If you want to view the tasks and results, call the related API operation to obtain data and save data to your computer.
//
// - If you use an Alibaba Cloud SDK or DAS SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call operations of DAS, you must set the region ID to cn-shanghai.
//
// @param request - CreateStorageAnalysisTaskRequest
//
// @return CreateStorageAnalysisTaskResponse
func (client *Client) CreateStorageAnalysisTask(request *CreateStorageAnalysisTaskRequest) (_result *CreateStorageAnalysisTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateStorageAnalysisTaskResponse{}
	_body, _err := client.CreateStorageAnalysisTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Confirms or rejects a pending operation in an Alibaba Cloud ApsaraDB agent session.
//
// Description:
//
// This operation responds to operation confirmation requests initiated by the ApsaraDB AI assistant during a session. It is not used to create sessions.
//
// ### Call flow
//
// 1. Initiate a chat with the ApsaraDB AI assistant, save the session ID for the current round, and continuously read the chat response stream.
//
// 2. After receiving an event where toolName is humanConfirm in ui_function_call, read the pending confirmation ID from argsText.confirmation_id. Use the session ID of the event for SessionId. Do not use call_id or query_id in place of ConfirmationId.
//
// 3. Display the pending operation and its parameters to the user, and commit this request within the confirmation time limit. Approved=true indicates that you agree to continue the execution. Approved=false indicates that the current tool call is canceled, but the entire session is not shut down. Omit ToolArgs in the current version.
//
// 4. Keep the original chat response stream open and continue reading subsequent responses or errors until the response for the current round ends. You can also call DescribeYaoChiAgentChatRecords to query saved session messages later.
//
// ### Limits
//
// - You must use the same caller identity and session ID that were used to initiate the confirmation request.
//
// - The default confirmation timeout is 120 seconds, subject to the server configuration. The tool call is automatically canceled after a timeout. A late approval cannot be used to resume the canceled execution.
//
// - Do not shut down the original chat stream before you commit the confirmation, and do not initiate a new chat round to resume the tool call. Disconnecting the original chat stream may cause the current task to be canceled.
//
// - Commit a decision for the same ConfirmationId only once. Do not use historical confirmation cards as replayable requests. If the confirmation record is invalid or cleared, the request may return Forbidden.Confirm when you commit it.
//
// - This operation only processes UUID confirmation identifiers in humanConfirm events and is not used for interruption recovery in other interaction protocols.
//
// @param request - CreateYaoChiAgentConfirmRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateYaoChiAgentConfirmResponse
func (client *Client) CreateYaoChiAgentConfirmWithOptions(request *CreateYaoChiAgentConfirmRequest, runtime *dara.RuntimeOptions) (_result *CreateYaoChiAgentConfirmResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Approved) {
		query["Approved"] = request.Approved
	}

	if !dara.IsNil(request.ConfirmationId) {
		query["ConfirmationId"] = request.ConfirmationId
	}

	if !dara.IsNil(request.SessionId) {
		query["SessionId"] = request.SessionId
	}

	if !dara.IsNil(request.ToolArgs) {
		query["ToolArgs"] = request.ToolArgs
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateYaoChiAgentConfirm"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateYaoChiAgentConfirmResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Confirms or rejects a pending operation in an Alibaba Cloud ApsaraDB agent session.
//
// Description:
//
// This operation responds to operation confirmation requests initiated by the ApsaraDB AI assistant during a session. It is not used to create sessions.
//
// ### Call flow
//
// 1. Initiate a chat with the ApsaraDB AI assistant, save the session ID for the current round, and continuously read the chat response stream.
//
// 2. After receiving an event where toolName is humanConfirm in ui_function_call, read the pending confirmation ID from argsText.confirmation_id. Use the session ID of the event for SessionId. Do not use call_id or query_id in place of ConfirmationId.
//
// 3. Display the pending operation and its parameters to the user, and commit this request within the confirmation time limit. Approved=true indicates that you agree to continue the execution. Approved=false indicates that the current tool call is canceled, but the entire session is not shut down. Omit ToolArgs in the current version.
//
// 4. Keep the original chat response stream open and continue reading subsequent responses or errors until the response for the current round ends. You can also call DescribeYaoChiAgentChatRecords to query saved session messages later.
//
// ### Limits
//
// - You must use the same caller identity and session ID that were used to initiate the confirmation request.
//
// - The default confirmation timeout is 120 seconds, subject to the server configuration. The tool call is automatically canceled after a timeout. A late approval cannot be used to resume the canceled execution.
//
// - Do not shut down the original chat stream before you commit the confirmation, and do not initiate a new chat round to resume the tool call. Disconnecting the original chat stream may cause the current task to be canceled.
//
// - Commit a decision for the same ConfirmationId only once. Do not use historical confirmation cards as replayable requests. If the confirmation record is invalid or cleared, the request may return Forbidden.Confirm when you commit it.
//
// - This operation only processes UUID confirmation identifiers in humanConfirm events and is not used for interruption recovery in other interaction protocols.
//
// @param request - CreateYaoChiAgentConfirmRequest
//
// @return CreateYaoChiAgentConfirmResponse
func (client *Client) CreateYaoChiAgentConfirm(request *CreateYaoChiAgentConfirmRequest) (_result *CreateYaoChiAgentConfirmResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateYaoChiAgentConfirmResponse{}
	_body, _err := client.CreateYaoChiAgentConfirmWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a stress testing task.
//
// Description:
//
// Call this API to delete a stress testing task. For more information, see [Intelligent stress testing](https://help.aliyun.com/document_detail/155068.html).
//
// @param request - DeleteCloudBenchTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteCloudBenchTaskResponse
func (client *Client) DeleteCloudBenchTaskWithOptions(request *DeleteCloudBenchTaskRequest, runtime *dara.RuntimeOptions) (_result *DeleteCloudBenchTaskResponse, _err error) {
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
		Action:      dara.String("DeleteCloudBenchTask"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteCloudBenchTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a stress testing task.
//
// Description:
//
// Call this API to delete a stress testing task. For more information, see [Intelligent stress testing](https://help.aliyun.com/document_detail/155068.html).
//
// @param request - DeleteCloudBenchTaskRequest
//
// @return DeleteCloudBenchTaskResponse
func (client *Client) DeleteCloudBenchTask(request *DeleteCloudBenchTaskRequest) (_result *DeleteCloudBenchTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteCloudBenchTaskResponse{}
	_body, _err := client.DeleteCloudBenchTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes a cross-product whitelist template for a user.
//
// Description:
//
// - This operation is used to delete the released DBgateway metadata from intelligent stress testing tasks created by the [CreateCloudBenchTasks](https://help.aliyun.com/document_detail/230665.html) operation.
//
// - When using the SDK to call DAS, specify the region as cn-shanghai.
//
// > When a DBGateway has no heartbeat with the access point for more than 20 seconds, the DBGateway is in the stopped state.
//
// @param request - DeleteSecurityIPGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteSecurityIPGroupResponse
func (client *Client) DeleteSecurityIPGroupWithOptions(request *DeleteSecurityIPGroupRequest, runtime *dara.RuntimeOptions) (_result *DeleteSecurityIPGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GlobalSecurityGroupId) {
		query["GlobalSecurityGroupId"] = request.GlobalSecurityGroupId
	}

	if !dara.IsNil(request.RegionName) {
		query["RegionName"] = request.RegionName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteSecurityIPGroup"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteSecurityIPGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a cross-product whitelist template for a user.
//
// Description:
//
// - This operation is used to delete the released DBgateway metadata from intelligent stress testing tasks created by the [CreateCloudBenchTasks](https://help.aliyun.com/document_detail/230665.html) operation.
//
// - When using the SDK to call DAS, specify the region as cn-shanghai.
//
// > When a DBGateway has no heartbeat with the access point for more than 20 seconds, the DBGateway is in the stopped state.
//
// @param request - DeleteSecurityIPGroupRequest
//
// @return DeleteSecurityIPGroupResponse
func (client *Client) DeleteSecurityIPGroup(request *DeleteSecurityIPGroupRequest) (_result *DeleteSecurityIPGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteSecurityIPGroupResponse{}
	_body, _err := client.DeleteSecurityIPGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes the metadata of a stopped database gateway.
//
// Description:
//
// Call this API to delete metadata for inactive database gateway instances that were created during stress testing created by the [CreateCloudBenchTasks](https://help.aliyun.com/document_detail/230665.html) operation.
//
// When you use an SDK to call the DAS service, you must specify the region as `cn-shanghai`.
//
// > A database gateway is considered "stopped" if it has not sent a heartbeat to the DAS service for more than 20 seconds.
//
// @param request - DeleteStopGatewayRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteStopGatewayResponse
func (client *Client) DeleteStopGatewayWithOptions(request *DeleteStopGatewayRequest, runtime *dara.RuntimeOptions) (_result *DeleteStopGatewayResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GatewayId) {
		query["GatewayId"] = request.GatewayId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteStopGateway"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteStopGatewayResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes the metadata of a stopped database gateway.
//
// Description:
//
// Call this API to delete metadata for inactive database gateway instances that were created during stress testing created by the [CreateCloudBenchTasks](https://help.aliyun.com/document_detail/230665.html) operation.
//
// When you use an SDK to call the DAS service, you must specify the region as `cn-shanghai`.
//
// > A database gateway is considered "stopped" if it has not sent a heartbeat to the DAS service for more than 20 seconds.
//
// @param request - DeleteStopGatewayRequest
//
// @return DeleteStopGatewayResponse
func (client *Client) DeleteStopGateway(request *DeleteStopGatewayRequest) (_result *DeleteStopGatewayResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteStopGatewayResponse{}
	_body, _err := client.DeleteStopGatewayWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of data audit alert logs to facilitate alert search and alert processing.
//
// Description:
//
// To use this operation, the following prerequisites must be met:
//
// - If you use the Alibaba Cloud or DAS SDK, use the latest version.
//
// - When you use the SDK to call DAS, you must set the region to cn-shanghai.
//
// @param request - DescribeAuditLogsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAuditLogsResponse
func (client *Client) DescribeAuditLogsWithOptions(request *DescribeAuditLogsRequest, runtime *dara.RuntimeOptions) (_result *DescribeAuditLogsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AsyncRequestId) {
		query["AsyncRequestId"] = request.AsyncRequestId
	}

	if !dara.IsNil(request.ClientIp) {
		query["ClientIp"] = request.ClientIp
	}

	if !dara.IsNil(request.ClientUa) {
		query["ClientUa"] = request.ClientUa
	}

	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.DatabaseName) {
		query["DatabaseName"] = request.DatabaseName
	}

	if !dara.IsNil(request.EffectRowRange) {
		query["EffectRowRange"] = request.EffectRowRange
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.ExecuteTimeRange) {
		query["ExecuteTimeRange"] = request.ExecuteTimeRange
	}

	if !dara.IsNil(request.InstanceName) {
		query["InstanceName"] = request.InstanceName
	}

	if !dara.IsNil(request.IpType) {
		query["IpType"] = request.IpType
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.LoadWhiteList) {
		query["LoadWhiteList"] = request.LoadWhiteList
	}

	if !dara.IsNil(request.LogQueryOpJson) {
		query["LogQueryOpJson"] = request.LogQueryOpJson
	}

	if !dara.IsNil(request.LogSource) {
		query["LogSource"] = request.LogSource
	}

	if !dara.IsNil(request.OperateType) {
		query["OperateType"] = request.OperateType
	}

	if !dara.IsNil(request.OssObjectKey) {
		query["OssObjectKey"] = request.OssObjectKey
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.ProductId) {
		query["ProductId"] = request.ProductId
	}

	if !dara.IsNil(request.RuleAggQuery) {
		query["RuleAggQuery"] = request.RuleAggQuery
	}

	if !dara.IsNil(request.RuleCategory) {
		query["RuleCategory"] = request.RuleCategory
	}

	if !dara.IsNil(request.RuleId) {
		query["RuleId"] = request.RuleId
	}

	if !dara.IsNil(request.RuleName) {
		query["RuleName"] = request.RuleName
	}

	if !dara.IsNil(request.SqlText) {
		query["SqlText"] = request.SqlText
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.UserName) {
		query["UserName"] = request.UserName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAuditLogs"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAuditLogsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of data audit alert logs to facilitate alert search and alert processing.
//
// Description:
//
// To use this operation, the following prerequisites must be met:
//
// - If you use the Alibaba Cloud or DAS SDK, use the latest version.
//
// - When you use the SDK to call DAS, you must set the region to cn-shanghai.
//
// @param request - DescribeAuditLogsRequest
//
// @return DescribeAuditLogsResponse
func (client *Client) DescribeAuditLogs(request *DescribeAuditLogsRequest) (_result *DescribeAuditLogsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAuditLogsResponse{}
	_body, _err := client.DescribeAuditLogsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the elastic scaling feature configuration of an instance.
//
// Description:
//
// Before you call this operation, make sure that the following prerequisites are met:
//
// - Use the latest version of the Alibaba Cloud SDK or DAS SDK.
//
// - When you use an SDK to call DAS, set the region to cn-shanghai.
//
// @param request - DescribeAutoScalingConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAutoScalingConfigResponse
func (client *Client) DescribeAutoScalingConfigWithOptions(request *DescribeAutoScalingConfigRequest, runtime *dara.RuntimeOptions) (_result *DescribeAutoScalingConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeAutoScalingConfig"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAutoScalingConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the elastic scaling feature configuration of an instance.
//
// Description:
//
// Before you call this operation, make sure that the following prerequisites are met:
//
// - Use the latest version of the Alibaba Cloud SDK or DAS SDK.
//
// - When you use an SDK to call DAS, set the region to cn-shanghai.
//
// @param request - DescribeAutoScalingConfigRequest
//
// @return DescribeAutoScalingConfigResponse
func (client *Client) DescribeAutoScalingConfig(request *DescribeAutoScalingConfigRequest) (_result *DescribeAutoScalingConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAutoScalingConfigResponse{}
	_body, _err := client.DescribeAutoScalingConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Invokes the DescribeAutoScalingHistory operation to query the elastic scaling history records of an instance.
//
// Description:
//
// - Currently, only the automatic performance extension history of active ApsaraDB RDS for MySQL instances of the high availability series with cloud disks is supported.
//
// - Use the latest version of the Alibaba Cloud or DAS SDK.
//
// - When you use an SDK to invoke DAS, you must set the region to cn-shanghai.
//
// @param request - DescribeAutoScalingHistoryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeAutoScalingHistoryResponse
func (client *Client) DescribeAutoScalingHistoryWithOptions(request *DescribeAutoScalingHistoryRequest, runtime *dara.RuntimeOptions) (_result *DescribeAutoScalingHistoryResponse, _err error) {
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
		Action:      dara.String("DescribeAutoScalingHistory"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeAutoScalingHistoryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Invokes the DescribeAutoScalingHistory operation to query the elastic scaling history records of an instance.
//
// Description:
//
// - Currently, only the automatic performance extension history of active ApsaraDB RDS for MySQL instances of the high availability series with cloud disks is supported.
//
// - Use the latest version of the Alibaba Cloud or DAS SDK.
//
// - When you use an SDK to invoke DAS, you must set the region to cn-shanghai.
//
// @param request - DescribeAutoScalingHistoryRequest
//
// @return DescribeAutoScalingHistoryResponse
func (client *Client) DescribeAutoScalingHistory(request *DescribeAutoScalingHistoryRequest) (_result *DescribeAutoScalingHistoryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeAutoScalingHistoryResponse{}
	_body, _err := client.DescribeAutoScalingHistoryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Returns details of a cache analysis task.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
// - If you use an Alibaba Cloud SDK or a Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call the API operations of DAS, you must set the region ID to cn-shanghai.
//
// - This operation is applicable only to ApsaraDB for Redis.
//
// > Returns the top 500 keys in a cache analysis task.
//
// @param request - DescribeCacheAnalysisJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCacheAnalysisJobResponse
func (client *Client) DescribeCacheAnalysisJobWithOptions(request *DescribeCacheAnalysisJobRequest, runtime *dara.RuntimeOptions) (_result *DescribeCacheAnalysisJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.JobId) {
		query["JobId"] = request.JobId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCacheAnalysisJob"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCacheAnalysisJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Returns details of a cache analysis task.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
// - If you use an Alibaba Cloud SDK or a Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call the API operations of DAS, you must set the region ID to cn-shanghai.
//
// - This operation is applicable only to ApsaraDB for Redis.
//
// > Returns the top 500 keys in a cache analysis task.
//
// @param request - DescribeCacheAnalysisJobRequest
//
// @return DescribeCacheAnalysisJobResponse
func (client *Client) DescribeCacheAnalysisJob(request *DescribeCacheAnalysisJobRequest) (_result *DescribeCacheAnalysisJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCacheAnalysisJobResponse{}
	_body, _err := client.DescribeCacheAnalysisJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of cache analysis tasks.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
// - If you use an Alibaba Cloud SDK or a Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call API operations of DAS, you must set the region ID to cn-shanghai.
//
// - This operation is applicable only to ApsaraDB for Redis.
//
// @param request - DescribeCacheAnalysisJobsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCacheAnalysisJobsResponse
func (client *Client) DescribeCacheAnalysisJobsWithOptions(request *DescribeCacheAnalysisJobsRequest, runtime *dara.RuntimeOptions) (_result *DescribeCacheAnalysisJobsResponse, _err error) {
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

	if !dara.IsNil(request.PageNo) {
		query["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCacheAnalysisJobs"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCacheAnalysisJobsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of cache analysis tasks.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
// - If you use an Alibaba Cloud SDK or a Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call API operations of DAS, you must set the region ID to cn-shanghai.
//
// - This operation is applicable only to ApsaraDB for Redis.
//
// @param request - DescribeCacheAnalysisJobsRequest
//
// @return DescribeCacheAnalysisJobsResponse
func (client *Client) DescribeCacheAnalysisJobs(request *DescribeCacheAnalysisJobsRequest) (_result *DescribeCacheAnalysisJobsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCacheAnalysisJobsResponse{}
	_body, _err := client.DescribeCacheAnalysisJobsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of stress testing tasks.
//
// Description:
//
// Database Autonomy Service (DAS) provides the intelligent stress testing features to help you authenticate is scaling necessary for your instance specifications to effectively handle service traffic spikes. For more information, see [Intelligent stress testing](https://help.aliyun.com/document_detail/155068.html).
//
// @param request - DescribeCloudBenchTasksRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCloudBenchTasksResponse
func (client *Client) DescribeCloudBenchTasksWithOptions(request *DescribeCloudBenchTasksRequest, runtime *dara.RuntimeOptions) (_result *DescribeCloudBenchTasksResponse, _err error) {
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

	if !dara.IsNil(request.PageNo) {
		query["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	if !dara.IsNil(request.TaskType) {
		query["TaskType"] = request.TaskType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeCloudBenchTasks"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCloudBenchTasksResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of stress testing tasks.
//
// Description:
//
// Database Autonomy Service (DAS) provides the intelligent stress testing features to help you authenticate is scaling necessary for your instance specifications to effectively handle service traffic spikes. For more information, see [Intelligent stress testing](https://help.aliyun.com/document_detail/155068.html).
//
// @param request - DescribeCloudBenchTasksRequest
//
// @return DescribeCloudBenchTasksResponse
func (client *Client) DescribeCloudBenchTasks(request *DescribeCloudBenchTasksRequest) (_result *DescribeCloudBenchTasksResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCloudBenchTasksResponse{}
	_body, _err := client.DescribeCloudBenchTasksWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries stress testing tasks.
//
// Description:
//
// Database Autonomy Service (DAS) provides intelligent stress testing features to help you authenticate if it is necessary to scale up your instance specifications to effectively handle service traffic spikes. For more information, see [Intelligent stress testing](https://help.aliyun.com/document_detail/155068.html).
//
// @param request - DescribeCloudbenchTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCloudbenchTaskResponse
func (client *Client) DescribeCloudbenchTaskWithOptions(request *DescribeCloudbenchTaskRequest, runtime *dara.RuntimeOptions) (_result *DescribeCloudbenchTaskResponse, _err error) {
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
		Action:      dara.String("DescribeCloudbenchTask"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCloudbenchTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries stress testing tasks.
//
// Description:
//
// Database Autonomy Service (DAS) provides intelligent stress testing features to help you authenticate if it is necessary to scale up your instance specifications to effectively handle service traffic spikes. For more information, see [Intelligent stress testing](https://help.aliyun.com/document_detail/155068.html).
//
// @param request - DescribeCloudbenchTaskRequest
//
// @return DescribeCloudbenchTaskResponse
func (client *Client) DescribeCloudbenchTask(request *DescribeCloudbenchTaskRequest) (_result *DescribeCloudbenchTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCloudbenchTaskResponse{}
	_body, _err := client.DescribeCloudbenchTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the detailed configuration, file paths, and execution commands for a specific stress test task.
//
// Description:
//
// Call this API to get the configuration details of a stress testing task for advanced debugging, or to understand how the Database Autonomy Service (DAS) stress testing feature operates. For more information, see [Intelligent stress testing](https://help.aliyun.com/document_detail/155068.html).
//
// @param request - DescribeCloudbenchTaskConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeCloudbenchTaskConfigResponse
func (client *Client) DescribeCloudbenchTaskConfigWithOptions(request *DescribeCloudbenchTaskConfigRequest, runtime *dara.RuntimeOptions) (_result *DescribeCloudbenchTaskConfigResponse, _err error) {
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
		Action:      dara.String("DescribeCloudbenchTaskConfig"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeCloudbenchTaskConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the detailed configuration, file paths, and execution commands for a specific stress test task.
//
// Description:
//
// Call this API to get the configuration details of a stress testing task for advanced debugging, or to understand how the Database Autonomy Service (DAS) stress testing feature operates. For more information, see [Intelligent stress testing](https://help.aliyun.com/document_detail/155068.html).
//
// @param request - DescribeCloudbenchTaskConfigRequest
//
// @return DescribeCloudbenchTaskConfigResponse
func (client *Client) DescribeCloudbenchTaskConfig(request *DescribeCloudbenchTaskConfigRequest) (_result *DescribeCloudbenchTaskConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeCloudbenchTaskConfigResponse{}
	_body, _err := client.DescribeCloudbenchTaskConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the enabled items of Alibaba Cloud Managed Services.
//
// Description:
//
// To call this operation, you must meet the following prerequisites:
//
// - Use the latest version of the Alibaba Cloud or Database Autonomy Service (DAS) SDK.
//
// - Set the region to cn-shanghai when you use the SDK to call DAS.
//
// @param request - DescribeDasOpsConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDasOpsConfigResponse
func (client *Client) DescribeDasOpsConfigWithOptions(request *DescribeDasOpsConfigRequest, runtime *dara.RuntimeOptions) (_result *DescribeDasOpsConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDasOpsConfig"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDasOpsConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the enabled items of Alibaba Cloud Managed Services.
//
// Description:
//
// To call this operation, you must meet the following prerequisites:
//
// - Use the latest version of the Alibaba Cloud or Database Autonomy Service (DAS) SDK.
//
// - Set the region to cn-shanghai when you use the SDK to call DAS.
//
// @param request - DescribeDasOpsConfigRequest
//
// @return DescribeDasOpsConfigResponse
func (client *Client) DescribeDasOpsConfig(request *DescribeDasOpsConfigRequest) (_result *DescribeDasOpsConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDasOpsConfigResponse{}
	_body, _err := client.DescribeDasOpsConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries diagnostics reports.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
// - If you use an Alibaba Cloud SDK or a Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call operations of DAS, you must set the region ID to cn-shanghai.
//
// - This operation is applicable to the following database engines:
//
//   - ApsaraDB RDS for MySQL
//
//   - PolarDB for MySQL
//
//   - ApsaraDB for Redis
//
// @param request - DescribeDiagnosticReportListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDiagnosticReportListResponse
func (client *Client) DescribeDiagnosticReportListWithOptions(request *DescribeDiagnosticReportListRequest, runtime *dara.RuntimeOptions) (_result *DescribeDiagnosticReportListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DBInstanceId) {
		query["DBInstanceId"] = request.DBInstanceId
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.PageNo) {
		query["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDiagnosticReportList"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDiagnosticReportListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries diagnostics reports.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
// - If you use an Alibaba Cloud SDK or a Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call operations of DAS, you must set the region ID to cn-shanghai.
//
// - This operation is applicable to the following database engines:
//
//   - ApsaraDB RDS for MySQL
//
//   - PolarDB for MySQL
//
//   - ApsaraDB for Redis
//
// @param request - DescribeDiagnosticReportListRequest
//
// @return DescribeDiagnosticReportListResponse
func (client *Client) DescribeDiagnosticReportList(request *DescribeDiagnosticReportListRequest) (_result *DescribeDiagnosticReportListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDiagnosticReportListResponse{}
	_body, _err := client.DescribeDiagnosticReportListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the error log details of an instance within a specified time range.
//
// Description:
//
// Queries the error log details of an instance within a specified time range.
//
// Before you begin, make sure the following prerequisites are met:
//
// - The target database engine is one of the following: ApsaraDB RDS for MySQL, ApsaraDB RDS for PostgreSQL, PolarDB for MySQL, PolarDB for PostgreSQL, PolarDB for PostgreSQL (Compatible with Oracle), or ApsaraDB for MongoDB.
//
// - If you use the SDK of Alibaba Cloud or DAS, use the latest version.
//
// - When you call DAS by using the SDK, set the region to cn-shanghai.
//
// @param request - DescribeErrorLogRecordsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeErrorLogRecordsResponse
func (client *Client) DescribeErrorLogRecordsWithOptions(request *DescribeErrorLogRecordsRequest, runtime *dara.RuntimeOptions) (_result *DescribeErrorLogRecordsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.EndTime) {
		body["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Filters) {
		body["Filters"] = request.Filters
	}

	if !dara.IsNil(request.InstanceId) {
		body["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		body["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.PageNumber) {
		body["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Role) {
		body["Role"] = request.Role
	}

	if !dara.IsNil(request.StartTime) {
		body["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeErrorLogRecords"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeErrorLogRecordsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the error log details of an instance within a specified time range.
//
// Description:
//
// Queries the error log details of an instance within a specified time range.
//
// Before you begin, make sure the following prerequisites are met:
//
// - The target database engine is one of the following: ApsaraDB RDS for MySQL, ApsaraDB RDS for PostgreSQL, PolarDB for MySQL, PolarDB for PostgreSQL, PolarDB for PostgreSQL (Compatible with Oracle), or ApsaraDB for MongoDB.
//
// - If you use the SDK of Alibaba Cloud or DAS, use the latest version.
//
// - When you call DAS by using the SDK, set the region to cn-shanghai.
//
// @param request - DescribeErrorLogRecordsRequest
//
// @return DescribeErrorLogRecordsResponse
func (client *Client) DescribeErrorLogRecords(request *DescribeErrorLogRecordsRequest) (_result *DescribeErrorLogRecordsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeErrorLogRecordsResponse{}
	_body, _err := client.DescribeErrorLogRecordsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Calls the DescribeHotBigKeys operation to retrieve the hot keys and big keys in the current memory in real time.
//
// Description:
//
// For keys with data structures of List, Hash, Set, or Zset, the top 3 keys are sorted and displayed by the number of elements in the key, and are recorded as big keys. If the QPS of a key exceeds 5,000, the key is recorded as a hot key. For more information about the definitions of big keys and hot keys, see [Top Key statistics](https://www.alibabacloud.com/help/en/das/user-guide/key-analysis).
//
// >
//
// > - For instances running Redis Community Edition 7.0.18, 6.0.2.9, 5.5.2.9, or earlier versions, or Tair (Enhanced Edition) in-memory instances running version 5.0.50, 25.2.0.0, or earlier versions, a key with a QPS greater than 3,000 is recorded as a hot key. This threshold cannot be adjusted.
//
// - When using the Alibaba Cloud SDK, make sure the version of aliyun-sdk-core is later than 4.3.3. We recommend that you use the latest version.
//
// - Use DAS SDK 1.0.2 or later.
//
// - When calling DAS by using the SDK, set the region to cn-shanghai.
//
// - This operation applies only to the following Redis instances:
//
//   - The instance is Redis Community Edition or Tair (Redis® OSS-Compatible) in-memory.
//
//   - The minor version of the instance is the latest.
//
// @param request - DescribeHotBigKeysRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeHotBigKeysResponse
func (client *Client) DescribeHotBigKeysWithOptions(request *DescribeHotBigKeysRequest, runtime *dara.RuntimeOptions) (_result *DescribeHotBigKeysResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConsoleContext) {
		query["ConsoleContext"] = request.ConsoleContext
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		query["NodeId"] = request.NodeId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeHotBigKeys"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeHotBigKeysResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Calls the DescribeHotBigKeys operation to retrieve the hot keys and big keys in the current memory in real time.
//
// Description:
//
// For keys with data structures of List, Hash, Set, or Zset, the top 3 keys are sorted and displayed by the number of elements in the key, and are recorded as big keys. If the QPS of a key exceeds 5,000, the key is recorded as a hot key. For more information about the definitions of big keys and hot keys, see [Top Key statistics](https://www.alibabacloud.com/help/en/das/user-guide/key-analysis).
//
// >
//
// > - For instances running Redis Community Edition 7.0.18, 6.0.2.9, 5.5.2.9, or earlier versions, or Tair (Enhanced Edition) in-memory instances running version 5.0.50, 25.2.0.0, or earlier versions, a key with a QPS greater than 3,000 is recorded as a hot key. This threshold cannot be adjusted.
//
// - When using the Alibaba Cloud SDK, make sure the version of aliyun-sdk-core is later than 4.3.3. We recommend that you use the latest version.
//
// - Use DAS SDK 1.0.2 or later.
//
// - When calling DAS by using the SDK, set the region to cn-shanghai.
//
// - This operation applies only to the following Redis instances:
//
//   - The instance is Redis Community Edition or Tair (Redis® OSS-Compatible) in-memory.
//
//   - The minor version of the instance is the latest.
//
// @param request - DescribeHotBigKeysRequest
//
// @return DescribeHotBigKeysResponse
func (client *Client) DescribeHotBigKeys(request *DescribeHotBigKeysRequest) (_result *DescribeHotBigKeysResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeHotBigKeysResponse{}
	_body, _err := client.DescribeHotBigKeysWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the hot keys of a Redis instance by calling the DescribeHotKeys operation.
//
// Description:
//
// Before you begin:
//
// - When using the Alibaba Cloud SDK, make sure the version of aliyun-sdk-core is later than 4.3.3. Use the latest version.
//
// - The version of the DAS SDK must be 1.0.2 or later.
//
// - When calling DAS by using the SDK, set the region to cn-shanghai.
//
// - This operation applies only to the following Redis instances:
//
//   - The instance is a Redis Community Edition instance or a Tair (Redis® OSS-Compatible) memory-optimized instance.
//
//   - The minor engine version of the instance is the latest.
//
// @param request - DescribeHotKeysRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeHotKeysResponse
func (client *Client) DescribeHotKeysWithOptions(request *DescribeHotKeysRequest, runtime *dara.RuntimeOptions) (_result *DescribeHotKeysResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		query["NodeId"] = request.NodeId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeHotKeys"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeHotKeysResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the hot keys of a Redis instance by calling the DescribeHotKeys operation.
//
// Description:
//
// Before you begin:
//
// - When using the Alibaba Cloud SDK, make sure the version of aliyun-sdk-core is later than 4.3.3. Use the latest version.
//
// - The version of the DAS SDK must be 1.0.2 or later.
//
// - When calling DAS by using the SDK, set the region to cn-shanghai.
//
// - This operation applies only to the following Redis instances:
//
//   - The instance is a Redis Community Edition instance or a Tair (Redis® OSS-Compatible) memory-optimized instance.
//
//   - The minor engine version of the instance is the latest.
//
// @param request - DescribeHotKeysRequest
//
// @return DescribeHotKeysResponse
func (client *Client) DescribeHotKeys(request *DescribeHotKeysRequest) (_result *DescribeHotKeysResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeHotKeysResponse{}
	_body, _err := client.DescribeHotKeysWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries whether Database Autonomy Service (DAS) Enterprise Edition V1 or V2 is enabled for a database instance.
//
// Description:
//
// - For more information about the database instances that support DAS Enterprise Edition, see [Overview of DAS Enterprise Edition](https://help.aliyun.com/document_detail/190912.html).
//
// - If you use an SDK to call API operations of DAS, you must set the region ID to cn-shanghai.
//
// - This operation is applicable only to DAS Enterprise Edition V1 and V2.
//
// > We recommend that you call the [DescribeSqlLogConfig](https://help.aliyun.com/document_detail/2778837.html) operation to query the DAS Enterprise Edition configurations of a database instance.
//
// @param request - DescribeInstanceDasProRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeInstanceDasProResponse
func (client *Client) DescribeInstanceDasProWithOptions(request *DescribeInstanceDasProRequest, runtime *dara.RuntimeOptions) (_result *DescribeInstanceDasProResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeInstanceDasPro"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeInstanceDasProResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries whether Database Autonomy Service (DAS) Enterprise Edition V1 or V2 is enabled for a database instance.
//
// Description:
//
// - For more information about the database instances that support DAS Enterprise Edition, see [Overview of DAS Enterprise Edition](https://help.aliyun.com/document_detail/190912.html).
//
// - If you use an SDK to call API operations of DAS, you must set the region ID to cn-shanghai.
//
// - This operation is applicable only to DAS Enterprise Edition V1 and V2.
//
// > We recommend that you call the [DescribeSqlLogConfig](https://help.aliyun.com/document_detail/2778837.html) operation to query the DAS Enterprise Edition configurations of a database instance.
//
// @param request - DescribeInstanceDasProRequest
//
// @return DescribeInstanceDasProResponse
func (client *Client) DescribeInstanceDasPro(request *DescribeInstanceDasProRequest) (_result *DescribeInstanceDasProResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeInstanceDasProResponse{}
	_body, _err := client.DescribeInstanceDasProWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the execution plan of an SQL statement.
//
// Description:
//
// - Currently, you can query the execution plans of SQL statements only for ApsaraDB RDS for MySQL and PolarDB for MySQL instances.
//
// - Use the latest version of the Alibaba Cloud SDK or the DAS SDK.
//
// - When you use an SDK to call DAS, you must specify the region as cn-shanghai.
//
// @param request - DescribeQueryExplainRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeQueryExplainResponse
func (client *Client) DescribeQueryExplainWithOptions(request *DescribeQueryExplainRequest, runtime *dara.RuntimeOptions) (_result *DescribeQueryExplainResponse, _err error) {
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

	if !dara.IsNil(request.InstanceId) {
		body["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		body["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.Schema) {
		body["Schema"] = request.Schema
	}

	if !dara.IsNil(request.Sql) {
		body["Sql"] = request.Sql
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeQueryExplain"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeQueryExplainResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the execution plan of an SQL statement.
//
// Description:
//
// - Currently, you can query the execution plans of SQL statements only for ApsaraDB RDS for MySQL and PolarDB for MySQL instances.
//
// - Use the latest version of the Alibaba Cloud SDK or the DAS SDK.
//
// - When you use an SDK to call DAS, you must specify the region as cn-shanghai.
//
// @param request - DescribeQueryExplainRequest
//
// @return DescribeQueryExplainResponse
func (client *Client) DescribeQueryExplain(request *DescribeQueryExplainRequest) (_result *DescribeQueryExplainResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeQueryExplainResponse{}
	_body, _err := client.DescribeQueryExplainWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Displays the details of a cross-engine whitelist template for a user.
//
// Description:
//
// Before you begin:
//
// - Use the latest version of the Alibaba Cloud or DAS SDK.
//
// - When calling DAS by using the SDK, set the region to cn-shanghai.
//
// @param request - DescribeSecurityIPGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSecurityIPGroupResponse
func (client *Client) DescribeSecurityIPGroupWithOptions(request *DescribeSecurityIPGroupRequest, runtime *dara.RuntimeOptions) (_result *DescribeSecurityIPGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionName) {
		query["RegionName"] = request.RegionName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSecurityIPGroup"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSecurityIPGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Displays the details of a cross-engine whitelist template for a user.
//
// Description:
//
// Before you begin:
//
// - Use the latest version of the Alibaba Cloud or DAS SDK.
//
// - When calling DAS by using the SDK, set the region to cn-shanghai.
//
// @param request - DescribeSecurityIPGroupRequest
//
// @return DescribeSecurityIPGroupResponse
func (client *Client) DescribeSecurityIPGroup(request *DescribeSecurityIPGroupRequest) (_result *DescribeSecurityIPGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSecurityIPGroupResponse{}
	_body, _err := client.DescribeSecurityIPGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Displays the binding information between a cross-engine whitelist template and instances for a user.
//
// Description:
//
// Before you begin:
//
// - Use the latest version of the Alibaba Cloud or DAS SDK.
//
// - When calling DAS by using the SDK, set the region to cn-shanghai.
//
// @param request - DescribeSecurityIPGroupRelationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSecurityIPGroupRelationResponse
func (client *Client) DescribeSecurityIPGroupRelationWithOptions(request *DescribeSecurityIPGroupRelationRequest, runtime *dara.RuntimeOptions) (_result *DescribeSecurityIPGroupRelationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionName) {
		query["RegionName"] = request.RegionName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSecurityIPGroupRelation"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSecurityIPGroupRelationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Displays the binding information between a cross-engine whitelist template and instances for a user.
//
// Description:
//
// Before you begin:
//
// - Use the latest version of the Alibaba Cloud or DAS SDK.
//
// - When calling DAS by using the SDK, set the region to cn-shanghai.
//
// @param request - DescribeSecurityIPGroupRelationRequest
//
// @return DescribeSecurityIPGroupRelationResponse
func (client *Client) DescribeSecurityIPGroupRelation(request *DescribeSecurityIPGroupRelationRequest) (_result *DescribeSecurityIPGroupRelationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSecurityIPGroupRelationResponse{}
	_body, _err := client.DescribeSecurityIPGroupRelationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Asynchronously retrieves the slow log trends data of an instance.
//
// Description:
//
// *Before you invoke this operation, make sure that you fully understand the [billing methods and pricing](https://help.aliyun.com/document_detail/156195.html) of DAS.**
//
// Before you begin, ensure that the following prerequisites are met:
//
// - **DAS Enterprise Edition*	- or the intelligent Alibaba Cloud Managed Services (not yet online) is activated for the requested instance.
//
// - Use the latest version of the Alibaba Cloud SDK or DAS SDK.
//
// - When you use an SDK to invoke DAS, set the region to cn-shanghai.
//
// This operation is invoked asynchronously and does not immediately return the complete result. If the value of isFinish in the returned data is false, wait 1 second and invoke the operation again until the value of isFinish is true and the complete result is returned.
//
// @param request - DescribeSlowLogHistogramAsyncRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSlowLogHistogramAsyncResponse
func (client *Client) DescribeSlowLogHistogramAsyncWithOptions(request *DescribeSlowLogHistogramAsyncRequest, runtime *dara.RuntimeOptions) (_result *DescribeSlowLogHistogramAsyncResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.EndTime) {
		body["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Filters) {
		body["Filters"] = request.Filters
	}

	if !dara.IsNil(request.InstanceId) {
		body["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		body["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.StartTime) {
		body["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSlowLogHistogramAsync"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSlowLogHistogramAsyncResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Asynchronously retrieves the slow log trends data of an instance.
//
// Description:
//
// *Before you invoke this operation, make sure that you fully understand the [billing methods and pricing](https://help.aliyun.com/document_detail/156195.html) of DAS.**
//
// Before you begin, ensure that the following prerequisites are met:
//
// - **DAS Enterprise Edition*	- or the intelligent Alibaba Cloud Managed Services (not yet online) is activated for the requested instance.
//
// - Use the latest version of the Alibaba Cloud SDK or DAS SDK.
//
// - When you use an SDK to invoke DAS, set the region to cn-shanghai.
//
// This operation is invoked asynchronously and does not immediately return the complete result. If the value of isFinish in the returned data is false, wait 1 second and invoke the operation again until the value of isFinish is true and the complete result is returned.
//
// @param request - DescribeSlowLogHistogramAsyncRequest
//
// @return DescribeSlowLogHistogramAsyncResponse
func (client *Client) DescribeSlowLogHistogramAsync(request *DescribeSlowLogHistogramAsyncRequest) (_result *DescribeSlowLogHistogramAsyncResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSlowLogHistogramAsyncResponse{}
	_body, _err := client.DescribeSlowLogHistogramAsyncWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the slow query log records of a database instance and supports filtering and sorting by multiple conditions.
//
// Description:
//
// - `InstanceId` is the instance ID and is a required parameter.
//
// - `StartTime` and `EndTime` specify the time range for the query and are required parameters.
//
// - You can specify the Settings for `PageNumber` and `PageSize` to obtain results through paging.
//
// - You can use the `OrderBy` parameter to sort the results. For sortable fields, see References.
//
// - You can use the `Filters` parameter to further refine the query conditions, such as filtering by host address or SQL ID.
//
// <notice>Some database engines, such as PostgreSQL and PolarDB for PostgreSQL, do not support specific sorting methods. Select appropriate parameters as needed.</notice>
//
// @param request - DescribeSlowLogRecordsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSlowLogRecordsResponse
func (client *Client) DescribeSlowLogRecordsWithOptions(request *DescribeSlowLogRecordsRequest, runtime *dara.RuntimeOptions) (_result *DescribeSlowLogRecordsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Asc) {
		query["Asc"] = request.Asc
	}

	if !dara.IsNil(request.OrderBy) {
		query["OrderBy"] = request.OrderBy
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.EndTime) {
		body["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Filters) {
		body["Filters"] = request.Filters
	}

	if !dara.IsNil(request.InstanceId) {
		body["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		body["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.PageNumber) {
		body["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.StartTime) {
		body["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSlowLogRecords"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSlowLogRecordsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the slow query log records of a database instance and supports filtering and sorting by multiple conditions.
//
// Description:
//
// - `InstanceId` is the instance ID and is a required parameter.
//
// - `StartTime` and `EndTime` specify the time range for the query and are required parameters.
//
// - You can specify the Settings for `PageNumber` and `PageSize` to obtain results through paging.
//
// - You can use the `OrderBy` parameter to sort the results. For sortable fields, see References.
//
// - You can use the `Filters` parameter to further refine the query conditions, such as filtering by host address or SQL ID.
//
// <notice>Some database engines, such as PostgreSQL and PolarDB for PostgreSQL, do not support specific sorting methods. Select appropriate parameters as needed.</notice>
//
// @param request - DescribeSlowLogRecordsRequest
//
// @return DescribeSlowLogRecordsResponse
func (client *Client) DescribeSlowLogRecords(request *DescribeSlowLogRecordsRequest) (_result *DescribeSlowLogRecordsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSlowLogRecordsResponse{}
	_body, _err := client.DescribeSlowLogRecordsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries slow query log statistics information.
//
// Description:
//
// *Before you invoke this operation, make sure that you fully understand the [billing methods and pricing](https://help.aliyun.com/document_detail/156195.html) of Database Autonomy Service (DAS).**
//
// This operation has the following prerequisites:
//
// - The intelligent Alibaba Cloud Managed Services is enabled for the instance.
//
// - Use the latest version of the Alibaba Cloud SDK or DAS SDK.
//
// - When you use an SDK to invoke DAS, you must set the region to cn-shanghai.
//
// This operation is invoked asynchronously and does not immediately return complete results. If the isFinish parameter in the response is false, wait 1 second and invoke the operation again until isFinish is true and the complete results are returned.
//
// @param request - DescribeSlowLogStatisticRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSlowLogStatisticResponse
func (client *Client) DescribeSlowLogStatisticWithOptions(request *DescribeSlowLogStatisticRequest, runtime *dara.RuntimeOptions) (_result *DescribeSlowLogStatisticResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Asc) {
		body["Asc"] = request.Asc
	}

	if !dara.IsNil(request.EndTime) {
		body["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Filters) {
		body["Filters"] = request.Filters
	}

	if !dara.IsNil(request.InstanceId) {
		body["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		body["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.OrderBy) {
		body["OrderBy"] = request.OrderBy
	}

	if !dara.IsNil(request.PageNumber) {
		body["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.StartTime) {
		body["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.TemplateId) {
		body["TemplateId"] = request.TemplateId
	}

	if !dara.IsNil(request.Type) {
		body["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSlowLogStatistic"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSlowLogStatisticResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries slow query log statistics information.
//
// Description:
//
// *Before you invoke this operation, make sure that you fully understand the [billing methods and pricing](https://help.aliyun.com/document_detail/156195.html) of Database Autonomy Service (DAS).**
//
// This operation has the following prerequisites:
//
// - The intelligent Alibaba Cloud Managed Services is enabled for the instance.
//
// - Use the latest version of the Alibaba Cloud SDK or DAS SDK.
//
// - When you use an SDK to invoke DAS, you must set the region to cn-shanghai.
//
// This operation is invoked asynchronously and does not immediately return complete results. If the isFinish parameter in the response is false, wait 1 second and invoke the operation again until isFinish is true and the complete results are returned.
//
// @param request - DescribeSlowLogStatisticRequest
//
// @return DescribeSlowLogStatisticResponse
func (client *Client) DescribeSlowLogStatistic(request *DescribeSlowLogStatisticRequest) (_result *DescribeSlowLogStatisticResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSlowLogStatisticResponse{}
	_body, _err := client.DescribeSlowLogStatisticWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Invokes the DescribeSqlInsightStatistic operation to perform aggregation on SQL Explorer data for a specified instance within a given time window by dimensions such as SQL template, access source, or database user.
//
// Description:
//
// Before calling this operation, ensure that the following prerequisites are met:
//
// - If you use the Alibaba Cloud or DAS SDK, use the latest version.
//
// - When you use an SDK to invoke DAS, set the region to cn-shanghai.
//
// - The SQL Explorer feature must be enabled for the target instance. Otherwise, the operation returns an error.
//
// Usage notes:
//
// - **This operation is asynchronous. The first time you invoke this operation, it returns ResultId and State. You must use polling with the exact same request parameters until State is SUCCESS to obtain the statistical results in Data.**
//
// - StartTime and EndTime are both millisecond-level UNIX timestamps. The interval between StartTime and the current time cannot exceed 30 days, and the interval between StartTime and EndTime cannot exceed 7 days.
//
// - Due to data aggregation delays, EndTime is automatically truncated to a few minutes before the current time. Data from the most recent minutes may not be queried.
//
// - StartTime is automatically converged to a time no earlier than the time when the SQL Explorer feature was enabled for the instance.
//
// Response description:
//
// - Data.Data.List contains the aggregated statistical results grouped by dimension. Each element corresponds to an SQL template category or an aggregation key, rather than a detailed record of a single execution.
//
// - Scnt, AvgScnt, Rows, AvgRows, Frows, and AvgFrows are metrics specific to PolarDB-X compute nodes and are returned only when Role is polarx_cn.
//
// - Writes, AvgWrites, MaxWrites, MinWrites, PhysicalRead, AvgPhysicalRead, MaxPhysicalRead, MinPhysicalRead, CpuTime, AvgCpuTime, MaxCpuTime, and MinCpuTime are metrics specific to SQL Server instances.
//
// - Trend is returned only when the request parameter DoFillTrend is set to true and the trend filling capability is enabled for the instance. The time slice interval is automatically determined by the query span.
//
// - SQL sample dimension fields such as SqlNew, Params, FirstTime, and Extra are not returned by this operation. This operation provides aggregated statistics at the template dimension.
//
// @param request - DescribeSqlInsightStatisticRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSqlInsightStatisticResponse
func (client *Client) DescribeSqlInsightStatisticWithOptions(request *DescribeSqlInsightStatisticRequest, runtime *dara.RuntimeOptions) (_result *DescribeSqlInsightStatisticResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConsoleContext) {
		query["ConsoleContext"] = request.ConsoleContext
	}

	if !dara.IsNil(request.Filters) {
		query["Filters"] = request.Filters
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Asc) {
		body["Asc"] = request.Asc
	}

	if !dara.IsNil(request.DbName) {
		body["DbName"] = request.DbName
	}

	if !dara.IsNil(request.DoFillTrend) {
		body["DoFillTrend"] = request.DoFillTrend
	}

	if !dara.IsNil(request.EndTime) {
		body["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceId) {
		body["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.JobId) {
		body["JobId"] = request.JobId
	}

	if !dara.IsNil(request.Keyword) {
		body["Keyword"] = request.Keyword
	}

	if !dara.IsNil(request.NodeId) {
		body["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.OrderBy) {
		body["OrderBy"] = request.OrderBy
	}

	if !dara.IsNil(request.PageNo) {
		body["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Role) {
		body["Role"] = request.Role
	}

	if !dara.IsNil(request.SqlType) {
		body["SqlType"] = request.SqlType
	}

	if !dara.IsNil(request.StartTime) {
		body["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.TemplateId) {
		body["TemplateId"] = request.TemplateId
	}

	if !dara.IsNil(request.Type) {
		body["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSqlInsightStatistic"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSqlInsightStatisticResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Invokes the DescribeSqlInsightStatistic operation to perform aggregation on SQL Explorer data for a specified instance within a given time window by dimensions such as SQL template, access source, or database user.
//
// Description:
//
// Before calling this operation, ensure that the following prerequisites are met:
//
// - If you use the Alibaba Cloud or DAS SDK, use the latest version.
//
// - When you use an SDK to invoke DAS, set the region to cn-shanghai.
//
// - The SQL Explorer feature must be enabled for the target instance. Otherwise, the operation returns an error.
//
// Usage notes:
//
// - **This operation is asynchronous. The first time you invoke this operation, it returns ResultId and State. You must use polling with the exact same request parameters until State is SUCCESS to obtain the statistical results in Data.**
//
// - StartTime and EndTime are both millisecond-level UNIX timestamps. The interval between StartTime and the current time cannot exceed 30 days, and the interval between StartTime and EndTime cannot exceed 7 days.
//
// - Due to data aggregation delays, EndTime is automatically truncated to a few minutes before the current time. Data from the most recent minutes may not be queried.
//
// - StartTime is automatically converged to a time no earlier than the time when the SQL Explorer feature was enabled for the instance.
//
// Response description:
//
// - Data.Data.List contains the aggregated statistical results grouped by dimension. Each element corresponds to an SQL template category or an aggregation key, rather than a detailed record of a single execution.
//
// - Scnt, AvgScnt, Rows, AvgRows, Frows, and AvgFrows are metrics specific to PolarDB-X compute nodes and are returned only when Role is polarx_cn.
//
// - Writes, AvgWrites, MaxWrites, MinWrites, PhysicalRead, AvgPhysicalRead, MaxPhysicalRead, MinPhysicalRead, CpuTime, AvgCpuTime, MaxCpuTime, and MinCpuTime are metrics specific to SQL Server instances.
//
// - Trend is returned only when the request parameter DoFillTrend is set to true and the trend filling capability is enabled for the instance. The time slice interval is automatically determined by the query span.
//
// - SQL sample dimension fields such as SqlNew, Params, FirstTime, and Extra are not returned by this operation. This operation provides aggregated statistics at the template dimension.
//
// @param request - DescribeSqlInsightStatisticRequest
//
// @return DescribeSqlInsightStatisticResponse
func (client *Client) DescribeSqlInsightStatistic(request *DescribeSqlInsightStatisticRequest) (_result *DescribeSqlInsightStatisticResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSqlInsightStatisticResponse{}
	_body, _err := client.DescribeSqlInsightStatisticWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the DAS Enterprise Edition configuration of a database instance.
//
// Description:
//
// Before you call this operation, make sure that the following prerequisites are met:
//
// - Use the latest version of the Alibaba Cloud SDK or DAS SDK.
//
// - When you use an SDK to call DAS, set the region to cn-shanghai.
//
// @param request - DescribeSqlLogConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSqlLogConfigResponse
func (client *Client) DescribeSqlLogConfigWithOptions(request *DescribeSqlLogConfigRequest, runtime *dara.RuntimeOptions) (_result *DescribeSqlLogConfigResponse, _err error) {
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
		Action:      dara.String("DescribeSqlLogConfig"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSqlLogConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the DAS Enterprise Edition configuration of a database instance.
//
// Description:
//
// Before you call this operation, make sure that the following prerequisites are met:
//
// - Use the latest version of the Alibaba Cloud SDK or DAS SDK.
//
// - When you use an SDK to call DAS, set the region to cn-shanghai.
//
// @param request - DescribeSqlLogConfigRequest
//
// @return DescribeSqlLogConfigResponse
func (client *Client) DescribeSqlLogConfig(request *DescribeSqlLogConfigRequest) (_result *DescribeSqlLogConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSqlLogConfigResponse{}
	_body, _err := client.DescribeSqlLogConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the log details of DAS Enterprise Edition.
//
// Description:
//
// Before you call this operation, make sure that the following prerequisites are met:
//
// - Use the latest version of the Alibaba Cloud or DAS SDK.
//
// - When you use an SDK to call DAS, set the region to cn-shanghai.
//
// @param request - DescribeSqlLogRecordsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSqlLogRecordsResponse
func (client *Client) DescribeSqlLogRecordsWithOptions(request *DescribeSqlLogRecordsRequest, runtime *dara.RuntimeOptions) (_result *DescribeSqlLogRecordsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Filters) {
		query["Filters"] = request.Filters
	}

	if !dara.IsNil(request.Role) {
		query["Role"] = request.Role
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.EndTime) {
		body["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceId) {
		body["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		body["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.PageNo) {
		body["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.StartTime) {
		body["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSqlLogRecords"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSqlLogRecordsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the log details of DAS Enterprise Edition.
//
// Description:
//
// Before you call this operation, make sure that the following prerequisites are met:
//
// - Use the latest version of the Alibaba Cloud or DAS SDK.
//
// - When you use an SDK to call DAS, set the region to cn-shanghai.
//
// @param request - DescribeSqlLogRecordsRequest
//
// @return DescribeSqlLogRecordsResponse
func (client *Client) DescribeSqlLogRecords(request *DescribeSqlLogRecordsRequest) (_result *DescribeSqlLogRecordsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSqlLogRecordsResponse{}
	_body, _err := client.DescribeSqlLogRecordsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Invokes the DescribeSqlLogStatistic operation to query the statistics information of DAS Enterprise Edition.
//
// Description:
//
// Before you begin:
//
// - Use the latest version of Alibaba Cloud SDK or DAS SDK.
//
// - When calling DAS by using the SDK, set the region to cn-shanghai.
//
// @param request - DescribeSqlLogStatisticRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSqlLogStatisticResponse
func (client *Client) DescribeSqlLogStatisticWithOptions(request *DescribeSqlLogStatisticRequest, runtime *dara.RuntimeOptions) (_result *DescribeSqlLogStatisticResponse, _err error) {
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
		Action:      dara.String("DescribeSqlLogStatistic"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSqlLogStatisticResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Invokes the DescribeSqlLogStatistic operation to query the statistics information of DAS Enterprise Edition.
//
// Description:
//
// Before you begin:
//
// - Use the latest version of Alibaba Cloud SDK or DAS SDK.
//
// - When calling DAS by using the SDK, set the region to cn-shanghai.
//
// @param request - DescribeSqlLogStatisticRequest
//
// @return DescribeSqlLogStatisticResponse
func (client *Client) DescribeSqlLogStatistic(request *DescribeSqlLogStatisticRequest) (_result *DescribeSqlLogStatisticResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSqlLogStatisticResponse{}
	_body, _err := client.DescribeSqlLogStatisticWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a DAS Enterprise Edition batch task by calling the DescribeSqlLogTask operation.
//
// Description:
//
// Before you begin:
//
// - Use the latest version of the Alibaba Cloud or DAS SDK.
//
// - When calling DAS by using the SDK, set the region to cn-shanghai.
//
// @param request - DescribeSqlLogTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSqlLogTaskResponse
func (client *Client) DescribeSqlLogTaskWithOptions(request *DescribeSqlLogTaskRequest, runtime *dara.RuntimeOptions) (_result *DescribeSqlLogTaskResponse, _err error) {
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

	if !dara.IsNil(request.PageNo) {
		body["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.TaskId) {
		body["TaskId"] = request.TaskId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSqlLogTask"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSqlLogTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a DAS Enterprise Edition batch task by calling the DescribeSqlLogTask operation.
//
// Description:
//
// Before you begin:
//
// - Use the latest version of the Alibaba Cloud or DAS SDK.
//
// - When calling DAS by using the SDK, set the region to cn-shanghai.
//
// @param request - DescribeSqlLogTaskRequest
//
// @return DescribeSqlLogTaskResponse
func (client *Client) DescribeSqlLogTask(request *DescribeSqlLogTaskRequest) (_result *DescribeSqlLogTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSqlLogTaskResponse{}
	_body, _err := client.DescribeSqlLogTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of audit log tasks for an instance.
//
// Description:
//
// Before you begin:
//
// - Use the latest version of the Alibaba Cloud or DAS SDK.
//
// - When calling DAS by using the SDK, set the region to cn-shanghai.
//
// @param request - DescribeSqlLogTasksRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeSqlLogTasksResponse
func (client *Client) DescribeSqlLogTasksWithOptions(request *DescribeSqlLogTasksRequest, runtime *dara.RuntimeOptions) (_result *DescribeSqlLogTasksResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.EndTime) {
		body["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Filters) {
		body["Filters"] = request.Filters
	}

	if !dara.IsNil(request.InstanceId) {
		body["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		body["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.PageNo) {
		body["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.StartTime) {
		body["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeSqlLogTasks"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeSqlLogTasksResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of audit log tasks for an instance.
//
// Description:
//
// Before you begin:
//
// - Use the latest version of the Alibaba Cloud or DAS SDK.
//
// - When calling DAS by using the SDK, set the region to cn-shanghai.
//
// @param request - DescribeSqlLogTasksRequest
//
// @return DescribeSqlLogTasksResponse
func (client *Client) DescribeSqlLogTasks(request *DescribeSqlLogTasksRequest) (_result *DescribeSqlLogTasksResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeSqlLogTasksResponse{}
	_body, _err := client.DescribeSqlLogTasksWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the top 100 large keys over a period of time.
//
// Description:
//
// The list, hash, set, and zset keys are sorted based on the number of elements in these keys. The top three keys that have the most elements are considered large keys.
//
// - If you use an Alibaba Cloud SDK, make sure that the aliyun-sdk-core version is later than 4.3.3. We recommend that you use the latest version.
//
// - The version of Database Autonomy Service (DAS) SDK must be 1.0.2 or later.
//
// - If you use an SDK to call API operations of DAS, you must set the region ID to cn-shanghai.
//
// - This operation is available only for an ApsaraDB for Redis instance of one of the following versions:
//
//   - The instance is ApsaraDB for Redis Community Edition instances that use a major version of 5.0 or later or a performance-enhanced instance of the ApsaraDB for Redis Enhanced Edition (Tair).
//
//   - The ApsaraDB for Redis instance is updated to the latest minor version.
//
// @param request - DescribeTopBigKeysRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeTopBigKeysResponse
func (client *Client) DescribeTopBigKeysWithOptions(request *DescribeTopBigKeysRequest, runtime *dara.RuntimeOptions) (_result *DescribeTopBigKeysResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConsoleContext) {
		query["ConsoleContext"] = request.ConsoleContext
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		query["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeTopBigKeys"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeTopBigKeysResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the top 100 large keys over a period of time.
//
// Description:
//
// The list, hash, set, and zset keys are sorted based on the number of elements in these keys. The top three keys that have the most elements are considered large keys.
//
// - If you use an Alibaba Cloud SDK, make sure that the aliyun-sdk-core version is later than 4.3.3. We recommend that you use the latest version.
//
// - The version of Database Autonomy Service (DAS) SDK must be 1.0.2 or later.
//
// - If you use an SDK to call API operations of DAS, you must set the region ID to cn-shanghai.
//
// - This operation is available only for an ApsaraDB for Redis instance of one of the following versions:
//
//   - The instance is ApsaraDB for Redis Community Edition instances that use a major version of 5.0 or later or a performance-enhanced instance of the ApsaraDB for Redis Enhanced Edition (Tair).
//
//   - The ApsaraDB for Redis instance is updated to the latest minor version.
//
// @param request - DescribeTopBigKeysRequest
//
// @return DescribeTopBigKeysResponse
func (client *Client) DescribeTopBigKeys(request *DescribeTopBigKeysRequest) (_result *DescribeTopBigKeysResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeTopBigKeysResponse{}
	_body, _err := client.DescribeTopBigKeysWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the top 100 hot keys within a specified time period.
//
// Description:
//
// A key is identified as a hot key if its QPS exceeds 3,000.
//
// - If you use an Alibaba Cloud SDK, ensure that the version of aliyun-sdk-core is 4.3.3 or later. We recommend using the latest version.
//
// - The DAS SDK version must be 1.0.2 or later.
//
// - When calling the DAS service with an SDK, set the region to cn-shanghai.
//
// - This operation applies only to the following Redis instances:
//
//   - The instance is an open source Redis instance or a Tair (Enterprise Edition) memory-optimized instance.
//
//   - The instance runs on the latest minor version.
//
// @param request - DescribeTopHotKeysRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeTopHotKeysResponse
func (client *Client) DescribeTopHotKeysWithOptions(request *DescribeTopHotKeysRequest, runtime *dara.RuntimeOptions) (_result *DescribeTopHotKeysResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConsoleContext) {
		query["ConsoleContext"] = request.ConsoleContext
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		query["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeTopHotKeys"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeTopHotKeysResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the top 100 hot keys within a specified time period.
//
// Description:
//
// A key is identified as a hot key if its QPS exceeds 3,000.
//
// - If you use an Alibaba Cloud SDK, ensure that the version of aliyun-sdk-core is 4.3.3 or later. We recommend using the latest version.
//
// - The DAS SDK version must be 1.0.2 or later.
//
// - When calling the DAS service with an SDK, set the region to cn-shanghai.
//
// - This operation applies only to the following Redis instances:
//
//   - The instance is an open source Redis instance or a Tair (Enterprise Edition) memory-optimized instance.
//
//   - The instance runs on the latest minor version.
//
// @param request - DescribeTopHotKeysRequest
//
// @return DescribeTopHotKeysResponse
func (client *Client) DescribeTopHotKeys(request *DescribeTopHotKeysRequest) (_result *DescribeTopHotKeysResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeTopHotKeysResponse{}
	_body, _err := client.DescribeTopHotKeysWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Invokes the DescribeTopKeys operation to perform a paging query for the hotkey or big call details of a Lindorm instance within a specified time range.
//
// Description:
//
// This operation is applicable only to Lindorm instances.
//
//   - Use the latest version of the Alibaba Cloud or DAS SDK.
//
// @param request - DescribeTopKeysRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeTopKeysResponse
func (client *Client) DescribeTopKeysWithOptions(request *DescribeTopKeysRequest, runtime *dara.RuntimeOptions) (_result *DescribeTopKeysResponse, _err error) {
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

	if !dara.IsNil(request.Filters) {
		query["Filters"] = request.Filters
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PageNo) {
		query["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeTopKeys"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeTopKeysResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Invokes the DescribeTopKeys operation to perform a paging query for the hotkey or big call details of a Lindorm instance within a specified time range.
//
// Description:
//
// This operation is applicable only to Lindorm instances.
//
//   - Use the latest version of the Alibaba Cloud or DAS SDK.
//
// @param request - DescribeTopKeysRequest
//
// @return DescribeTopKeysResponse
func (client *Client) DescribeTopKeys(request *DescribeTopKeysRequest) (_result *DescribeTopKeysResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeTopKeysResponse{}
	_body, _err := client.DescribeTopKeysWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables all throttling rules that are in effect.
//
// Description:
//
// This operation supports the following database engines:
//
// - ApsaraDB RDS for MySQL
//
// - PolarDB for MySQL
//
// @param request - DisableAllSqlConcurrencyControlRulesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableAllSqlConcurrencyControlRulesResponse
func (client *Client) DisableAllSqlConcurrencyControlRulesWithOptions(request *DisableAllSqlConcurrencyControlRulesRequest, runtime *dara.RuntimeOptions) (_result *DisableAllSqlConcurrencyControlRulesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConsoleContext) {
		query["ConsoleContext"] = request.ConsoleContext
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableAllSqlConcurrencyControlRules"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableAllSqlConcurrencyControlRulesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables all throttling rules that are in effect.
//
// Description:
//
// This operation supports the following database engines:
//
// - ApsaraDB RDS for MySQL
//
// - PolarDB for MySQL
//
// @param request - DisableAllSqlConcurrencyControlRulesRequest
//
// @return DisableAllSqlConcurrencyControlRulesResponse
func (client *Client) DisableAllSqlConcurrencyControlRules(request *DisableAllSqlConcurrencyControlRulesRequest) (_result *DisableAllSqlConcurrencyControlRulesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableAllSqlConcurrencyControlRulesResponse{}
	_body, _err := client.DisableAllSqlConcurrencyControlRulesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables the automatic tablespace fragment recycling feature for database instances at a time.
//
// Description:
//
// If you use an SDK to call API operations of Database Autonomy Service (DAS), you must set the region ID to cn-shanghai.
//
// @param request - DisableAutoResourceOptimizeRulesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableAutoResourceOptimizeRulesResponse
func (client *Client) DisableAutoResourceOptimizeRulesWithOptions(request *DisableAutoResourceOptimizeRulesRequest, runtime *dara.RuntimeOptions) (_result *DisableAutoResourceOptimizeRulesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConsoleContext) {
		query["ConsoleContext"] = request.ConsoleContext
	}

	if !dara.IsNil(request.InstanceIds) {
		query["InstanceIds"] = request.InstanceIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableAutoResourceOptimizeRules"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableAutoResourceOptimizeRulesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables the automatic tablespace fragment recycling feature for database instances at a time.
//
// Description:
//
// If you use an SDK to call API operations of Database Autonomy Service (DAS), you must set the region ID to cn-shanghai.
//
// @param request - DisableAutoResourceOptimizeRulesRequest
//
// @return DisableAutoResourceOptimizeRulesResponse
func (client *Client) DisableAutoResourceOptimizeRules(request *DisableAutoResourceOptimizeRulesRequest) (_result *DisableAutoResourceOptimizeRulesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableAutoResourceOptimizeRulesResponse{}
	_body, _err := client.DisableAutoResourceOptimizeRulesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables the automatic SQL throttling feature for multiple database instances at a time.
//
// Description:
//
// If you use an SDK to call operations of Database Autonomy Service (DAS), you must set the region ID to cn-shanghai.
//
// @param request - DisableAutoThrottleRulesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableAutoThrottleRulesResponse
func (client *Client) DisableAutoThrottleRulesWithOptions(request *DisableAutoThrottleRulesRequest, runtime *dara.RuntimeOptions) (_result *DisableAutoThrottleRulesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConsoleContext) {
		query["ConsoleContext"] = request.ConsoleContext
	}

	if !dara.IsNil(request.InstanceIds) {
		query["InstanceIds"] = request.InstanceIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableAutoThrottleRules"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableAutoThrottleRulesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables the automatic SQL throttling feature for multiple database instances at a time.
//
// Description:
//
// If you use an SDK to call operations of Database Autonomy Service (DAS), you must set the region ID to cn-shanghai.
//
// @param request - DisableAutoThrottleRulesRequest
//
// @return DisableAutoThrottleRulesResponse
func (client *Client) DisableAutoThrottleRules(request *DisableAutoThrottleRulesRequest) (_result *DisableAutoThrottleRulesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableAutoThrottleRulesResponse{}
	_body, _err := client.DisableAutoThrottleRulesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deactivates Database Autonomy Service (DAS) Professional Edition.
//
// Description:
//
// - For more information about the database instances that support DAS Enterprise Edition, see [Overview](https://help.aliyun.com/document_detail/190912.html).
//
// - If you use an SDK to call API operations of DAS, you must set the region ID to cn-shanghai.
//
// - This operation is applicable only to DAS Enterprise Edition V1.
//
// > We recommend that you call the [ModifySqlLogConfig](https://help.aliyun.com/document_detail/2778835.html) operation to enable or disable DAS Enterprise Edition for a database instance. For more information about the databases and regions supported by each version of DAS Enterprise Edition, see [Editions and supported features](https://help.aliyun.com/document_detail/156204.html).
//
// @param request - DisableDasProRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableDasProResponse
func (client *Client) DisableDasProWithOptions(request *DisableDasProRequest, runtime *dara.RuntimeOptions) (_result *DisableDasProResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableDasPro"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableDasProResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deactivates Database Autonomy Service (DAS) Professional Edition.
//
// Description:
//
// - For more information about the database instances that support DAS Enterprise Edition, see [Overview](https://help.aliyun.com/document_detail/190912.html).
//
// - If you use an SDK to call API operations of DAS, you must set the region ID to cn-shanghai.
//
// - This operation is applicable only to DAS Enterprise Edition V1.
//
// > We recommend that you call the [ModifySqlLogConfig](https://help.aliyun.com/document_detail/2778835.html) operation to enable or disable DAS Enterprise Edition for a database instance. For more information about the databases and regions supported by each version of DAS Enterprise Edition, see [Editions and supported features](https://help.aliyun.com/document_detail/156204.html).
//
// @param request - DisableDasProRequest
//
// @return DisableDasProResponse
func (client *Client) DisableDasPro(request *DisableDasProRequest) (_result *DisableDasProResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableDasProResponse{}
	_body, _err := client.DisableDasProWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables the auto scaling feature for a database instance.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
// - If you use Alibaba Cloud SDK or Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call operations of DAS, you must set the region ID to cn-shanghai.
//
// - This operation is applicable only to ApsaraDB for Redis instances.
//
// @param request - DisableInstanceDasConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableInstanceDasConfigResponse
func (client *Client) DisableInstanceDasConfigWithOptions(request *DisableInstanceDasConfigRequest, runtime *dara.RuntimeOptions) (_result *DisableInstanceDasConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Engine) {
		query["Engine"] = request.Engine
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ScaleType) {
		query["ScaleType"] = request.ScaleType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableInstanceDasConfig"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableInstanceDasConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables the auto scaling feature for a database instance.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
// - If you use Alibaba Cloud SDK or Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call operations of DAS, you must set the region ID to cn-shanghai.
//
// - This operation is applicable only to ApsaraDB for Redis instances.
//
// @param request - DisableInstanceDasConfigRequest
//
// @return DisableInstanceDasConfigResponse
func (client *Client) DisableInstanceDasConfig(request *DisableInstanceDasConfigRequest) (_result *DisableInstanceDasConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableInstanceDasConfigResponse{}
	_body, _err := client.DisableInstanceDasConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables a throttling rule.
//
// Description:
//
// This operation is applicable to the following database engines:
//
// - ApsaraDB RDS for MySQL
//
// - PolarDB for MySQL
//
// @param request - DisableSqlConcurrencyControlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableSqlConcurrencyControlResponse
func (client *Client) DisableSqlConcurrencyControlWithOptions(request *DisableSqlConcurrencyControlRequest, runtime *dara.RuntimeOptions) (_result *DisableSqlConcurrencyControlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConsoleContext) {
		query["ConsoleContext"] = request.ConsoleContext
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ItemId) {
		query["ItemId"] = request.ItemId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableSqlConcurrencyControl"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableSqlConcurrencyControlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables a throttling rule.
//
// Description:
//
// This operation is applicable to the following database engines:
//
// - ApsaraDB RDS for MySQL
//
// - PolarDB for MySQL
//
// @param request - DisableSqlConcurrencyControlRequest
//
// @return DisableSqlConcurrencyControlResponse
func (client *Client) DisableSqlConcurrencyControl(request *DisableSqlConcurrencyControlRequest) (_result *DisableSqlConcurrencyControlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DisableSqlConcurrencyControlResponse{}
	_body, _err := client.DisableSqlConcurrencyControlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables DAS Professional Edition for a specified instance.
//
// Description:
//
// - When you use an SDK to call DAS, specify the region as cn-shanghai.
//
// - This operation is applicable only to DAS Enterprise Edition V1.
//
// > Use the [ModifySqlLogConfig](https://help.aliyun.com/document_detail/2778835.html) operation to enable or disable DAS Enterprise Edition for an instance. For the databases and regions supported by each edition of DAS Enterprise Edition, see [DAS editions and supported features](https://help.aliyun.com/document_detail/156204.html).
//
// @param request - EnableDasProRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableDasProResponse
func (client *Client) EnableDasProWithOptions(request *EnableDasProRequest, runtime *dara.RuntimeOptions) (_result *EnableDasProResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.SqlRetention) {
		query["SqlRetention"] = request.SqlRetention
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableDasPro"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableDasProResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables DAS Professional Edition for a specified instance.
//
// Description:
//
// - When you use an SDK to call DAS, specify the region as cn-shanghai.
//
// - This operation is applicable only to DAS Enterprise Edition V1.
//
// > Use the [ModifySqlLogConfig](https://help.aliyun.com/document_detail/2778835.html) operation to enable or disable DAS Enterprise Edition for an instance. For the databases and regions supported by each edition of DAS Enterprise Edition, see [DAS editions and supported features](https://help.aliyun.com/document_detail/156204.html).
//
// @param request - EnableDasProRequest
//
// @return EnableDasProResponse
func (client *Client) EnableDasPro(request *EnableDasProRequest) (_result *EnableDasProResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableDasProResponse{}
	_body, _err := client.EnableDasProWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables SQL throttling to control the numbers of database access requests and concurrent SQL statements.
//
// Description:
//
// This operation supports the following database engines:
//
// - ApsaraDB RDS for MySQL
//
// - PolarDB for MySQL
//
// @param request - EnableSqlConcurrencyControlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableSqlConcurrencyControlResponse
func (client *Client) EnableSqlConcurrencyControlWithOptions(request *EnableSqlConcurrencyControlRequest, runtime *dara.RuntimeOptions) (_result *EnableSqlConcurrencyControlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConcurrencyControlTime) {
		query["ConcurrencyControlTime"] = request.ConcurrencyControlTime
	}

	if !dara.IsNil(request.ConsoleContext) {
		query["ConsoleContext"] = request.ConsoleContext
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MaxConcurrency) {
		query["MaxConcurrency"] = request.MaxConcurrency
	}

	if !dara.IsNil(request.SqlKeywords) {
		query["SqlKeywords"] = request.SqlKeywords
	}

	if !dara.IsNil(request.SqlType) {
		query["SqlType"] = request.SqlType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableSqlConcurrencyControl"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableSqlConcurrencyControlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables SQL throttling to control the numbers of database access requests and concurrent SQL statements.
//
// Description:
//
// This operation supports the following database engines:
//
// - ApsaraDB RDS for MySQL
//
// - PolarDB for MySQL
//
// @param request - EnableSqlConcurrencyControlRequest
//
// @return EnableSqlConcurrencyControlResponse
func (client *Client) EnableSqlConcurrencyControl(request *EnableSqlConcurrencyControlRequest) (_result *EnableSqlConcurrencyControlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &EnableSqlConcurrencyControlResponse{}
	_body, _err := client.EnableSqlConcurrencyControlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Asynchronously queries the IDs of SQL statements that generate a MySQL error code in the SQL Explorer results of a database instance.
//
// Description:
//
// > GetAsyncErrorRequestListByCode is an asynchronous operation. After a request is sent, the complete results are not returned immediately. If the value of the **isFinish*	- parameter is **false*	- in the response, wait for 1 second and then send a request again. If the value of the **isFinish*	- parameter is **true**, the complete results are returned.
//
// - This API operation supports only ApsaraDB RDS for MySQL instances and PolarDB for MySQL clusters for which Database Autonomy Service (DAS) Enterprise Edition is enabled. For more information, see [Enable and manage DAS Economy Edition and DAS Enterprise Edition](https://help.aliyun.com/document_detail/163298.html).
//
// - If you use an SDK to call the API operations of DAS, you must set the region ID to cn-shanghai.
//
// - When you call this operation, the value of the SqlId parameter changes due to the optimization of the SQL template algorithm starting from September 1, 2024. For more information, see [[Notice\\] Optimization of the SQL template algorithm](~~2845725~~).
//
// @param request - GetAsyncErrorRequestListByCodeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAsyncErrorRequestListByCodeResponse
func (client *Client) GetAsyncErrorRequestListByCodeWithOptions(request *GetAsyncErrorRequestListByCodeRequest, runtime *dara.RuntimeOptions) (_result *GetAsyncErrorRequestListByCodeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.End) {
		query["End"] = request.End
	}

	if !dara.IsNil(request.ErrorCode) {
		query["ErrorCode"] = request.ErrorCode
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		query["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.Start) {
		query["Start"] = request.Start
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAsyncErrorRequestListByCode"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAsyncErrorRequestListByCodeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Asynchronously queries the IDs of SQL statements that generate a MySQL error code in the SQL Explorer results of a database instance.
//
// Description:
//
// > GetAsyncErrorRequestListByCode is an asynchronous operation. After a request is sent, the complete results are not returned immediately. If the value of the **isFinish*	- parameter is **false*	- in the response, wait for 1 second and then send a request again. If the value of the **isFinish*	- parameter is **true**, the complete results are returned.
//
// - This API operation supports only ApsaraDB RDS for MySQL instances and PolarDB for MySQL clusters for which Database Autonomy Service (DAS) Enterprise Edition is enabled. For more information, see [Enable and manage DAS Economy Edition and DAS Enterprise Edition](https://help.aliyun.com/document_detail/163298.html).
//
// - If you use an SDK to call the API operations of DAS, you must set the region ID to cn-shanghai.
//
// - When you call this operation, the value of the SqlId parameter changes due to the optimization of the SQL template algorithm starting from September 1, 2024. For more information, see [[Notice\\] Optimization of the SQL template algorithm](~~2845725~~).
//
// @param request - GetAsyncErrorRequestListByCodeRequest
//
// @return GetAsyncErrorRequestListByCodeResponse
func (client *Client) GetAsyncErrorRequestListByCode(request *GetAsyncErrorRequestListByCodeRequest) (_result *GetAsyncErrorRequestListByCodeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAsyncErrorRequestListByCodeResponse{}
	_body, _err := client.GetAsyncErrorRequestListByCodeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Asynchronously queries the MySQL error codes in SQL Explorer data and the number of SQL queries corresponding to each error code.
//
// Description:
//
// > GetAsyncErrorRequestStatByCode is an asynchronous operation After a request is sent, the complete results are not returned immediately. If the value of **isFinish*	- is **false*	- in the response, wait for 1 second and then send a request again. If the value of **isFinish*	- is **true**, the complete results are returned.
//
// - This API operation supports only ApsaraDB RDS for MySQL instances and PolarDB for MySQL clusters for which Database Autonomy Service (DAS) Enterprise Edition is enabled. For more information, see [Purchase DAS Enterprise Edition](https://help.aliyun.com/document_detail/163298.html).
//
// - If you use an SDK to call API operations of DAS, you must set the region ID to cn-shanghai.
//
// @param request - GetAsyncErrorRequestStatByCodeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAsyncErrorRequestStatByCodeResponse
func (client *Client) GetAsyncErrorRequestStatByCodeWithOptions(request *GetAsyncErrorRequestStatByCodeRequest, runtime *dara.RuntimeOptions) (_result *GetAsyncErrorRequestStatByCodeResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DbName) {
		query["DbName"] = request.DbName
	}

	if !dara.IsNil(request.End) {
		query["End"] = request.End
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		query["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.Start) {
		query["Start"] = request.Start
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAsyncErrorRequestStatByCode"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAsyncErrorRequestStatByCodeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Asynchronously queries the MySQL error codes in SQL Explorer data and the number of SQL queries corresponding to each error code.
//
// Description:
//
// > GetAsyncErrorRequestStatByCode is an asynchronous operation After a request is sent, the complete results are not returned immediately. If the value of **isFinish*	- is **false*	- in the response, wait for 1 second and then send a request again. If the value of **isFinish*	- is **true**, the complete results are returned.
//
// - This API operation supports only ApsaraDB RDS for MySQL instances and PolarDB for MySQL clusters for which Database Autonomy Service (DAS) Enterprise Edition is enabled. For more information, see [Purchase DAS Enterprise Edition](https://help.aliyun.com/document_detail/163298.html).
//
// - If you use an SDK to call API operations of DAS, you must set the region ID to cn-shanghai.
//
// @param request - GetAsyncErrorRequestStatByCodeRequest
//
// @return GetAsyncErrorRequestStatByCodeResponse
func (client *Client) GetAsyncErrorRequestStatByCode(request *GetAsyncErrorRequestStatByCodeRequest) (_result *GetAsyncErrorRequestStatByCodeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAsyncErrorRequestStatByCodeResponse{}
	_body, _err := client.GetAsyncErrorRequestStatByCodeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Call GetAsyncErrorRequestStatResult to asynchronously get the execution error count for a specific SQL statement from the SQL Insight results of a database instance.
//
// Description:
//
// > This is an asynchronous call, so the complete results are not returned immediately. If the **isFinish*	- field in the response is **false**, wait 1s and retry the call. The complete results are returned when **isFinish*	- is **true**.
//
// - This operation supports only RDS MySQL and PolarDB for MySQL instances. Before you call this operation, ensure that DAS Enterprise Edition is enabled for the instance. For more information, see [Purchase DAS Enterprise Edition](https://help.aliyun.com/document_detail/163298.html).
//
// - When you use an SDK to call DAS, you must set the region to cn-shanghai.
//
// @param request - GetAsyncErrorRequestStatResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAsyncErrorRequestStatResultResponse
func (client *Client) GetAsyncErrorRequestStatResultWithOptions(request *GetAsyncErrorRequestStatResultRequest, runtime *dara.RuntimeOptions) (_result *GetAsyncErrorRequestStatResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DbName) {
		query["DbName"] = request.DbName
	}

	if !dara.IsNil(request.End) {
		query["End"] = request.End
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		query["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.SqlIdList) {
		query["SqlIdList"] = request.SqlIdList
	}

	if !dara.IsNil(request.Start) {
		query["Start"] = request.Start
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAsyncErrorRequestStatResult"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAsyncErrorRequestStatResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Call GetAsyncErrorRequestStatResult to asynchronously get the execution error count for a specific SQL statement from the SQL Insight results of a database instance.
//
// Description:
//
// > This is an asynchronous call, so the complete results are not returned immediately. If the **isFinish*	- field in the response is **false**, wait 1s and retry the call. The complete results are returned when **isFinish*	- is **true**.
//
// - This operation supports only RDS MySQL and PolarDB for MySQL instances. Before you call this operation, ensure that DAS Enterprise Edition is enabled for the instance. For more information, see [Purchase DAS Enterprise Edition](https://help.aliyun.com/document_detail/163298.html).
//
// - When you use an SDK to call DAS, you must set the region to cn-shanghai.
//
// @param request - GetAsyncErrorRequestStatResultRequest
//
// @return GetAsyncErrorRequestStatResultResponse
func (client *Client) GetAsyncErrorRequestStatResult(request *GetAsyncErrorRequestStatResultRequest) (_result *GetAsyncErrorRequestStatResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAsyncErrorRequestStatResultResponse{}
	_body, _err := client.GetAsyncErrorRequestStatResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the usage of auto-increment table IDs.
//
// Description:
//
// - This operation is applicable only to ApsaraDB RDS for MySQL instances and PolarDB for MySQL clusters.
//
// - If you use an Alibaba Cloud SDK or Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call DAS, you must set the region to cn-shanghai.
//
// @param request - GetAutoIncrementUsageStatisticRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAutoIncrementUsageStatisticResponse
func (client *Client) GetAutoIncrementUsageStatisticWithOptions(request *GetAutoIncrementUsageStatisticRequest, runtime *dara.RuntimeOptions) (_result *GetAutoIncrementUsageStatisticResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DbNames) {
		query["DbNames"] = request.DbNames
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RatioFilter) {
		query["RatioFilter"] = request.RatioFilter
	}

	if !dara.IsNil(request.RealTime) {
		query["RealTime"] = request.RealTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAutoIncrementUsageStatistic"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAutoIncrementUsageStatisticResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the usage of auto-increment table IDs.
//
// Description:
//
// - This operation is applicable only to ApsaraDB RDS for MySQL instances and PolarDB for MySQL clusters.
//
// - If you use an Alibaba Cloud SDK or Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call DAS, you must set the region to cn-shanghai.
//
// @param request - GetAutoIncrementUsageStatisticRequest
//
// @return GetAutoIncrementUsageStatisticResponse
func (client *Client) GetAutoIncrementUsageStatistic(request *GetAutoIncrementUsageStatisticRequest) (_result *GetAutoIncrementUsageStatisticResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAutoIncrementUsageStatisticResponse{}
	_body, _err := client.GetAutoIncrementUsageStatisticWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the automatic fragment recycling rules of database instances.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
// - If you use an SDK to call API operations of Database Autonomy Service (DAS), you must set the region ID to cn-shanghai.
//
// - The database instance is an ApsaraDB RDS for MySQL instance of High-availability Edition.
//
// - The database instance has four or more cores, and **innodb_file_per_table*	- is set to **ON**.
//
// @param request - GetAutoResourceOptimizeRulesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAutoResourceOptimizeRulesResponse
func (client *Client) GetAutoResourceOptimizeRulesWithOptions(request *GetAutoResourceOptimizeRulesRequest, runtime *dara.RuntimeOptions) (_result *GetAutoResourceOptimizeRulesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConsoleContext) {
		query["ConsoleContext"] = request.ConsoleContext
	}

	if !dara.IsNil(request.InstanceIds) {
		query["InstanceIds"] = request.InstanceIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAutoResourceOptimizeRules"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAutoResourceOptimizeRulesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the automatic fragment recycling rules of database instances.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
// - If you use an SDK to call API operations of Database Autonomy Service (DAS), you must set the region ID to cn-shanghai.
//
// - The database instance is an ApsaraDB RDS for MySQL instance of High-availability Edition.
//
// - The database instance has four or more cores, and **innodb_file_per_table*	- is set to **ON**.
//
// @param request - GetAutoResourceOptimizeRulesRequest
//
// @return GetAutoResourceOptimizeRulesResponse
func (client *Client) GetAutoResourceOptimizeRules(request *GetAutoResourceOptimizeRulesRequest) (_result *GetAutoResourceOptimizeRulesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAutoResourceOptimizeRulesResponse{}
	_body, _err := client.GetAutoResourceOptimizeRulesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the automatic SQL throttling rules of a database instance.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
// - If you use an SDK to call API operations of Database Autonomy Service (DAS), you must set the region ID to cn-shanghai.
//
// - The database instance that you want to manage must be of one of the following types:
//
//   - ApsaraDB RDS for MySQL High-availability Edition or Enterprise Edition that runs MySQL 5.6, MySQL 5.7, or MySQL 8.0
//
//   - PolarDB for MySQL Cluster Edition that runs MySQL 5.6, MySQL 5.7, or MySQL 8.0
//
// @param request - GetAutoThrottleRulesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAutoThrottleRulesResponse
func (client *Client) GetAutoThrottleRulesWithOptions(request *GetAutoThrottleRulesRequest, runtime *dara.RuntimeOptions) (_result *GetAutoThrottleRulesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConsoleContext) {
		query["ConsoleContext"] = request.ConsoleContext
	}

	if !dara.IsNil(request.InstanceIds) {
		query["InstanceIds"] = request.InstanceIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAutoThrottleRules"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAutoThrottleRulesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the automatic SQL throttling rules of a database instance.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
// - If you use an SDK to call API operations of Database Autonomy Service (DAS), you must set the region ID to cn-shanghai.
//
// - The database instance that you want to manage must be of one of the following types:
//
//   - ApsaraDB RDS for MySQL High-availability Edition or Enterprise Edition that runs MySQL 5.6, MySQL 5.7, or MySQL 8.0
//
//   - PolarDB for MySQL Cluster Edition that runs MySQL 5.6, MySQL 5.7, or MySQL 8.0
//
// @param request - GetAutoThrottleRulesRequest
//
// @return GetAutoThrottleRulesResponse
func (client *Client) GetAutoThrottleRules(request *GetAutoThrottleRulesRequest) (_result *GetAutoThrottleRulesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAutoThrottleRulesResponse{}
	_body, _err := client.GetAutoThrottleRulesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Returns details of autonomous notification events for a database instance.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
// - If you use Alibaba Cloud SDK or Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call operations of DAS, you must set the region ID to cn-shanghai.
//
// - After your instance is connected to DAS, notification events such as snapshot capture are triggered if DAS detects changes to database monitoring metrics during anomaly detection.
//
// > You can query the details of notification events only if the autonomy center is enabled. For more information, see [Autonomy center](https://help.aliyun.com/document_detail/152139.html).
//
// @param request - GetAutonomousNotifyEventContentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAutonomousNotifyEventContentResponse
func (client *Client) GetAutonomousNotifyEventContentWithOptions(request *GetAutonomousNotifyEventContentRequest, runtime *dara.RuntimeOptions) (_result *GetAutonomousNotifyEventContentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.SpanId) {
		query["SpanId"] = request.SpanId
	}

	if !dara.IsNil(request.Context) {
		query["__context"] = request.Context
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAutonomousNotifyEventContent"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAutonomousNotifyEventContentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Returns details of autonomous notification events for a database instance.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
// - If you use Alibaba Cloud SDK or Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call operations of DAS, you must set the region ID to cn-shanghai.
//
// - After your instance is connected to DAS, notification events such as snapshot capture are triggered if DAS detects changes to database monitoring metrics during anomaly detection.
//
// > You can query the details of notification events only if the autonomy center is enabled. For more information, see [Autonomy center](https://help.aliyun.com/document_detail/152139.html).
//
// @param request - GetAutonomousNotifyEventContentRequest
//
// @return GetAutonomousNotifyEventContentResponse
func (client *Client) GetAutonomousNotifyEventContent(request *GetAutonomousNotifyEventContentRequest) (_result *GetAutonomousNotifyEventContentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAutonomousNotifyEventContentResponse{}
	_body, _err := client.GetAutonomousNotifyEventContentWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the notification events of one or more urgency levels within a period.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
// - If you use Alibaba Cloud SDK or Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call operations of DAS, you must set the region ID to cn-shanghai.
//
// - After your instance is connected to DAS, notification events such as snapshot capture are triggered if DAS detects changes to database monitoring metrics during anomaly detection.
//
// > You can query the details of notification events only if the autonomy center is enabled. For more information, see [Autonomy center](https://help.aliyun.com/document_detail/152139.html).
//
// @param request - GetAutonomousNotifyEventsInRangeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAutonomousNotifyEventsInRangeResponse
func (client *Client) GetAutonomousNotifyEventsInRangeWithOptions(request *GetAutonomousNotifyEventsInRangeRequest, runtime *dara.RuntimeOptions) (_result *GetAutonomousNotifyEventsInRangeResponse, _err error) {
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

	if !dara.IsNil(request.EventContext) {
		query["EventContext"] = request.EventContext
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Level) {
		query["Level"] = request.Level
	}

	if !dara.IsNil(request.MinLevel) {
		query["MinLevel"] = request.MinLevel
	}

	if !dara.IsNil(request.NodeId) {
		query["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.PageOffset) {
		query["PageOffset"] = request.PageOffset
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.Context) {
		query["__context"] = request.Context
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAutonomousNotifyEventsInRange"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAutonomousNotifyEventsInRangeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the notification events of one or more urgency levels within a period.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
// - If you use Alibaba Cloud SDK or Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call operations of DAS, you must set the region ID to cn-shanghai.
//
// - After your instance is connected to DAS, notification events such as snapshot capture are triggered if DAS detects changes to database monitoring metrics during anomaly detection.
//
// > You can query the details of notification events only if the autonomy center is enabled. For more information, see [Autonomy center](https://help.aliyun.com/document_detail/152139.html).
//
// @param request - GetAutonomousNotifyEventsInRangeRequest
//
// @return GetAutonomousNotifyEventsInRangeResponse
func (client *Client) GetAutonomousNotifyEventsInRange(request *GetAutonomousNotifyEventsInRangeRequest) (_result *GetAutonomousNotifyEventsInRangeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAutonomousNotifyEventsInRangeResponse{}
	_body, _err := client.GetAutonomousNotifyEventsInRangeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the blocking data of an ApsaraDB RDS for SQL Server instance.
//
// Description:
//
// - This operation is applicable only to ApsaraDB RDS for SQL Server instances.
//
// - If you use an Alibaba Cloud SDK or Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call the API operations of DAS, you must set the region ID to cn-shanghai.
//
// @param request - GetBlockingDetailListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetBlockingDetailListResponse
func (client *Client) GetBlockingDetailListWithOptions(request *GetBlockingDetailListRequest, runtime *dara.RuntimeOptions) (_result *GetBlockingDetailListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DbNameList) {
		query["DbNameList"] = request.DbNameList
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PageNo) {
		query["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.QueryHash) {
		query["QueryHash"] = request.QueryHash
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetBlockingDetailList"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetBlockingDetailListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the blocking data of an ApsaraDB RDS for SQL Server instance.
//
// Description:
//
// - This operation is applicable only to ApsaraDB RDS for SQL Server instances.
//
// - If you use an Alibaba Cloud SDK or Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call the API operations of DAS, you must set the region ID to cn-shanghai.
//
// @param request - GetBlockingDetailListRequest
//
// @return GetBlockingDetailListResponse
func (client *Client) GetBlockingDetailList(request *GetBlockingDetailListRequest) (_result *GetBlockingDetailListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetBlockingDetailListResponse{}
	_body, _err := client.GetBlockingDetailListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the network connectivity diagnosis result from a user-specified IP address to a specified database instance.
//
// Description:
//
// Before you begin:
//
// - Use the latest version of Alibaba Cloud SDK or DAS SDK.
//
// - When calling DAS by using the SDK, set the region to cn-shanghai.
//
// - The database instance is connected to DAS.
//
// @param request - GetDBInstanceConnectivityDiagnosisRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDBInstanceConnectivityDiagnosisResponse
func (client *Client) GetDBInstanceConnectivityDiagnosisWithOptions(request *GetDBInstanceConnectivityDiagnosisRequest, runtime *dara.RuntimeOptions) (_result *GetDBInstanceConnectivityDiagnosisResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.SrcIp) {
		query["SrcIp"] = request.SrcIp
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDBInstanceConnectivityDiagnosis"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDBInstanceConnectivityDiagnosisResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the network connectivity diagnosis result from a user-specified IP address to a specified database instance.
//
// Description:
//
// Before you begin:
//
// - Use the latest version of Alibaba Cloud SDK or DAS SDK.
//
// - When calling DAS by using the SDK, set the region to cn-shanghai.
//
// - The database instance is connected to DAS.
//
// @param request - GetDBInstanceConnectivityDiagnosisRequest
//
// @return GetDBInstanceConnectivityDiagnosisResponse
func (client *Client) GetDBInstanceConnectivityDiagnosis(request *GetDBInstanceConnectivityDiagnosisRequest) (_result *GetDBInstanceConnectivityDiagnosisResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetDBInstanceConnectivityDiagnosisResponse{}
	_body, _err := client.GetDBInstanceConnectivityDiagnosisWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Provides a DAS large model interactive SSE interface. Supports features such as AI chat and performance diagnostics.
//
// Description:
//
// This is a paid API that is billed based on the number of output characters. Before using this API, make sure that you fully understand the billing method and [pricing](https://www.alibabacloud.com/help/en/das/product-overview/billing-details-of-the-previous-version#cad160563fbkd) of the DAS Agent product.
//
// @param request - GetDasAgentSSERequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDasAgentSSEResponse
func (client *Client) GetDasAgentSSEWithSSE(request *GetDasAgentSSERequest, runtime *dara.RuntimeOptions, _yield chan *GetDasAgentSSEResponse, _yieldErr chan error) {
	defer close(_yield)
	client.getDasAgentSSEWithSSE_opYieldFunc(_yield, _yieldErr, request, runtime)
	return
}

// Summary:
//
// Provides a DAS large model interactive SSE interface. Supports features such as AI chat and performance diagnostics.
//
// Description:
//
// This is a paid API that is billed based on the number of output characters. Before using this API, make sure that you fully understand the billing method and [pricing](https://www.alibabacloud.com/help/en/das/product-overview/billing-details-of-the-previous-version#cad160563fbkd) of the DAS Agent product.
//
// @param request - GetDasAgentSSERequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDasAgentSSEResponse
func (client *Client) GetDasAgentSSEWithOptions(request *GetDasAgentSSERequest, runtime *dara.RuntimeOptions) (_result *GetDasAgentSSEResponse, _err error) {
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

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Query) {
		query["Query"] = request.Query
	}

	if !dara.IsNil(request.SessionId) {
		query["SessionId"] = request.SessionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDasAgentSSE"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDasAgentSSEResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Provides a DAS large model interactive SSE interface. Supports features such as AI chat and performance diagnostics.
//
// Description:
//
// This is a paid API that is billed based on the number of output characters. Before using this API, make sure that you fully understand the billing method and [pricing](https://www.alibabacloud.com/help/en/das/product-overview/billing-details-of-the-previous-version#cad160563fbkd) of the DAS Agent product.
//
// @param request - GetDasAgentSSERequest
//
// @return GetDasAgentSSEResponse
func (client *Client) GetDasAgentSSE(request *GetDasAgentSSERequest) (_result *GetDasAgentSSEResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetDasAgentSSEResponse{}
	_body, _err := client.GetDasAgentSSEWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the storage usage of DAS Enterprise Edition V1 or V2 for a database instance.
//
// Description:
//
// - For information about the supported databases, see [DAS Enterprise Edition](https://help.aliyun.com/document_detail/190912.html).
//
// - When using the Alibaba Cloud or DAS SDK, use the latest version.
//
// - When invoking DAS by using the SDK, set the region to cn-shanghai.
//
// - This operation applies only to DAS Enterprise Edition V1 and V2.
//
// >Use the [DescribeSqlLogStatistic](https://help.aliyun.com/document_detail/2778836.html) operation to query the statistics information of DAS Enterprise Edition.
//
// @param request - GetDasProServiceUsageRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDasProServiceUsageResponse
func (client *Client) GetDasProServiceUsageWithOptions(request *GetDasProServiceUsageRequest, runtime *dara.RuntimeOptions) (_result *GetDasProServiceUsageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDasProServiceUsage"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDasProServiceUsageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the storage usage of DAS Enterprise Edition V1 or V2 for a database instance.
//
// Description:
//
// - For information about the supported databases, see [DAS Enterprise Edition](https://help.aliyun.com/document_detail/190912.html).
//
// - When using the Alibaba Cloud or DAS SDK, use the latest version.
//
// - When invoking DAS by using the SDK, set the region to cn-shanghai.
//
// - This operation applies only to DAS Enterprise Edition V1 and V2.
//
// >Use the [DescribeSqlLogStatistic](https://help.aliyun.com/document_detail/2778836.html) operation to query the statistics information of DAS Enterprise Edition.
//
// @param request - GetDasProServiceUsageRequest
//
// @return GetDasProServiceUsageResponse
func (client *Client) GetDasProServiceUsage(request *GetDasProServiceUsageRequest) (_result *GetDasProServiceUsageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetDasProServiceUsageResponse{}
	_body, _err := client.GetDasProServiceUsageWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves hot audit log data.
//
// Description:
//
// To use this operation, the following prerequisites must be met:
//
// - Use the latest version of the Alibaba Cloud SDK or DAS SDK.
//
// - When you use the SDK to call DAS, you must set the region to cn-shanghai.
//
// - The operation is applicable to PolarDB for MySQL, ApsaraDB RDS for MySQL, ApsaraDB RDS for PostgreSQL, and ApsaraDB RDS for SQL Server.
//
// - Log indexing is enabled for the instance.
//
// > The query start time cannot be earlier than 7 days ago. The interval between the query start time and the query end time cannot exceed 1 day. This operation returns a maximum of 10,000 records.
//
// @param request - GetDasSQLLogHotDataRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDasSQLLogHotDataResponse
func (client *Client) GetDasSQLLogHotDataWithOptions(request *GetDasSQLLogHotDataRequest, runtime *dara.RuntimeOptions) (_result *GetDasSQLLogHotDataResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Filters) {
		query["Filters"] = request.Filters
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AccountName) {
		body["AccountName"] = request.AccountName
	}

	if !dara.IsNil(request.ChildDBInstanceIDs) {
		body["ChildDBInstanceIDs"] = request.ChildDBInstanceIDs
	}

	if !dara.IsNil(request.DBName) {
		body["DBName"] = request.DBName
	}

	if !dara.IsNil(request.End) {
		body["End"] = request.End
	}

	if !dara.IsNil(request.Fail) {
		body["Fail"] = request.Fail
	}

	if !dara.IsNil(request.HostAddress) {
		body["HostAddress"] = request.HostAddress
	}

	if !dara.IsNil(request.InstanceId) {
		body["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.LogicalOperator) {
		body["LogicalOperator"] = request.LogicalOperator
	}

	if !dara.IsNil(request.MaxLatancy) {
		body["MaxLatancy"] = request.MaxLatancy
	}

	if !dara.IsNil(request.MaxRecordsPerPage) {
		body["MaxRecordsPerPage"] = request.MaxRecordsPerPage
	}

	if !dara.IsNil(request.MaxRows) {
		body["MaxRows"] = request.MaxRows
	}

	if !dara.IsNil(request.MaxScanRows) {
		body["MaxScanRows"] = request.MaxScanRows
	}

	if !dara.IsNil(request.MaxSpillCnt) {
		body["MaxSpillCnt"] = request.MaxSpillCnt
	}

	if !dara.IsNil(request.MinLatancy) {
		body["MinLatancy"] = request.MinLatancy
	}

	if !dara.IsNil(request.MinRows) {
		body["MinRows"] = request.MinRows
	}

	if !dara.IsNil(request.MinScanRows) {
		body["MinScanRows"] = request.MinScanRows
	}

	if !dara.IsNil(request.MinSpillCnt) {
		body["MinSpillCnt"] = request.MinSpillCnt
	}

	if !dara.IsNil(request.PageNumbers) {
		body["PageNumbers"] = request.PageNumbers
	}

	if !dara.IsNil(request.QueryKeyword) {
		body["QueryKeyword"] = request.QueryKeyword
	}

	if !dara.IsNil(request.Role) {
		body["Role"] = request.Role
	}

	if !dara.IsNil(request.SortKey) {
		body["SortKey"] = request.SortKey
	}

	if !dara.IsNil(request.SortMethod) {
		body["SortMethod"] = request.SortMethod
	}

	if !dara.IsNil(request.SqlType) {
		body["SqlType"] = request.SqlType
	}

	if !dara.IsNil(request.Start) {
		body["Start"] = request.Start
	}

	if !dara.IsNil(request.State) {
		body["State"] = request.State
	}

	if !dara.IsNil(request.ThreadID) {
		body["ThreadID"] = request.ThreadID
	}

	if !dara.IsNil(request.TraceId) {
		body["TraceId"] = request.TraceId
	}

	if !dara.IsNil(request.TransactionId) {
		body["TransactionId"] = request.TransactionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDasSQLLogHotData"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDasSQLLogHotDataResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves hot audit log data.
//
// Description:
//
// To use this operation, the following prerequisites must be met:
//
// - Use the latest version of the Alibaba Cloud SDK or DAS SDK.
//
// - When you use the SDK to call DAS, you must set the region to cn-shanghai.
//
// - The operation is applicable to PolarDB for MySQL, ApsaraDB RDS for MySQL, ApsaraDB RDS for PostgreSQL, and ApsaraDB RDS for SQL Server.
//
// - Log indexing is enabled for the instance.
//
// > The query start time cannot be earlier than 7 days ago. The interval between the query start time and the query end time cannot exceed 1 day. This operation returns a maximum of 10,000 records.
//
// @param request - GetDasSQLLogHotDataRequest
//
// @return GetDasSQLLogHotDataResponse
func (client *Client) GetDasSQLLogHotData(request *GetDasSQLLogHotDataRequest) (_result *GetDasSQLLogHotDataResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetDasSQLLogHotDataResponse{}
	_body, _err := client.GetDasSQLLogHotDataWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the detailed information for a single deadlock event.
//
// Description:
//
// This API fetches the full details of a specific deadlock, including the transactions involved, the SQL statements, and the locks held and waited for. The deadlock can be from either a recent analysis or a full historical analysis. For more information, see [Deadlock analysis](https://help.aliyun.com/document_detail/2858236.html).
//
// Before you call this operation, ensure the following:
//
// - **Supported engines**:
//
//   - For recent deadlock analysis: ApsaraDB RDS for MySQL, self-managed MySQL, PolarDB for MySQL, PolarDB-X 2.0.
//
//   - For full deadlock analysis: ApsaraDB RDS for MySQL or PolarDB for MySQL with [DAS Economy Edition](https://help.aliyun.com/document_detail/2666482.html) or [DAS Professional Edition](https://help.aliyun.com/document_detail/190912.html) enabled.
//
// - **SDK version**: Use the latest version of the Alibaba Cloud SDK.
//
// - **Region**: If you call the API via the SDK, set the region ID to `cn-shanghai`.
//
// @param request - GetDeadLockDetailRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDeadLockDetailResponse
func (client *Client) GetDeadLockDetailWithOptions(request *GetDeadLockDetailRequest, runtime *dara.RuntimeOptions) (_result *GetDeadLockDetailResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		query["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.Source) {
		query["Source"] = request.Source
	}

	if !dara.IsNil(request.TextId) {
		query["TextId"] = request.TextId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDeadLockDetail"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDeadLockDetailResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the detailed information for a single deadlock event.
//
// Description:
//
// This API fetches the full details of a specific deadlock, including the transactions involved, the SQL statements, and the locks held and waited for. The deadlock can be from either a recent analysis or a full historical analysis. For more information, see [Deadlock analysis](https://help.aliyun.com/document_detail/2858236.html).
//
// Before you call this operation, ensure the following:
//
// - **Supported engines**:
//
//   - For recent deadlock analysis: ApsaraDB RDS for MySQL, self-managed MySQL, PolarDB for MySQL, PolarDB-X 2.0.
//
//   - For full deadlock analysis: ApsaraDB RDS for MySQL or PolarDB for MySQL with [DAS Economy Edition](https://help.aliyun.com/document_detail/2666482.html) or [DAS Professional Edition](https://help.aliyun.com/document_detail/190912.html) enabled.
//
// - **SDK version**: Use the latest version of the Alibaba Cloud SDK.
//
// - **Region**: If you call the API via the SDK, set the region ID to `cn-shanghai`.
//
// @param request - GetDeadLockDetailRequest
//
// @return GetDeadLockDetailResponse
func (client *Client) GetDeadLockDetail(request *GetDeadLockDetailRequest) (_result *GetDeadLockDetailResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetDeadLockDetailResponse{}
	_body, _err := client.GetDeadLockDetailWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the deadlock details of an ApsaraDB RDS for SQL Server instance.
//
// Description:
//
// This operation is applicable only to ApsaraDB RDS for SQL Server instances.
//
//   - Use the latest version of the Alibaba Cloud or DAS SDK.
//
//   - When you use the SDK to call DAS, set the region to cn-shanghai.
//
// @param request - GetDeadLockDetailListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDeadLockDetailListResponse
func (client *Client) GetDeadLockDetailListWithOptions(request *GetDeadLockDetailListRequest, runtime *dara.RuntimeOptions) (_result *GetDeadLockDetailListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DbNameList) {
		query["DbNameList"] = request.DbNameList
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PageNo) {
		query["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDeadLockDetailList"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDeadLockDetailListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the deadlock details of an ApsaraDB RDS for SQL Server instance.
//
// Description:
//
// This operation is applicable only to ApsaraDB RDS for SQL Server instances.
//
//   - Use the latest version of the Alibaba Cloud or DAS SDK.
//
//   - When you use the SDK to call DAS, set the region to cn-shanghai.
//
// @param request - GetDeadLockDetailListRequest
//
// @return GetDeadLockDetailListResponse
func (client *Client) GetDeadLockDetailList(request *GetDeadLockDetailListRequest) (_result *GetDeadLockDetailListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetDeadLockDetailListResponse{}
	_body, _err := client.GetDeadLockDetailListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the historical analysis tasks for recent and full deadlock analysis.
//
// Description:
//
// Retrieves the historical analysis records for recent and full deadlock analysis. For more information, see [Deadlock analysis](https://help.aliyun.com/document_detail/2858236.html).
//
// The following requirements must be met before you call this operation:
//
// - To query historical analysis records of recent deadlocks, the destination database engine must be RDS MySQL, self-managed MySQL, PolarDB for MySQL, or PolarDB-X 2.0.
//
// - To query historical analysis records of full deadlocks, the destination database engine must be RDS MySQL or PolarDB for MySQL, and [DAS Alibaba Cloud Managed Services (formerly known as Economy Edition)](https://help.aliyun.com/document_detail/2666482.html) must be enabled.
//
// - Use the latest version of the Alibaba Cloud SDK or DAS SDK.
//
// - When you use an SDK to call the DAS service, set the region to cn-shanghai.
//
// @param request - GetDeadLockHistoryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDeadLockHistoryResponse
func (client *Client) GetDeadLockHistoryWithOptions(request *GetDeadLockHistoryRequest, runtime *dara.RuntimeOptions) (_result *GetDeadLockHistoryResponse, _err error) {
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

	if !dara.IsNil(request.NodeId) {
		query["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.PageNo) {
		query["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Source) {
		query["Source"] = request.Source
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDeadLockHistory"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDeadLockHistoryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the historical analysis tasks for recent and full deadlock analysis.
//
// Description:
//
// Retrieves the historical analysis records for recent and full deadlock analysis. For more information, see [Deadlock analysis](https://help.aliyun.com/document_detail/2858236.html).
//
// The following requirements must be met before you call this operation:
//
// - To query historical analysis records of recent deadlocks, the destination database engine must be RDS MySQL, self-managed MySQL, PolarDB for MySQL, or PolarDB-X 2.0.
//
// - To query historical analysis records of full deadlocks, the destination database engine must be RDS MySQL or PolarDB for MySQL, and [DAS Alibaba Cloud Managed Services (formerly known as Economy Edition)](https://help.aliyun.com/document_detail/2666482.html) must be enabled.
//
// - Use the latest version of the Alibaba Cloud SDK or DAS SDK.
//
// - When you use an SDK to call the DAS service, set the region to cn-shanghai.
//
// @param request - GetDeadLockHistoryRequest
//
// @return GetDeadLockHistoryResponse
func (client *Client) GetDeadLockHistory(request *GetDeadLockHistoryRequest) (_result *GetDeadLockHistoryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetDeadLockHistoryResponse{}
	_body, _err := client.GetDeadLockHistoryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the trend of deadlock counts based on full deadlock analysis of error logs within a specified time range.
//
// Description:
//
// This operation queries the number of deadlocks based on full deadlock analysis within a specified time range. Database Autonomy Service (DAS) periodically analyzes error logs, parses deadlock information, and calculates the trend of deadlock counts. For details, see [Full deadlock analysis](https://help.aliyun.com/document_detail/2858236.html).
//
// Before you invoke this operation, ensure that the following prerequisites are met:
//
// - The target database engine is ApsaraDB RDS for MySQL or PolarDB for MySQL, and [DAS Alibaba Cloud Managed Services (formerly DAS Economy Edition)](https://help.aliyun.com/document_detail/2666482.html) is activated.
//
// - If you use the Alibaba Cloud SDK or DAS SDK, use the latest version.
//
// - When you use an SDK to invoke DAS, set the region to cn-shanghai.
//
// @param request - GetDeadlockHistogramRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDeadlockHistogramResponse
func (client *Client) GetDeadlockHistogramWithOptions(request *GetDeadlockHistogramRequest, runtime *dara.RuntimeOptions) (_result *GetDeadlockHistogramResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.EndTime) {
		body["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceId) {
		body["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		body["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.StartTime) {
		body["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.Status) {
		body["Status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDeadlockHistogram"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDeadlockHistogramResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the trend of deadlock counts based on full deadlock analysis of error logs within a specified time range.
//
// Description:
//
// This operation queries the number of deadlocks based on full deadlock analysis within a specified time range. Database Autonomy Service (DAS) periodically analyzes error logs, parses deadlock information, and calculates the trend of deadlock counts. For details, see [Full deadlock analysis](https://help.aliyun.com/document_detail/2858236.html).
//
// Before you invoke this operation, ensure that the following prerequisites are met:
//
// - The target database engine is ApsaraDB RDS for MySQL or PolarDB for MySQL, and [DAS Alibaba Cloud Managed Services (formerly DAS Economy Edition)](https://help.aliyun.com/document_detail/2666482.html) is activated.
//
// - If you use the Alibaba Cloud SDK or DAS SDK, use the latest version.
//
// - When you use an SDK to invoke DAS, set the region to cn-shanghai.
//
// @param request - GetDeadlockHistogramRequest
//
// @return GetDeadlockHistogramResponse
func (client *Client) GetDeadlockHistogram(request *GetDeadlockHistogramRequest) (_result *GetDeadlockHistogramResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetDeadlockHistogramResponse{}
	_body, _err := client.GetDeadlockHistogramWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Asynchronously queries information about failed SQL queries in SQL Explorer data. You can query up to 20 failed SQL queries within the specific time range.
//
// Description:
//
// > GetErrorRequestSample is an asynchronous operation. After a request is sent, the complete results are not returned immediately. If the value of **isFinish*	- is **false*	- in the response, wait for 1 second and then send a request again. If the value of **isFinish*	- is **true**, the complete results are returned.
//
// - This API operation supports only ApsaraDB RDS for MySQL instances and PolarDB for MySQL clusters for which Database Autonomy Service (DAS) Enterprise Edition is enabled. For more information, see [Purchase DAS Enterprise Edition](https://help.aliyun.com/document_detail/163298.html).
//
// - If you use an SDK to call API operations of DAS, you must set the region ID to cn-shanghai.
//
// @param request - GetErrorRequestSampleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetErrorRequestSampleResponse
func (client *Client) GetErrorRequestSampleWithOptions(request *GetErrorRequestSampleRequest, runtime *dara.RuntimeOptions) (_result *GetErrorRequestSampleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.DbName) {
		query["DbName"] = request.DbName
	}

	if !dara.IsNil(request.End) {
		query["End"] = request.End
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		query["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.SqlId) {
		query["SqlId"] = request.SqlId
	}

	if !dara.IsNil(request.Start) {
		query["Start"] = request.Start
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetErrorRequestSample"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetErrorRequestSampleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Asynchronously queries information about failed SQL queries in SQL Explorer data. You can query up to 20 failed SQL queries within the specific time range.
//
// Description:
//
// > GetErrorRequestSample is an asynchronous operation. After a request is sent, the complete results are not returned immediately. If the value of **isFinish*	- is **false*	- in the response, wait for 1 second and then send a request again. If the value of **isFinish*	- is **true**, the complete results are returned.
//
// - This API operation supports only ApsaraDB RDS for MySQL instances and PolarDB for MySQL clusters for which Database Autonomy Service (DAS) Enterprise Edition is enabled. For more information, see [Purchase DAS Enterprise Edition](https://help.aliyun.com/document_detail/163298.html).
//
// - If you use an SDK to call API operations of DAS, you must set the region ID to cn-shanghai.
//
// @param request - GetErrorRequestSampleRequest
//
// @return GetErrorRequestSampleResponse
func (client *Client) GetErrorRequestSample(request *GetErrorRequestSampleRequest) (_result *GetErrorRequestSampleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetErrorRequestSampleResponse{}
	_body, _err := client.GetErrorRequestSampleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the event subscription settings of a database instance.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
// - If you use an Alibaba Cloud SDK or a Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call operations of DAS, you must set the region ID to cn-shanghai.
//
// - The database instance that you want to manage is connected to DAS.
//
// @param request - GetEventSubscriptionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetEventSubscriptionResponse
func (client *Client) GetEventSubscriptionWithOptions(request *GetEventSubscriptionRequest, runtime *dara.RuntimeOptions) (_result *GetEventSubscriptionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetEventSubscription"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetEventSubscriptionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the event subscription settings of a database instance.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
// - If you use an Alibaba Cloud SDK or a Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call operations of DAS, you must set the region ID to cn-shanghai.
//
// - The database instance that you want to manage is connected to DAS.
//
// @param request - GetEventSubscriptionRequest
//
// @return GetEventSubscriptionResponse
func (client *Client) GetEventSubscription(request *GetEventSubscriptionRequest) (_result *GetEventSubscriptionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetEventSubscriptionResponse{}
	_body, _err := client.GetEventSubscriptionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Collects the full request statistics in the SQL Explorer results of a database instance by access source.
//
// Description:
//
// The SQL Explorer feature allows you to check the health status of SQL statements and troubleshoot performance issues. For more information, see [SQL Explorer](https://help.aliyun.com/document_detail/204096.html).
//
// - For more information about database instances that support this feature, see [Overview](https://help.aliyun.com/document_detail/190912.html).
//
// - If you use an SDK to call API operations of Database Autonomy Service (DAS), you must set the region ID to cn-shanghai.
//
// @param request - GetFullRequestOriginStatByInstanceIdRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetFullRequestOriginStatByInstanceIdResponse
func (client *Client) GetFullRequestOriginStatByInstanceIdWithOptions(request *GetFullRequestOriginStatByInstanceIdRequest, runtime *dara.RuntimeOptions) (_result *GetFullRequestOriginStatByInstanceIdResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Asc) {
		query["Asc"] = request.Asc
	}

	if !dara.IsNil(request.End) {
		query["End"] = request.End
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		query["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.OrderBy) {
		query["OrderBy"] = request.OrderBy
	}

	if !dara.IsNil(request.PageNo) {
		query["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Role) {
		query["Role"] = request.Role
	}

	if !dara.IsNil(request.SqlType) {
		query["SqlType"] = request.SqlType
	}

	if !dara.IsNil(request.Start) {
		query["Start"] = request.Start
	}

	if !dara.IsNil(request.UserId) {
		query["UserId"] = request.UserId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetFullRequestOriginStatByInstanceId"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetFullRequestOriginStatByInstanceIdResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Collects the full request statistics in the SQL Explorer results of a database instance by access source.
//
// Description:
//
// The SQL Explorer feature allows you to check the health status of SQL statements and troubleshoot performance issues. For more information, see [SQL Explorer](https://help.aliyun.com/document_detail/204096.html).
//
// - For more information about database instances that support this feature, see [Overview](https://help.aliyun.com/document_detail/190912.html).
//
// - If you use an SDK to call API operations of Database Autonomy Service (DAS), you must set the region ID to cn-shanghai.
//
// @param request - GetFullRequestOriginStatByInstanceIdRequest
//
// @return GetFullRequestOriginStatByInstanceIdResponse
func (client *Client) GetFullRequestOriginStatByInstanceId(request *GetFullRequestOriginStatByInstanceIdRequest) (_result *GetFullRequestOriginStatByInstanceIdResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetFullRequestOriginStatByInstanceIdResponse{}
	_body, _err := client.GetFullRequestOriginStatByInstanceIdWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries SQL sample data from the SQL Explorer results of a database instance by SQL ID by calling the GetFullRequestSampleByInstanceId operation. A maximum of 20 sample records are returned.
//
// Description:
//
// The SQL Explorer feature allows you to diagnose SQL health and troubleshoot performance issues. For details, see [SQL Explorer](https://help.aliyun.com/document_detail/204096.html).
//
// - For information about supported database engines, see [SQL Explorer](https://help.aliyun.com/document_detail/204096.html).
//
// - When you use an SDK to invoke DAS, set the region to cn-shanghai.
//
// @param request - GetFullRequestSampleByInstanceIdRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetFullRequestSampleByInstanceIdResponse
func (client *Client) GetFullRequestSampleByInstanceIdWithOptions(request *GetFullRequestSampleByInstanceIdRequest, runtime *dara.RuntimeOptions) (_result *GetFullRequestSampleByInstanceIdResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Role) {
		query["Role"] = request.Role
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.End) {
		body["End"] = request.End
	}

	if !dara.IsNil(request.InstanceId) {
		body["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.SqlId) {
		body["SqlId"] = request.SqlId
	}

	if !dara.IsNil(request.Start) {
		body["Start"] = request.Start
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetFullRequestSampleByInstanceId"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetFullRequestSampleByInstanceIdResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries SQL sample data from the SQL Explorer results of a database instance by SQL ID by calling the GetFullRequestSampleByInstanceId operation. A maximum of 20 sample records are returned.
//
// Description:
//
// The SQL Explorer feature allows you to diagnose SQL health and troubleshoot performance issues. For details, see [SQL Explorer](https://help.aliyun.com/document_detail/204096.html).
//
// - For information about supported database engines, see [SQL Explorer](https://help.aliyun.com/document_detail/204096.html).
//
// - When you use an SDK to invoke DAS, set the region to cn-shanghai.
//
// @param request - GetFullRequestSampleByInstanceIdRequest
//
// @return GetFullRequestSampleByInstanceIdResponse
func (client *Client) GetFullRequestSampleByInstanceId(request *GetFullRequestSampleByInstanceIdRequest) (_result *GetFullRequestSampleByInstanceIdResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetFullRequestSampleByInstanceIdResponse{}
	_body, _err := client.GetFullRequestSampleByInstanceIdWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Asynchronously retrieves the full request statistics from the SQL Explorer results of a database instance by SQL ID.
//
// Description:
//
// > After an asynchronous call, the complete result is not returned immediately. If the **isFinish*	- parameter in the returned data is **false**, wait 1 second and call the operation again until **isFinish*	- is **true**, which indicates that the complete result is returned.
//
// The SQL Explorer feature provides SQL health diagnosis and troubleshooting for performance issues. For more information, see [SQL Explorer](https://help.aliyun.com/document_detail/204096.html).
//
// - For supported database instances, see [DAS Enterprise Edition usage notes](https://help.aliyun.com/document_detail/190912.html).
//
// - When you use an SDK to call DAS, you must set the region to cn-shanghai.
//
// - Starting September 1, 2024, due to the optimization of the SQL template algorithm, the value of the SqlId field will change when you call this operation. For more information, see [Notice: Optimization of the SQL template algorithm](https://help.aliyun.com/document_detail/2845725.html).
//
// @param request - GetFullRequestStatResultByInstanceIdRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetFullRequestStatResultByInstanceIdResponse
func (client *Client) GetFullRequestStatResultByInstanceIdWithOptions(request *GetFullRequestStatResultByInstanceIdRequest, runtime *dara.RuntimeOptions) (_result *GetFullRequestStatResultByInstanceIdResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Asc) {
		query["Asc"] = request.Asc
	}

	if !dara.IsNil(request.DbName) {
		query["DbName"] = request.DbName
	}

	if !dara.IsNil(request.End) {
		query["End"] = request.End
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Keyword) {
		query["Keyword"] = request.Keyword
	}

	if !dara.IsNil(request.NodeId) {
		query["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.OrderBy) {
		query["OrderBy"] = request.OrderBy
	}

	if !dara.IsNil(request.OriginHost) {
		query["OriginHost"] = request.OriginHost
	}

	if !dara.IsNil(request.PageNo) {
		query["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Role) {
		query["Role"] = request.Role
	}

	if !dara.IsNil(request.SqlId) {
		query["SqlId"] = request.SqlId
	}

	if !dara.IsNil(request.SqlType) {
		query["SqlType"] = request.SqlType
	}

	if !dara.IsNil(request.Start) {
		query["Start"] = request.Start
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetFullRequestStatResultByInstanceId"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetFullRequestStatResultByInstanceIdResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Asynchronously retrieves the full request statistics from the SQL Explorer results of a database instance by SQL ID.
//
// Description:
//
// > After an asynchronous call, the complete result is not returned immediately. If the **isFinish*	- parameter in the returned data is **false**, wait 1 second and call the operation again until **isFinish*	- is **true**, which indicates that the complete result is returned.
//
// The SQL Explorer feature provides SQL health diagnosis and troubleshooting for performance issues. For more information, see [SQL Explorer](https://help.aliyun.com/document_detail/204096.html).
//
// - For supported database instances, see [DAS Enterprise Edition usage notes](https://help.aliyun.com/document_detail/190912.html).
//
// - When you use an SDK to call DAS, you must set the region to cn-shanghai.
//
// - Starting September 1, 2024, due to the optimization of the SQL template algorithm, the value of the SqlId field will change when you call this operation. For more information, see [Notice: Optimization of the SQL template algorithm](https://help.aliyun.com/document_detail/2845725.html).
//
// @param request - GetFullRequestStatResultByInstanceIdRequest
//
// @return GetFullRequestStatResultByInstanceIdResponse
func (client *Client) GetFullRequestStatResultByInstanceId(request *GetFullRequestStatResultByInstanceIdRequest) (_result *GetFullRequestStatResultByInstanceIdResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetFullRequestStatResultByInstanceIdResponse{}
	_body, _err := client.GetFullRequestStatResultByInstanceIdWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the details of a DAS Agent automated operations report.
//
// Description:
//
// Enabling the automated operations report feature for DAS Agent allows the system to perform periodic inspections on target instances and generate reports. Currently, only daily reports are supported. This operation is used to query report details.
//
// Before you begin:
//
// - Activate DAS Agent and ensure that the agent is still within its validity period.
//
// - Enable the daily report feature on the DAS Agent configuration page.
//
// - When using the Alibaba Cloud SDK, ensure that the version of aliyun-sdk-core is later than 4.3.3. Use the latest version.
//
// - Use DAS SDK 1.0.3 or later.
//
// - When calling DAS by using the SDK, set the region to cn-shanghai.
//
// @param request - GetInstanceGroupInspectReportDetailRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetInstanceGroupInspectReportDetailResponse
func (client *Client) GetInstanceGroupInspectReportDetailWithOptions(request *GetInstanceGroupInspectReportDetailRequest, runtime *dara.RuntimeOptions) (_result *GetInstanceGroupInspectReportDetailResponse, _err error) {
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

	if !dara.IsNil(request.ReportType) {
		query["ReportType"] = request.ReportType
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ReportId) {
		body["ReportId"] = request.ReportId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetInstanceGroupInspectReportDetail"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetInstanceGroupInspectReportDetailResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a DAS Agent automated operations report.
//
// Description:
//
// Enabling the automated operations report feature for DAS Agent allows the system to perform periodic inspections on target instances and generate reports. Currently, only daily reports are supported. This operation is used to query report details.
//
// Before you begin:
//
// - Activate DAS Agent and ensure that the agent is still within its validity period.
//
// - Enable the daily report feature on the DAS Agent configuration page.
//
// - When using the Alibaba Cloud SDK, ensure that the version of aliyun-sdk-core is later than 4.3.3. Use the latest version.
//
// - Use DAS SDK 1.0.3 or later.
//
// - When calling DAS by using the SDK, set the region to cn-shanghai.
//
// @param request - GetInstanceGroupInspectReportDetailRequest
//
// @return GetInstanceGroupInspectReportDetailResponse
func (client *Client) GetInstanceGroupInspectReportDetail(request *GetInstanceGroupInspectReportDetailRequest) (_result *GetInstanceGroupInspectReportDetailResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetInstanceGroupInspectReportDetailResponse{}
	_body, _err := client.GetInstanceGroupInspectReportDetailWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the list of O&M reports generated by DAS Agent.
//
// Description:
//
// Enabling the O&M report feature of DAS Agent allows the system to perform regular inspections on target instances and generate reports. Currently, only daily reports are supported.
//
// Before you call this operation, ensure that the following prerequisites are met:
//
// - You have activated DAS Agent and the agent is still valid.
//
// - You have enabled the daily report feature on the DAS Agent configuration page.
//
// - If you use the Alibaba Cloud SDK, ensure that the version of aliyun-sdk-core is later than 4.3.3. Use the latest version.
//
// - The version of the DAS SDK is 1.0.3 or later.
//
// - When you use the SDK to call DAS, set the region to cn-shanghai.
//
// @param request - GetInstanceGroupInspectReportListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetInstanceGroupInspectReportListResponse
func (client *Client) GetInstanceGroupInspectReportListWithOptions(request *GetInstanceGroupInspectReportListRequest, runtime *dara.RuntimeOptions) (_result *GetInstanceGroupInspectReportListResponse, _err error) {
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

	if !dara.IsNil(request.GroupId) {
		query["GroupId"] = request.GroupId
	}

	if !dara.IsNil(request.ReportType) {
		query["ReportType"] = request.ReportType
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.EndTime) {
		body["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.StartTime) {
		body["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetInstanceGroupInspectReportList"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetInstanceGroupInspectReportListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of O&M reports generated by DAS Agent.
//
// Description:
//
// Enabling the O&M report feature of DAS Agent allows the system to perform regular inspections on target instances and generate reports. Currently, only daily reports are supported.
//
// Before you call this operation, ensure that the following prerequisites are met:
//
// - You have activated DAS Agent and the agent is still valid.
//
// - You have enabled the daily report feature on the DAS Agent configuration page.
//
// - If you use the Alibaba Cloud SDK, ensure that the version of aliyun-sdk-core is later than 4.3.3. Use the latest version.
//
// - The version of the DAS SDK is 1.0.3 or later.
//
// - When you use the SDK to call DAS, set the region to cn-shanghai.
//
// @param request - GetInstanceGroupInspectReportListRequest
//
// @return GetInstanceGroupInspectReportListResponse
func (client *Client) GetInstanceGroupInspectReportList(request *GetInstanceGroupInspectReportListRequest) (_result *GetInstanceGroupInspectReportListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetInstanceGroupInspectReportListResponse{}
	_body, _err := client.GetInstanceGroupInspectReportListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the inspection and scoring results of database instances.
//
// Description:
//
// Database Autonomy Service (DAS) supports the inspection and scoring feature. This feature performs regular inspections on target instances and provides health scores to help you understand the database running status. For more information, see [Inspection and scoring](https://help.aliyun.com/document_detail/205659.html).
//
// Before you call this operation, ensure that the following prerequisites are met:
//
// - This operation is applicable only to ApsaraDB RDS for MySQL, self-managed MySQL databases on ECS instances, self-managed MySQL databases in data centers, Tair (Redis OSS-compatible), and PolarDB for MySQL.
//
// - If you use the Alibaba Cloud SDK, ensure that the version of aliyun-sdk-core is later than 4.3.3. Use the latest version.
//
// - The version of the DAS SDK is 1.0.3 or later.
//
// - When you use the SDK to call DAS, set the region to cn-shanghai.
//
// @param request - GetInstanceInspectionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetInstanceInspectionsResponse
func (client *Client) GetInstanceInspectionsWithOptions(request *GetInstanceInspectionsRequest, runtime *dara.RuntimeOptions) (_result *GetInstanceInspectionsResponse, _err error) {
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

	if !dara.IsNil(request.Engine) {
		query["Engine"] = request.Engine
	}

	if !dara.IsNil(request.InstanceArea) {
		query["InstanceArea"] = request.InstanceArea
	}

	if !dara.IsNil(request.PageNo) {
		query["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ResourceGroupId) {
		query["ResourceGroupId"] = request.ResourceGroupId
	}

	if !dara.IsNil(request.SearchMap) {
		query["SearchMap"] = request.SearchMap
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetInstanceInspections"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetInstanceInspectionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the inspection and scoring results of database instances.
//
// Description:
//
// Database Autonomy Service (DAS) supports the inspection and scoring feature. This feature performs regular inspections on target instances and provides health scores to help you understand the database running status. For more information, see [Inspection and scoring](https://help.aliyun.com/document_detail/205659.html).
//
// Before you call this operation, ensure that the following prerequisites are met:
//
// - This operation is applicable only to ApsaraDB RDS for MySQL, self-managed MySQL databases on ECS instances, self-managed MySQL databases in data centers, Tair (Redis OSS-compatible), and PolarDB for MySQL.
//
// - If you use the Alibaba Cloud SDK, ensure that the version of aliyun-sdk-core is later than 4.3.3. Use the latest version.
//
// - The version of the DAS SDK is 1.0.3 or later.
//
// - When you use the SDK to call DAS, set the region to cn-shanghai.
//
// @param request - GetInstanceInspectionsRequest
//
// @return GetInstanceInspectionsResponse
func (client *Client) GetInstanceInspections(request *GetInstanceInspectionsRequest) (_result *GetInstanceInspectionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetInstanceInspectionsResponse{}
	_body, _err := client.GetInstanceInspectionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Returns details of all missing indexes for an instance.
//
// Description:
//
// - This operation is applicable only to ApsaraDB RDS for SQL Server instances.
//
// - If you use an Alibaba Cloud SDK or Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call the API operations of DAS, you must set the region ID to cn-shanghai.
//
// @param request - GetInstanceMissingIndexListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetInstanceMissingIndexListResponse
func (client *Client) GetInstanceMissingIndexListWithOptions(request *GetInstanceMissingIndexListRequest, runtime *dara.RuntimeOptions) (_result *GetInstanceMissingIndexListResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AvgTotalUserCost) {
		query["AvgTotalUserCost"] = request.AvgTotalUserCost
	}

	if !dara.IsNil(request.AvgUserImpact) {
		query["AvgUserImpact"] = request.AvgUserImpact
	}

	if !dara.IsNil(request.EndTime) {
		query["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.IndexCount) {
		query["IndexCount"] = request.IndexCount
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.ObjectName) {
		query["ObjectName"] = request.ObjectName
	}

	if !dara.IsNil(request.PageNo) {
		query["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ReservedPages) {
		query["ReservedPages"] = request.ReservedPages
	}

	if !dara.IsNil(request.ReservedSize) {
		query["ReservedSize"] = request.ReservedSize
	}

	if !dara.IsNil(request.RowCount) {
		query["RowCount"] = request.RowCount
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.UniqueCompiles) {
		query["UniqueCompiles"] = request.UniqueCompiles
	}

	if !dara.IsNil(request.UserScans) {
		query["UserScans"] = request.UserScans
	}

	if !dara.IsNil(request.UserSeeks) {
		query["UserSeeks"] = request.UserSeeks
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetInstanceMissingIndexList"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetInstanceMissingIndexListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Returns details of all missing indexes for an instance.
//
// Description:
//
// - This operation is applicable only to ApsaraDB RDS for SQL Server instances.
//
// - If you use an Alibaba Cloud SDK or Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call the API operations of DAS, you must set the region ID to cn-shanghai.
//
// @param request - GetInstanceMissingIndexListRequest
//
// @return GetInstanceMissingIndexListResponse
func (client *Client) GetInstanceMissingIndexList(request *GetInstanceMissingIndexListRequest) (_result *GetInstanceMissingIndexListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetInstanceMissingIndexListResponse{}
	_body, _err := client.GetInstanceMissingIndexListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries statistics on automatic SQL optimization events within a period of time, such as the total number of optimization events and the maximum improvement.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
// - If you use an Alibaba Cloud SDK or a Database Autonomy Service (DAS) SDK to call this API operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call API operations of DAS, you must set the region ID to cn-shanghai.
//
// - The database engine is ApsaraDB RDS for MySQL or PolarDB for MySQL.
//
// @param request - GetInstanceSqlOptimizeStatisticRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetInstanceSqlOptimizeStatisticResponse
func (client *Client) GetInstanceSqlOptimizeStatisticWithOptions(request *GetInstanceSqlOptimizeStatisticRequest, runtime *dara.RuntimeOptions) (_result *GetInstanceSqlOptimizeStatisticResponse, _err error) {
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

	if !dara.IsNil(request.FilterEnable) {
		query["FilterEnable"] = request.FilterEnable
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		query["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.Threshold) {
		query["Threshold"] = request.Threshold
	}

	if !dara.IsNil(request.UseMerging) {
		query["UseMerging"] = request.UseMerging
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetInstanceSqlOptimizeStatistic"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetInstanceSqlOptimizeStatisticResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries statistics on automatic SQL optimization events within a period of time, such as the total number of optimization events and the maximum improvement.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
// - If you use an Alibaba Cloud SDK or a Database Autonomy Service (DAS) SDK to call this API operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call API operations of DAS, you must set the region ID to cn-shanghai.
//
// - The database engine is ApsaraDB RDS for MySQL or PolarDB for MySQL.
//
// @param request - GetInstanceSqlOptimizeStatisticRequest
//
// @return GetInstanceSqlOptimizeStatisticResponse
func (client *Client) GetInstanceSqlOptimizeStatistic(request *GetInstanceSqlOptimizeStatisticRequest) (_result *GetInstanceSqlOptimizeStatisticResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetInstanceSqlOptimizeStatisticResponse{}
	_body, _err := client.GetInstanceSqlOptimizeStatisticWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the results of a task that terminates sessions.
//
// Description:
//
// - This operation is applicable only to ApsaraDB RDS for MySQL instances and PolarDB for MySQL clusters.
//
// - If you use an Alibaba Cloud SDK or a Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call operations of DAS, you must set the region ID to cn-shanghai.
//
// @param request - GetKillInstanceSessionTaskResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetKillInstanceSessionTaskResultResponse
func (client *Client) GetKillInstanceSessionTaskResultWithOptions(request *GetKillInstanceSessionTaskResultRequest, runtime *dara.RuntimeOptions) (_result *GetKillInstanceSessionTaskResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		query["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetKillInstanceSessionTaskResult"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetKillInstanceSessionTaskResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the results of a task that terminates sessions.
//
// Description:
//
// - This operation is applicable only to ApsaraDB RDS for MySQL instances and PolarDB for MySQL clusters.
//
// - If you use an Alibaba Cloud SDK or a Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call operations of DAS, you must set the region ID to cn-shanghai.
//
// @param request - GetKillInstanceSessionTaskResultRequest
//
// @return GetKillInstanceSessionTaskResultResponse
func (client *Client) GetKillInstanceSessionTaskResult(request *GetKillInstanceSessionTaskResultRequest) (_result *GetKillInstanceSessionTaskResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetKillInstanceSessionTaskResultResponse{}
	_body, _err := client.GetKillInstanceSessionTaskResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the current sessions of an ApsaraDB for MongoDB (MongoDB) instance.
//
// Description:
//
// - This operation is applicable only to MongoDB instances.
//
// - If you use an Alibaba Cloud SDK or Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call API operations of DAS, you must set the region to cn-shanghai.
//
// @param request - GetMongoDBCurrentOpRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMongoDBCurrentOpResponse
func (client *Client) GetMongoDBCurrentOpWithOptions(request *GetMongoDBCurrentOpRequest, runtime *dara.RuntimeOptions) (_result *GetMongoDBCurrentOpResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FilterDoc) {
		query["FilterDoc"] = request.FilterDoc
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		query["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.Role) {
		query["Role"] = request.Role
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMongoDBCurrentOp"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMongoDBCurrentOpResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the current sessions of an ApsaraDB for MongoDB (MongoDB) instance.
//
// Description:
//
// - This operation is applicable only to MongoDB instances.
//
// - If you use an Alibaba Cloud SDK or Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call API operations of DAS, you must set the region to cn-shanghai.
//
// @param request - GetMongoDBCurrentOpRequest
//
// @return GetMongoDBCurrentOpResponse
func (client *Client) GetMongoDBCurrentOp(request *GetMongoDBCurrentOpRequest) (_result *GetMongoDBCurrentOpResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetMongoDBCurrentOpResponse{}
	_body, _err := client.GetMongoDBCurrentOpWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Asynchronously queries the sessions of an instance and collects statistics on the sessions based on dimensions.
//
// Description:
//
// > GetMySQLAllSessionAsync is an asynchronous operation. After a request is sent, the system does not return complete results but returns a request ID. You need to use the request ID to initiate requests until the value of the **isFinish*	- field in the returned results is **true**, the complete results are returned. This indicates that to obtain complete data, you must call this operation at least twice.
//
// - This operation is applicable only to ApsaraDB RDS for MySQL instances, PolarDB for MySQL clusters, and PolarDB-X 2.0 instances.
//
// - If you use an Alibaba Cloud SDK or Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call operations of DAS, you must set the region ID to cn-shanghai.
//
// @param request - GetMySQLAllSessionAsyncRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetMySQLAllSessionAsyncResponse
func (client *Client) GetMySQLAllSessionAsyncWithOptions(request *GetMySQLAllSessionAsyncRequest, runtime *dara.RuntimeOptions) (_result *GetMySQLAllSessionAsyncResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		query["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.ResultId) {
		query["ResultId"] = request.ResultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetMySQLAllSessionAsync"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetMySQLAllSessionAsyncResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Asynchronously queries the sessions of an instance and collects statistics on the sessions based on dimensions.
//
// Description:
//
// > GetMySQLAllSessionAsync is an asynchronous operation. After a request is sent, the system does not return complete results but returns a request ID. You need to use the request ID to initiate requests until the value of the **isFinish*	- field in the returned results is **true**, the complete results are returned. This indicates that to obtain complete data, you must call this operation at least twice.
//
// - This operation is applicable only to ApsaraDB RDS for MySQL instances, PolarDB for MySQL clusters, and PolarDB-X 2.0 instances.
//
// - If you use an Alibaba Cloud SDK or Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call operations of DAS, you must set the region ID to cn-shanghai.
//
// @param request - GetMySQLAllSessionAsyncRequest
//
// @return GetMySQLAllSessionAsyncResponse
func (client *Client) GetMySQLAllSessionAsync(request *GetMySQLAllSessionAsyncRequest) (_result *GetMySQLAllSessionAsyncResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetMySQLAllSessionAsyncResponse{}
	_body, _err := client.GetMySQLAllSessionAsyncWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries access frequency statistics and hot data on partitions of a PolarDB-X 2.0 instance.
//
// Description:
//
// We recommend that you do not call this operation. The data is returned in a special format and is complex to parse. You can use the [heatmap](https://help.aliyun.com/document_detail/470302.html) feature of Database Autonomy Service (DAS) to query the data.
//
// @param request - GetPartitionsHeatmapRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetPartitionsHeatmapResponse
func (client *Client) GetPartitionsHeatmapWithOptions(request *GetPartitionsHeatmapRequest, runtime *dara.RuntimeOptions) (_result *GetPartitionsHeatmapResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConsoleContext) {
		query["ConsoleContext"] = request.ConsoleContext
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.TimeRange) {
		query["TimeRange"] = request.TimeRange
	}

	if !dara.IsNil(request.Type) {
		query["Type"] = request.Type
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetPartitionsHeatmap"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetPartitionsHeatmapResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries access frequency statistics and hot data on partitions of a PolarDB-X 2.0 instance.
//
// Description:
//
// We recommend that you do not call this operation. The data is returned in a special format and is complex to parse. You can use the [heatmap](https://help.aliyun.com/document_detail/470302.html) feature of Database Autonomy Service (DAS) to query the data.
//
// @param request - GetPartitionsHeatmapRequest
//
// @return GetPartitionsHeatmapResponse
func (client *Client) GetPartitionsHeatmap(request *GetPartitionsHeatmapRequest) (_result *GetPartitionsHeatmapResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetPartitionsHeatmapResponse{}
	_body, _err := client.GetPartitionsHeatmapWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the trend of a metric for the new version of the performance insight feature of a database instance.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
// - If you use an Alibaba Cloud SDK or a Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call operations of DAS, you must set the region ID to cn-shanghai.
//
// - An ApsaraDB RDS for MySQL instance or a PolarDB for MySQL cluster is connected to DAS.
//
// - The new version of the performance insight feature is enabled for the database instance. For more information, see [Performance insight (new version)](https://help.aliyun.com/document_detail/469117.html).
//
// @param request - GetPfsMetricTrendsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetPfsMetricTrendsResponse
func (client *Client) GetPfsMetricTrendsWithOptions(request *GetPfsMetricTrendsRequest, runtime *dara.RuntimeOptions) (_result *GetPfsMetricTrendsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.EndTime) {
		body["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceId) {
		body["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Metric) {
		body["Metric"] = request.Metric
	}

	if !dara.IsNil(request.NodeId) {
		body["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.StartTime) {
		body["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetPfsMetricTrends"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetPfsMetricTrendsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the trend of a metric for the new version of the performance insight feature of a database instance.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
// - If you use an Alibaba Cloud SDK or a Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call operations of DAS, you must set the region ID to cn-shanghai.
//
// - An ApsaraDB RDS for MySQL instance or a PolarDB for MySQL cluster is connected to DAS.
//
// - The new version of the performance insight feature is enabled for the database instance. For more information, see [Performance insight (new version)](https://help.aliyun.com/document_detail/469117.html).
//
// @param request - GetPfsMetricTrendsRequest
//
// @return GetPfsMetricTrendsResponse
func (client *Client) GetPfsMetricTrends(request *GetPfsMetricTrendsRequest) (_result *GetPfsMetricTrendsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetPfsMetricTrendsResponse{}
	_body, _err := client.GetPfsMetricTrendsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the SQL sample data for the Performance Insight (New Version) feature.
//
// Description:
//
// Before you call this operation, ensure that the following prerequisites are met:
//
// - When using the Alibaba Cloud SDK or the DAS SDK, use the latest version.
//
// - When using an SDK to call DAS, set the region to cn-shanghai.
//
// - The target database instance is an ApsaraDB RDS for MySQL instance or a PolarDB for MySQL cluster.
//
// - The Performance Insight (New Version) feature is enabled for the target database instance. For more information, see [Performance Insight (New Version)](https://help.aliyun.com/document_detail/469117.html).
//
// @param request - GetPfsSqlSampleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetPfsSqlSampleResponse
func (client *Client) GetPfsSqlSampleWithOptions(request *GetPfsSqlSampleRequest, runtime *dara.RuntimeOptions) (_result *GetPfsSqlSampleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.EndTime) {
		body["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceId) {
		body["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		body["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.SqlId) {
		body["SqlId"] = request.SqlId
	}

	if !dara.IsNil(request.StartTime) {
		body["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetPfsSqlSample"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetPfsSqlSampleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the SQL sample data for the Performance Insight (New Version) feature.
//
// Description:
//
// Before you call this operation, ensure that the following prerequisites are met:
//
// - When using the Alibaba Cloud SDK or the DAS SDK, use the latest version.
//
// - When using an SDK to call DAS, set the region to cn-shanghai.
//
// - The target database instance is an ApsaraDB RDS for MySQL instance or a PolarDB for MySQL cluster.
//
// - The Performance Insight (New Version) feature is enabled for the target database instance. For more information, see [Performance Insight (New Version)](https://help.aliyun.com/document_detail/469117.html).
//
// @param request - GetPfsSqlSampleRequest
//
// @return GetPfsSqlSampleResponse
func (client *Client) GetPfsSqlSample(request *GetPfsSqlSampleRequest) (_result *GetPfsSqlSampleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetPfsSqlSampleResponse{}
	_body, _err := client.GetPfsSqlSampleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the full request data aggregated by SQL ID in Performance Insight (New Version) for a database instance.
//
// Description:
//
// You must meet the following prerequisites to use this operation:
//
// - Use the latest version of the Alibaba Cloud SDK or DAS SDK.
//
// - When you use an SDK to call DAS, set the region to cn-shanghai.
//
// - The target database instance is an ApsaraDB RDS for MySQL instance or a PolarDB for MySQL cluster.
//
// - Performance Insight (New Version) is enabled for the target database instance. For more information, see [Performance Insight (New Version)](https://help.aliyun.com/document_detail/469117.html).
//
// @param request - GetPfsSqlSummariesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetPfsSqlSummariesResponse
func (client *Client) GetPfsSqlSummariesWithOptions(request *GetPfsSqlSummariesRequest, runtime *dara.RuntimeOptions) (_result *GetPfsSqlSummariesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Asc) {
		body["Asc"] = request.Asc
	}

	if !dara.IsNil(request.EndTime) {
		body["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.InstanceId) {
		body["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Keywords) {
		body["Keywords"] = request.Keywords
	}

	if !dara.IsNil(request.NodeId) {
		body["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.OrderBy) {
		body["OrderBy"] = request.OrderBy
	}

	if !dara.IsNil(request.PageNo) {
		body["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.SqlId) {
		body["SqlId"] = request.SqlId
	}

	if !dara.IsNil(request.StartTime) {
		body["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetPfsSqlSummaries"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetPfsSqlSummariesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the full request data aggregated by SQL ID in Performance Insight (New Version) for a database instance.
//
// Description:
//
// You must meet the following prerequisites to use this operation:
//
// - Use the latest version of the Alibaba Cloud SDK or DAS SDK.
//
// - When you use an SDK to call DAS, set the region to cn-shanghai.
//
// - The target database instance is an ApsaraDB RDS for MySQL instance or a PolarDB for MySQL cluster.
//
// - Performance Insight (New Version) is enabled for the target database instance. For more information, see [Performance Insight (New Version)](https://help.aliyun.com/document_detail/469117.html).
//
// @param request - GetPfsSqlSummariesRequest
//
// @return GetPfsSqlSummariesResponse
func (client *Client) GetPfsSqlSummaries(request *GetPfsSqlSummariesRequest) (_result *GetPfsSqlSummariesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetPfsSqlSummariesResponse{}
	_body, _err := client.GetPfsSqlSummariesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Returns SQL template statistics from query governance data.
//
// Description:
//
// - If you use an Alibaba Cloud SDK, make sure that the aliyun-sdk-core version is later than V2.1.8. We recommend that you use the latest version.
//
// - The version of your Database Autonomy Service (DAS) SDK must be V2.1.8 or later.
//
// - If you use an SDK to call API operations of DAS, you must set the region ID to cn-shanghai.
//
// - This operation supports the following database engines:
//
//   - ApsaraDB RDS for MySQL
//
//   - PolarDB for MySQL
//
//   - ApsaraDB RDS for PostgreSQL
//
// @param request - GetQueryOptimizeDataStatsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetQueryOptimizeDataStatsResponse
func (client *Client) GetQueryOptimizeDataStatsWithOptions(request *GetQueryOptimizeDataStatsRequest, runtime *dara.RuntimeOptions) (_result *GetQueryOptimizeDataStatsResponse, _err error) {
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
		Action:      dara.String("GetQueryOptimizeDataStats"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetQueryOptimizeDataStatsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Returns SQL template statistics from query governance data.
//
// Description:
//
// - If you use an Alibaba Cloud SDK, make sure that the aliyun-sdk-core version is later than V2.1.8. We recommend that you use the latest version.
//
// - The version of your Database Autonomy Service (DAS) SDK must be V2.1.8 or later.
//
// - If you use an SDK to call API operations of DAS, you must set the region ID to cn-shanghai.
//
// - This operation supports the following database engines:
//
//   - ApsaraDB RDS for MySQL
//
//   - PolarDB for MySQL
//
//   - ApsaraDB RDS for PostgreSQL
//
// @param request - GetQueryOptimizeDataStatsRequest
//
// @return GetQueryOptimizeDataStatsResponse
func (client *Client) GetQueryOptimizeDataStats(request *GetQueryOptimizeDataStatsRequest) (_result *GetQueryOptimizeDataStatsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetQueryOptimizeDataStatsResponse{}
	_body, _err := client.GetQueryOptimizeDataStatsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Invokes the GetQueryOptimizeDataTop operation to retrieve the data of Best-performing Instances and Worst-performing Instances for Query Governance.
//
// Description:
//
// - If you use the Alibaba Cloud SDK, make sure that the version of aliyun-sdk-core is later than 2.1.8. Use the latest version.
//
// - The version of the DAS SDK must be 2.1.8 or later.
//
// - When you use the SDK to call DAS, you must specify the region as cn-shanghai.
//
// - This operation is applicable to the following database engines:
//
//   - ApsaraDB RDS for MySQL
//
//   - PolarDB for MySQL
//
//   - ApsaraDB RDS for PostgreSQL
//
// @param request - GetQueryOptimizeDataTopRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetQueryOptimizeDataTopResponse
func (client *Client) GetQueryOptimizeDataTopWithOptions(request *GetQueryOptimizeDataTopRequest, runtime *dara.RuntimeOptions) (_result *GetQueryOptimizeDataTopResponse, _err error) {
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
		Action:      dara.String("GetQueryOptimizeDataTop"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetQueryOptimizeDataTopResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Invokes the GetQueryOptimizeDataTop operation to retrieve the data of Best-performing Instances and Worst-performing Instances for Query Governance.
//
// Description:
//
// - If you use the Alibaba Cloud SDK, make sure that the version of aliyun-sdk-core is later than 2.1.8. Use the latest version.
//
// - The version of the DAS SDK must be 2.1.8 or later.
//
// - When you use the SDK to call DAS, you must specify the region as cn-shanghai.
//
// - This operation is applicable to the following database engines:
//
//   - ApsaraDB RDS for MySQL
//
//   - PolarDB for MySQL
//
//   - ApsaraDB RDS for PostgreSQL
//
// @param request - GetQueryOptimizeDataTopRequest
//
// @return GetQueryOptimizeDataTopResponse
func (client *Client) GetQueryOptimizeDataTop(request *GetQueryOptimizeDataTopRequest) (_result *GetQueryOptimizeDataTopResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetQueryOptimizeDataTopResponse{}
	_body, _err := client.GetQueryOptimizeDataTopWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves query governance trend data.
//
// Description:
//
// - When using the Alibaba Cloud SDK, ensure that the version of aliyun-sdk-core is later than 2.1.8. Use the latest version.
//
// - The version of the DAS SDK must be 2.1.8 or later.
//
// - When you use the SDK to call DAS, set the region to cn-shanghai.
//
// - This operation is applicable to the following database engines:
//
//   - ApsaraDB RDS for MySQL
//
//   - PolarDB for MySQL
//
//   - ApsaraDB RDS for PostgreSQL
//
// @param request - GetQueryOptimizeDataTrendRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetQueryOptimizeDataTrendResponse
func (client *Client) GetQueryOptimizeDataTrendWithOptions(request *GetQueryOptimizeDataTrendRequest, runtime *dara.RuntimeOptions) (_result *GetQueryOptimizeDataTrendResponse, _err error) {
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
		Action:      dara.String("GetQueryOptimizeDataTrend"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetQueryOptimizeDataTrendResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves query governance trend data.
//
// Description:
//
// - When using the Alibaba Cloud SDK, ensure that the version of aliyun-sdk-core is later than 2.1.8. Use the latest version.
//
// - The version of the DAS SDK must be 2.1.8 or later.
//
// - When you use the SDK to call DAS, set the region to cn-shanghai.
//
// - This operation is applicable to the following database engines:
//
//   - ApsaraDB RDS for MySQL
//
//   - PolarDB for MySQL
//
//   - ApsaraDB RDS for PostgreSQL
//
// @param request - GetQueryOptimizeDataTrendRequest
//
// @return GetQueryOptimizeDataTrendResponse
func (client *Client) GetQueryOptimizeDataTrend(request *GetQueryOptimizeDataTrendRequest) (_result *GetQueryOptimizeDataTrendResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetQueryOptimizeDataTrendResponse{}
	_body, _err := client.GetQueryOptimizeDataTrendWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves sample data for failed executions.
//
// Description:
//
// - When you use the Alibaba Cloud SDK, ensure that the aliyun-sdk-core version is 2.1.8 or later. We recommend that you use the latest version.
//
// - The DAS SDK version must be 2.1.8 or later.
//
// - When you use the SDK to call DAS, you must specify the region as cn-shanghai.
//
// - This operation is applicable to the following database engines:
//
//   - ApsaraDB RDS for MySQL
//
//   - PolarDB for MySQL
//
//   - ApsaraDB RDS for PostgreSQL
//
// @param request - GetQueryOptimizeExecErrorSampleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetQueryOptimizeExecErrorSampleResponse
func (client *Client) GetQueryOptimizeExecErrorSampleWithOptions(request *GetQueryOptimizeExecErrorSampleRequest, runtime *dara.RuntimeOptions) (_result *GetQueryOptimizeExecErrorSampleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Engine) {
		query["Engine"] = request.Engine
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.SqlId) {
		query["SqlId"] = request.SqlId
	}

	if !dara.IsNil(request.Time) {
		query["Time"] = request.Time
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetQueryOptimizeExecErrorSample"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetQueryOptimizeExecErrorSampleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves sample data for failed executions.
//
// Description:
//
// - When you use the Alibaba Cloud SDK, ensure that the aliyun-sdk-core version is 2.1.8 or later. We recommend that you use the latest version.
//
// - The DAS SDK version must be 2.1.8 or later.
//
// - When you use the SDK to call DAS, you must specify the region as cn-shanghai.
//
// - This operation is applicable to the following database engines:
//
//   - ApsaraDB RDS for MySQL
//
//   - PolarDB for MySQL
//
//   - ApsaraDB RDS for PostgreSQL
//
// @param request - GetQueryOptimizeExecErrorSampleRequest
//
// @return GetQueryOptimizeExecErrorSampleResponse
func (client *Client) GetQueryOptimizeExecErrorSample(request *GetQueryOptimizeExecErrorSampleRequest) (_result *GetQueryOptimizeExecErrorSampleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetQueryOptimizeExecErrorSampleResponse{}
	_body, _err := client.GetQueryOptimizeExecErrorSampleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries SQL templates that failed to be executed.
//
// Description:
//
// - If you use Alibaba Cloud SDK or Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call API operations of DAS, you must set the region ID to cn-shanghai.
//
// - This operation supports the following database engines:
//
//   - ApsaraDB RDS for MySQL
//
//   - PolarDB for MySQL
//
//   - ApsaraDB RDS for PostgreSQL
//
// @param request - GetQueryOptimizeExecErrorStatsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetQueryOptimizeExecErrorStatsResponse
func (client *Client) GetQueryOptimizeExecErrorStatsWithOptions(request *GetQueryOptimizeExecErrorStatsRequest, runtime *dara.RuntimeOptions) (_result *GetQueryOptimizeExecErrorStatsResponse, _err error) {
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
		Action:      dara.String("GetQueryOptimizeExecErrorStats"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetQueryOptimizeExecErrorStatsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries SQL templates that failed to be executed.
//
// Description:
//
// - If you use Alibaba Cloud SDK or Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call API operations of DAS, you must set the region ID to cn-shanghai.
//
// - This operation supports the following database engines:
//
//   - ApsaraDB RDS for MySQL
//
//   - PolarDB for MySQL
//
//   - ApsaraDB RDS for PostgreSQL
//
// @param request - GetQueryOptimizeExecErrorStatsRequest
//
// @return GetQueryOptimizeExecErrorStatsResponse
func (client *Client) GetQueryOptimizeExecErrorStats(request *GetQueryOptimizeExecErrorStatsRequest) (_result *GetQueryOptimizeExecErrorStatsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetQueryOptimizeExecErrorStatsResponse{}
	_body, _err := client.GetQueryOptimizeExecErrorStatsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries a list of query optimization rules.
//
// Description:
//
// - When you use the Alibaba Cloud SDK, ensure that the version of aliyun-sdk-core is 2.1.8 or later. Use the latest version.
//
// - The version of the DAS SDK must be 2.1.8 or later.
//
// - When you use the SDK to call DAS, specify the region as cn-shanghai.
//
// - This operation is applicable to the following database engines:
//
//   - RDS MySQL
//
//   - PolarDB for MySQL
//
//   - RDS PostgreSQL
//
// @param request - GetQueryOptimizeRuleListRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetQueryOptimizeRuleListResponse
func (client *Client) GetQueryOptimizeRuleListWithOptions(request *GetQueryOptimizeRuleListRequest, runtime *dara.RuntimeOptions) (_result *GetQueryOptimizeRuleListResponse, _err error) {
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
		Action:      dara.String("GetQueryOptimizeRuleList"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetQueryOptimizeRuleListResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of query optimization rules.
//
// Description:
//
// - When you use the Alibaba Cloud SDK, ensure that the version of aliyun-sdk-core is 2.1.8 or later. Use the latest version.
//
// - The version of the DAS SDK must be 2.1.8 or later.
//
// - When you use the SDK to call DAS, specify the region as cn-shanghai.
//
// - This operation is applicable to the following database engines:
//
//   - RDS MySQL
//
//   - PolarDB for MySQL
//
//   - RDS PostgreSQL
//
// @param request - GetQueryOptimizeRuleListRequest
//
// @return GetQueryOptimizeRuleListResponse
func (client *Client) GetQueryOptimizeRuleList(request *GetQueryOptimizeRuleListRequest) (_result *GetQueryOptimizeRuleListResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetQueryOptimizeRuleListResponse{}
	_body, _err := client.GetQueryOptimizeRuleListWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the share URL for Query Governance.
//
// Description:
//
// - Use the latest version of the Alibaba Cloud or DAS SDK.
//
// - Specify cn-shanghai as the region when calling DAS by using the SDK.
//
// - This operation is applicable to the following database engines:
//
//   - RDS MySQL
//
//   - PolarDB for MySQL
//
//   - RDS PostgreSQL
//
// @param request - GetQueryOptimizeShareUrlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetQueryOptimizeShareUrlResponse
func (client *Client) GetQueryOptimizeShareUrlWithOptions(request *GetQueryOptimizeShareUrlRequest, runtime *dara.RuntimeOptions) (_result *GetQueryOptimizeShareUrlResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Asc) {
		query["Asc"] = request.Asc
	}

	if !dara.IsNil(request.DbNames) {
		query["DbNames"] = request.DbNames
	}

	if !dara.IsNil(request.Engine) {
		query["Engine"] = request.Engine
	}

	if !dara.IsNil(request.InstanceIds) {
		query["InstanceIds"] = request.InstanceIds
	}

	if !dara.IsNil(request.Keywords) {
		query["Keywords"] = request.Keywords
	}

	if !dara.IsNil(request.LogicalOperator) {
		query["LogicalOperator"] = request.LogicalOperator
	}

	if !dara.IsNil(request.OnlyOptimizedSql) {
		query["OnlyOptimizedSql"] = request.OnlyOptimizedSql
	}

	if !dara.IsNil(request.OrderBy) {
		query["OrderBy"] = request.OrderBy
	}

	if !dara.IsNil(request.PageNo) {
		query["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Region) {
		query["Region"] = request.Region
	}

	if !dara.IsNil(request.Rules) {
		query["Rules"] = request.Rules
	}

	if !dara.IsNil(request.SqlIds) {
		query["SqlIds"] = request.SqlIds
	}

	if !dara.IsNil(request.TagNames) {
		query["TagNames"] = request.TagNames
	}

	if !dara.IsNil(request.Time) {
		query["Time"] = request.Time
	}

	if !dara.IsNil(request.User) {
		query["User"] = request.User
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetQueryOptimizeShareUrl"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetQueryOptimizeShareUrlResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the share URL for Query Governance.
//
// Description:
//
// - Use the latest version of the Alibaba Cloud or DAS SDK.
//
// - Specify cn-shanghai as the region when calling DAS by using the SDK.
//
// - This operation is applicable to the following database engines:
//
//   - RDS MySQL
//
//   - PolarDB for MySQL
//
//   - RDS PostgreSQL
//
// @param request - GetQueryOptimizeShareUrlRequest
//
// @return GetQueryOptimizeShareUrlResponse
func (client *Client) GetQueryOptimizeShareUrl(request *GetQueryOptimizeShareUrlRequest) (_result *GetQueryOptimizeShareUrlResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetQueryOptimizeShareUrlResponse{}
	_body, _err := client.GetQueryOptimizeShareUrlWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves query governance suggestions.
//
// Description:
//
// - Use the latest version of the Alibaba Cloud SDK or DAS SDK.
//
// - When using an SDK to call DAS, set the region to cn-shanghai.
//
// - This operation applies to the following database engines:
//
//   - ApsaraDB RDS for MySQL
//
//   - PolarDB for MySQL
//
//   - ApsaraDB RDS for PostgreSQL
//
// @param request - GetQueryOptimizeSolutionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetQueryOptimizeSolutionResponse
func (client *Client) GetQueryOptimizeSolutionWithOptions(request *GetQueryOptimizeSolutionRequest, runtime *dara.RuntimeOptions) (_result *GetQueryOptimizeSolutionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Engine) {
		query["Engine"] = request.Engine
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RuleIds) {
		query["RuleIds"] = request.RuleIds
	}

	if !dara.IsNil(request.SqlId) {
		query["SqlId"] = request.SqlId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetQueryOptimizeSolution"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetQueryOptimizeSolutionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves query governance suggestions.
//
// Description:
//
// - Use the latest version of the Alibaba Cloud SDK or DAS SDK.
//
// - When using an SDK to call DAS, set the region to cn-shanghai.
//
// - This operation applies to the following database engines:
//
//   - ApsaraDB RDS for MySQL
//
//   - PolarDB for MySQL
//
//   - ApsaraDB RDS for PostgreSQL
//
// @param request - GetQueryOptimizeSolutionRequest
//
// @return GetQueryOptimizeSolutionResponse
func (client *Client) GetQueryOptimizeSolution(request *GetQueryOptimizeSolutionRequest) (_result *GetQueryOptimizeSolutionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetQueryOptimizeSolutionResponse{}
	_body, _err := client.GetQueryOptimizeSolutionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the tags of a specified SQL statement by calling the GetQueryOptimizeTag operation.
//
// Description:
//
// - When using the Alibaba Cloud or DAS SDK, use the latest version.
//
// - When calling DAS by using the SDK, set the region to cn-shanghai.
//
// - This operation supports the following database engines:
//
//   - RDS MySQL
//
//   - PolarDB for MySQL
//
//   - RDS PostgreSQL
//
// @param request - GetQueryOptimizeTagRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetQueryOptimizeTagResponse
func (client *Client) GetQueryOptimizeTagWithOptions(request *GetQueryOptimizeTagRequest, runtime *dara.RuntimeOptions) (_result *GetQueryOptimizeTagResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Engine) {
		query["Engine"] = request.Engine
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.SqlId) {
		query["SqlId"] = request.SqlId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetQueryOptimizeTag"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetQueryOptimizeTagResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the tags of a specified SQL statement by calling the GetQueryOptimizeTag operation.
//
// Description:
//
// - When using the Alibaba Cloud or DAS SDK, use the latest version.
//
// - When calling DAS by using the SDK, set the region to cn-shanghai.
//
// - This operation supports the following database engines:
//
//   - RDS MySQL
//
//   - PolarDB for MySQL
//
//   - RDS PostgreSQL
//
// @param request - GetQueryOptimizeTagRequest
//
// @return GetQueryOptimizeTagResponse
func (client *Client) GetQueryOptimizeTag(request *GetQueryOptimizeTagRequest) (_result *GetQueryOptimizeTagResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetQueryOptimizeTagResponse{}
	_body, _err := client.GetQueryOptimizeTagWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the current session on an ApsaraDB for Redis instance.
//
// Description:
//
// - This operation is applicable only to ApsaraDB for Redis instances.
//
// - If you use an SDK to call operations of Database Autonomy Service (DAS), you must set the region ID to cn-shanghai.
//
// > This operation cannot be used to query sessions generated in direct connection mode on ApsaraDB for Redis cluster instances.
//
// @param request - GetRedisAllSessionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetRedisAllSessionResponse
func (client *Client) GetRedisAllSessionWithOptions(request *GetRedisAllSessionRequest, runtime *dara.RuntimeOptions) (_result *GetRedisAllSessionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConsoleContext) {
		query["ConsoleContext"] = request.ConsoleContext
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetRedisAllSession"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetRedisAllSessionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the current session on an ApsaraDB for Redis instance.
//
// Description:
//
// - This operation is applicable only to ApsaraDB for Redis instances.
//
// - If you use an SDK to call operations of Database Autonomy Service (DAS), you must set the region ID to cn-shanghai.
//
// > This operation cannot be used to query sessions generated in direct connection mode on ApsaraDB for Redis cluster instances.
//
// @param request - GetRedisAllSessionRequest
//
// @return GetRedisAllSessionResponse
func (client *Client) GetRedisAllSession(request *GetRedisAllSessionRequest) (_result *GetRedisAllSessionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetRedisAllSessionResponse{}
	_body, _err := client.GetRedisAllSessionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries SQL diagnostics records by pages.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
// - If you use an SDK to call API operations of Database Autonomy Service (DAS), you must set the region ID to cn-shanghai.
//
// - This operation supports the following database engines:
//
//   - ApsaraDB RDS for MySQL
//
//   - ApsaraDB RDS for PostgreSQL
//
//   - ApsaraDB RDS for SQL Server
//
//   - PolarDB for MySQL
//
//   - PolarDB for PostgreSQL (Compatible with Oracle)
//
//   - ApsaraDB for MongoDB
//
// > The minor engine version of the Apsara RDS for PostgreSQL instance must be 20220130 or later. For more information about how to check and update the minor engine version of an ApsaraDB RDS for PostgreSQL instance, see [Update the minor engine version of an ApsaraDB RDS for PostgreSQL instance](https://help.aliyun.com/document_detail/146895.html).
//
// @param request - GetRequestDiagnosisPageRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetRequestDiagnosisPageResponse
func (client *Client) GetRequestDiagnosisPageWithOptions(request *GetRequestDiagnosisPageRequest, runtime *dara.RuntimeOptions) (_result *GetRequestDiagnosisPageResponse, _err error) {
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

	if !dara.IsNil(request.NodeId) {
		query["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.PageNo) {
		query["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.StartTime) {
		query["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetRequestDiagnosisPage"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetRequestDiagnosisPageResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries SQL diagnostics records by pages.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
// - If you use an SDK to call API operations of Database Autonomy Service (DAS), you must set the region ID to cn-shanghai.
//
// - This operation supports the following database engines:
//
//   - ApsaraDB RDS for MySQL
//
//   - ApsaraDB RDS for PostgreSQL
//
//   - ApsaraDB RDS for SQL Server
//
//   - PolarDB for MySQL
//
//   - PolarDB for PostgreSQL (Compatible with Oracle)
//
//   - ApsaraDB for MongoDB
//
// > The minor engine version of the Apsara RDS for PostgreSQL instance must be 20220130 or later. For more information about how to check and update the minor engine version of an ApsaraDB RDS for PostgreSQL instance, see [Update the minor engine version of an ApsaraDB RDS for PostgreSQL instance](https://help.aliyun.com/document_detail/146895.html).
//
// @param request - GetRequestDiagnosisPageRequest
//
// @return GetRequestDiagnosisPageResponse
func (client *Client) GetRequestDiagnosisPage(request *GetRequestDiagnosisPageRequest) (_result *GetRequestDiagnosisPageResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetRequestDiagnosisPageResponse{}
	_body, _err := client.GetRequestDiagnosisPageWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Call GetRequestDiagnosisResult to retrieve the SQL diagnosis results.
//
// Description:
//
// This API has the following prerequisites:
//
// - When you use an SDK to call the DAS service, you must set the region to cn-shanghai.
//
// - This API does not support querying diagnosis results for automatic SQL optimization.
//
// - This API supports the following database engines:
//
//   - RDS MySQL
//
//   - RDS PostgreSQL
//
//   - RDS SQL Server
//
//   - PolarDB for MySQL
//
//   - PolarDB for PostgreSQL (Oracle-Compatible)
//
//   - ApsaraDB for MongoDB
//
// > RDS PostgreSQL instances require minor kernel version 20220130 or later. To view and upgrade the minor kernel version, see [Upgrade the minor kernel version](https://help.aliyun.com/document_detail/146895.html).
//
// @param request - GetRequestDiagnosisResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetRequestDiagnosisResultResponse
func (client *Client) GetRequestDiagnosisResultWithOptions(request *GetRequestDiagnosisResultRequest, runtime *dara.RuntimeOptions) (_result *GetRequestDiagnosisResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.MessageId) {
		query["MessageId"] = request.MessageId
	}

	if !dara.IsNil(request.NodeId) {
		query["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.Source) {
		query["Source"] = request.Source
	}

	if !dara.IsNil(request.SqlId) {
		query["SqlId"] = request.SqlId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetRequestDiagnosisResult"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetRequestDiagnosisResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Call GetRequestDiagnosisResult to retrieve the SQL diagnosis results.
//
// Description:
//
// This API has the following prerequisites:
//
// - When you use an SDK to call the DAS service, you must set the region to cn-shanghai.
//
// - This API does not support querying diagnosis results for automatic SQL optimization.
//
// - This API supports the following database engines:
//
//   - RDS MySQL
//
//   - RDS PostgreSQL
//
//   - RDS SQL Server
//
//   - PolarDB for MySQL
//
//   - PolarDB for PostgreSQL (Oracle-Compatible)
//
//   - ApsaraDB for MongoDB
//
// > RDS PostgreSQL instances require minor kernel version 20220130 or later. To view and upgrade the minor kernel version, see [Upgrade the minor kernel version](https://help.aliyun.com/document_detail/146895.html).
//
// @param request - GetRequestDiagnosisResultRequest
//
// @return GetRequestDiagnosisResultResponse
func (client *Client) GetRequestDiagnosisResult(request *GetRequestDiagnosisResultRequest) (_result *GetRequestDiagnosisResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetRequestDiagnosisResultResponse{}
	_body, _err := client.GetRequestDiagnosisResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the throttling rules that are in effect.
//
// Description:
//
// This operation supports the following database engines:
//
// - ApsaraDB RDS for MySQL
//
// - PolarDB for MySQL
//
// @param request - GetRunningSqlConcurrencyControlRulesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetRunningSqlConcurrencyControlRulesResponse
func (client *Client) GetRunningSqlConcurrencyControlRulesWithOptions(request *GetRunningSqlConcurrencyControlRulesRequest, runtime *dara.RuntimeOptions) (_result *GetRunningSqlConcurrencyControlRulesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConsoleContext) {
		query["ConsoleContext"] = request.ConsoleContext
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PageNo) {
		query["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetRunningSqlConcurrencyControlRules"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetRunningSqlConcurrencyControlRulesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the throttling rules that are in effect.
//
// Description:
//
// This operation supports the following database engines:
//
// - ApsaraDB RDS for MySQL
//
// - PolarDB for MySQL
//
// @param request - GetRunningSqlConcurrencyControlRulesRequest
//
// @return GetRunningSqlConcurrencyControlRulesResponse
func (client *Client) GetRunningSqlConcurrencyControlRules(request *GetRunningSqlConcurrencyControlRulesRequest) (_result *GetRunningSqlConcurrencyControlRulesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetRunningSqlConcurrencyControlRulesResponse{}
	_body, _err := client.GetRunningSqlConcurrencyControlRulesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Generates a throttling keyword string based on an SQL statement.
//
// Description:
//
// This operation supports the following database engines:
//
// - ApsaraDB RDS for MySQL
//
// - PolarDB for MySQL
//
// @param request - GetSqlConcurrencyControlKeywordsFromSqlTextRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSqlConcurrencyControlKeywordsFromSqlTextResponse
func (client *Client) GetSqlConcurrencyControlKeywordsFromSqlTextWithOptions(request *GetSqlConcurrencyControlKeywordsFromSqlTextRequest, runtime *dara.RuntimeOptions) (_result *GetSqlConcurrencyControlKeywordsFromSqlTextResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConsoleContext) {
		query["ConsoleContext"] = request.ConsoleContext
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.SqlText) {
		query["SqlText"] = request.SqlText
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSqlConcurrencyControlKeywordsFromSqlText"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSqlConcurrencyControlKeywordsFromSqlTextResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Generates a throttling keyword string based on an SQL statement.
//
// Description:
//
// This operation supports the following database engines:
//
// - ApsaraDB RDS for MySQL
//
// - PolarDB for MySQL
//
// @param request - GetSqlConcurrencyControlKeywordsFromSqlTextRequest
//
// @return GetSqlConcurrencyControlKeywordsFromSqlTextResponse
func (client *Client) GetSqlConcurrencyControlKeywordsFromSqlText(request *GetSqlConcurrencyControlKeywordsFromSqlTextRequest) (_result *GetSqlConcurrencyControlKeywordsFromSqlTextResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSqlConcurrencyControlKeywordsFromSqlTextResponse{}
	_body, _err := client.GetSqlConcurrencyControlKeywordsFromSqlTextWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the throttling rules that are being executed or have been triggered.
//
// Description:
//
// This operation supports the following database engines:
//
// - ApsaraDB RDS for MySQL
//
// - PolarDB for MySQL
//
// @param request - GetSqlConcurrencyControlRulesHistoryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSqlConcurrencyControlRulesHistoryResponse
func (client *Client) GetSqlConcurrencyControlRulesHistoryWithOptions(request *GetSqlConcurrencyControlRulesHistoryRequest, runtime *dara.RuntimeOptions) (_result *GetSqlConcurrencyControlRulesHistoryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConsoleContext) {
		query["ConsoleContext"] = request.ConsoleContext
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PageNo) {
		query["PageNo"] = request.PageNo
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSqlConcurrencyControlRulesHistory"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSqlConcurrencyControlRulesHistoryResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the throttling rules that are being executed or have been triggered.
//
// Description:
//
// This operation supports the following database engines:
//
// - ApsaraDB RDS for MySQL
//
// - PolarDB for MySQL
//
// @param request - GetSqlConcurrencyControlRulesHistoryRequest
//
// @return GetSqlConcurrencyControlRulesHistoryResponse
func (client *Client) GetSqlConcurrencyControlRulesHistory(request *GetSqlConcurrencyControlRulesHistoryRequest) (_result *GetSqlConcurrencyControlRulesHistoryResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSqlConcurrencyControlRulesHistoryResponse{}
	_body, _err := client.GetSqlConcurrencyControlRulesHistoryWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the diagnostic suggestions generated by the DAS automatic SQL optimization feature.
//
// Description:
//
// The SQL diagnostics feature provides instance diagnosis suggestions. You can use the suggestions to optimize instance indexes. For details, see [Automatic SQL optimization](https://help.aliyun.com/document_detail/167895.html).
//
// > You can invoke this operation only to query diagnostic suggestions generated by the DAS automatic SQL optimization feature.
//
// Before you begin:
//
// - The database DPI engine is RDS MySQL or PolarDB for MySQL.
//
// - If you use the China site (aliyun.com) or DAS SDK, use the latest version.
//
// - When you invoke DAS by using the SDK, set the region to cn-shanghai.
//
// @param request - GetSqlOptimizeAdviceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetSqlOptimizeAdviceResponse
func (client *Client) GetSqlOptimizeAdviceWithOptions(request *GetSqlOptimizeAdviceRequest, runtime *dara.RuntimeOptions) (_result *GetSqlOptimizeAdviceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConsoleContext) {
		query["ConsoleContext"] = request.ConsoleContext
	}

	if !dara.IsNil(request.EndDt) {
		query["EndDt"] = request.EndDt
	}

	if !dara.IsNil(request.Engine) {
		query["Engine"] = request.Engine
	}

	if !dara.IsNil(request.InstanceIds) {
		query["InstanceIds"] = request.InstanceIds
	}

	if !dara.IsNil(request.Region) {
		query["Region"] = request.Region
	}

	if !dara.IsNil(request.StartDt) {
		query["StartDt"] = request.StartDt
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetSqlOptimizeAdvice"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetSqlOptimizeAdviceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the diagnostic suggestions generated by the DAS automatic SQL optimization feature.
//
// Description:
//
// The SQL diagnostics feature provides instance diagnosis suggestions. You can use the suggestions to optimize instance indexes. For details, see [Automatic SQL optimization](https://help.aliyun.com/document_detail/167895.html).
//
// > You can invoke this operation only to query diagnostic suggestions generated by the DAS automatic SQL optimization feature.
//
// Before you begin:
//
// - The database DPI engine is RDS MySQL or PolarDB for MySQL.
//
// - If you use the China site (aliyun.com) or DAS SDK, use the latest version.
//
// - When you invoke DAS by using the SDK, set the region to cn-shanghai.
//
// @param request - GetSqlOptimizeAdviceRequest
//
// @return GetSqlOptimizeAdviceResponse
func (client *Client) GetSqlOptimizeAdvice(request *GetSqlOptimizeAdviceRequest) (_result *GetSqlOptimizeAdviceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetSqlOptimizeAdviceResponse{}
	_body, _err := client.GetSqlOptimizeAdviceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the status and results of a storage analysis task.
//
// Description:
//
// > The physical file size indicates the actual size of an obtained file. Only specific deployment modes of database instances support the display of physical file sizes. The statistics on tables are obtained from `information_schema.tables`. Statistics in MySQL are not updated in real time. Therefore, the statistics may be different from the physical file sizes. If you want to obtain the latest data, you can execute the `ANALYZE TABLE` statement on the relevant tables during off-peak hours.
//
// - This operation is applicable only to ApsaraDB RDS for MySQL instances, PolarDB for MySQL clusters, and ApsaraDB for MongoDB instances.
//
// - For ApsaraDB RDS for MySQL instances and PolarDB for MySQL clusters, this operation works the same as the storage analysis feature of the previous version. Tasks generated by this operation cannot be viewed on the Storage Analysis page of the new version in the Database Autonomy Service (DAS) console. If you want to view the tasks and results, call the related API operation to obtain data and save data to your computer.
//
// - If you use an Alibaba Cloud SDK or DAS SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call operations of DAS, you must set the region ID to cn-shanghai.
//
// @param request - GetStorageAnalysisResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetStorageAnalysisResultResponse
func (client *Client) GetStorageAnalysisResultWithOptions(request *GetStorageAnalysisResultRequest, runtime *dara.RuntimeOptions) (_result *GetStorageAnalysisResultResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.NodeId) {
		query["NodeId"] = request.NodeId
	}

	if !dara.IsNil(request.TaskId) {
		query["TaskId"] = request.TaskId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetStorageAnalysisResult"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetStorageAnalysisResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the status and results of a storage analysis task.
//
// Description:
//
// > The physical file size indicates the actual size of an obtained file. Only specific deployment modes of database instances support the display of physical file sizes. The statistics on tables are obtained from `information_schema.tables`. Statistics in MySQL are not updated in real time. Therefore, the statistics may be different from the physical file sizes. If you want to obtain the latest data, you can execute the `ANALYZE TABLE` statement on the relevant tables during off-peak hours.
//
// - This operation is applicable only to ApsaraDB RDS for MySQL instances, PolarDB for MySQL clusters, and ApsaraDB for MongoDB instances.
//
// - For ApsaraDB RDS for MySQL instances and PolarDB for MySQL clusters, this operation works the same as the storage analysis feature of the previous version. Tasks generated by this operation cannot be viewed on the Storage Analysis page of the new version in the Database Autonomy Service (DAS) console. If you want to view the tasks and results, call the related API operation to obtain data and save data to your computer.
//
// - If you use an Alibaba Cloud SDK or DAS SDK to call this operation, we recommend that you use the latest version of the SDK.
//
// - If you use an SDK to call operations of DAS, you must set the region ID to cn-shanghai.
//
// @param request - GetStorageAnalysisResultRequest
//
// @return GetStorageAnalysisResultResponse
func (client *Client) GetStorageAnalysisResult(request *GetStorageAnalysisResultRequest) (_result *GetStorageAnalysisResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetStorageAnalysisResultResponse{}
	_body, _err := client.GetStorageAnalysisResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Invokes the ApsaraDB Agent large language model (LLM) API to perform knowledge Q&A and performance diagnostics.
//
// @param request - GetYaoChiAgentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetYaoChiAgentResponse
func (client *Client) GetYaoChiAgentWithSSE(request *GetYaoChiAgentRequest, runtime *dara.RuntimeOptions, _yield chan *GetYaoChiAgentResponse, _yieldErr chan error) {
	defer close(_yield)
	client.getYaoChiAgentWithSSE_opYieldFunc(_yield, _yieldErr, request, runtime)
	return
}

// Summary:
//
// Invokes the ApsaraDB Agent large language model (LLM) API to perform knowledge Q&A and performance diagnostics.
//
// @param request - GetYaoChiAgentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetYaoChiAgentResponse
func (client *Client) GetYaoChiAgentWithOptions(request *GetYaoChiAgentRequest, runtime *dara.RuntimeOptions) (_result *GetYaoChiAgentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ExtraInfo) {
		query["ExtraInfo"] = request.ExtraInfo
	}

	if !dara.IsNil(request.ImageKeys) {
		query["ImageKeys"] = request.ImageKeys
	}

	if !dara.IsNil(request.LastEventId) {
		query["LastEventId"] = request.LastEventId
	}

	if !dara.IsNil(request.Messages) {
		query["Messages"] = request.Messages
	}

	if !dara.IsNil(request.Protocol) {
		query["Protocol"] = request.Protocol
	}

	if !dara.IsNil(request.Query) {
		query["Query"] = request.Query
	}

	if !dara.IsNil(request.Resume) {
		query["Resume"] = request.Resume
	}

	if !dara.IsNil(request.SessionId) {
		query["SessionId"] = request.SessionId
	}

	if !dara.IsNil(request.Source) {
		query["Source"] = request.Source
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetYaoChiAgent"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetYaoChiAgentResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Invokes the ApsaraDB Agent large language model (LLM) API to perform knowledge Q&A and performance diagnostics.
//
// @param request - GetYaoChiAgentRequest
//
// @return GetYaoChiAgentResponse
func (client *Client) GetYaoChiAgent(request *GetYaoChiAgentRequest) (_result *GetYaoChiAgentResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetYaoChiAgentResponse{}
	_body, _err := client.GetYaoChiAgentWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Calls the KillInstanceAllSession operation to terminate all sessions on a specified instance.
//
// Description:
//
// - This operation is applicable only to the Redis engine.
//
// - When using the Alibaba Cloud SDK, ensure that the version of aliyun-sdk-core is later than 4.3.3. Use the latest version.
//
// - The version of the DAS SDK must be 1.0.2 or later.
//
// - When calling DAS by using the SDK, set the region to cn-shanghai.
//
// @param request - KillInstanceAllSessionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return KillInstanceAllSessionResponse
func (client *Client) KillInstanceAllSessionWithOptions(request *KillInstanceAllSessionRequest, runtime *dara.RuntimeOptions) (_result *KillInstanceAllSessionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConsoleContext) {
		query["ConsoleContext"] = request.ConsoleContext
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("KillInstanceAllSession"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &KillInstanceAllSessionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Calls the KillInstanceAllSession operation to terminate all sessions on a specified instance.
//
// Description:
//
// - This operation is applicable only to the Redis engine.
//
// - When using the Alibaba Cloud SDK, ensure that the version of aliyun-sdk-core is later than 4.3.3. Use the latest version.
//
// - The version of the DAS SDK must be 1.0.2 or later.
//
// - When calling DAS by using the SDK, set the region to cn-shanghai.
//
// @param request - KillInstanceAllSessionRequest
//
// @return KillInstanceAllSessionResponse
func (client *Client) KillInstanceAllSession(request *KillInstanceAllSessionRequest) (_result *KillInstanceAllSessionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &KillInstanceAllSessionResponse{}
	_body, _err := client.KillInstanceAllSessionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Invokes the ModifyAutoScalingConfig operation to modify the elastic scaling feature configuration of an instance.
//
// Description:
//
// <props="china">This API operation allows you to modify the **specification elastic scaling*	- feature, **automatic storage scaling*	- feature, **bandwidth elastic scaling*	- feature, **shard elastic scaling*	- feature, and **resource elastic scaling*	- feature of a database instance:
//
// <props="intl">This API operation allows you to modify the **specification elastic scaling*	- feature, **automatic storage scaling*	- feature, **bandwidth elastic scaling*	- feature, and **resource elastic scaling*	- feature of a database instance:
//
// <props="china">
//
// - The **specification elastic scaling*	- feature is supported for the following database instances:
//
//   - PolarDB for MySQL Cluster Edition. For feature introduction and billing information, see [automatic performance extension](https://help.aliyun.com/document_detail/169686.html).
//
//   - ApsaraDB RDS for MySQL high availability series cloud disk edition. For feature introduction and billing information, see [automatic performance extension](https://help.aliyun.com/document_detail/169686.html).
//
//   - Tair (Redis OSS-compatible) open-source Cloud-native Edition (formerly cloud disk edition). For feature introduction and billing information, see [Enable automatic scaling](https://help.aliyun.com/document_detail/208236.html).
//
// - The **automatic storage scaling*	- feature is supported for the following database instances:
//
//   - ApsaraDB RDS for MySQL high availability series cloud disk instance. For feature introduction and billing information, see [automatic space expansion](https://help.aliyun.com/document_detail/173345.html).
//
// - The **bandwidth elastic scaling*	- feature is supported for the following database instances:
//
//   - Tair (Redis OSS-compatible) Classic Edition (formerly local disk edition) instances. For feature introduction and billing information, see [automatic bandwidth adjustment](https://help.aliyun.com/document_detail/216312.html).
//
// - The **shard elastic scaling*	- feature is supported for the following database instances:
//
//   - Tair (Redis OSS-compatible) open-source Cloud-native Edition (formerly cloud disk edition) instances in the cluster architecture. For feature introduction and billing information, see [automatic shard addition](https://help.aliyun.com/document_detail/358868.html).
//
// - The **resource elastic scaling*	- feature is supported for the following database instances:
//
//   - ApsaraDB RDS for MySQL high availability series local disk edition (general-purpose) and RDS Enterprise Edition (general-purpose). For feature introduction and billing information, see [automatic performance extension](https://help.aliyun.com/document_detail/169686.html).
//
// - Use the latest version of the Alibaba Cloud or DAS SDK.
//
// - When you use the SDK to call DAS, set the region to cn-shanghai.
//
// <props="intl">
//
// - The **specification elastic scaling*	- feature is supported for the following database instances:
//
//   - PolarDB for MySQL Cluster Edition. For feature introduction and billing information, see [automatic performance extension](https://help.aliyun.com/document_detail/169686.html).
//
//   - ApsaraDB RDS for MySQL high availability series cloud disk edition. For feature introduction and billing information, see [automatic performance extension](https://help.aliyun.com/document_detail/169686.html).
//
// - The **automatic storage scaling*	- feature is supported for the following database instances:
//
//   - ApsaraDB RDS for MySQL high availability series cloud disk instance. For feature introduction and billing information, see [automatic space expansion](https://help.aliyun.com/document_detail/173345.html).
//
// - The **bandwidth elastic scaling*	- feature is supported for the following database instances:
//
//   - Tair (Redis OSS-compatible) Classic Edition (formerly local disk edition) instances. For feature introduction and billing information, see [automatic bandwidth adjustment](https://help.aliyun.com/document_detail/216312.html).
//
// - The **resource elastic scaling*	- feature is supported for the following database instances:
//
//   - RDS Enterprise Edition (general-purpose). For feature introduction and billing information, see [automatic performance extension](https://help.aliyun.com/document_detail/169686.html).
//
// - Use the latest version of the Alibaba Cloud or DAS SDK.
//
// - When you use the SDK to call DAS, set the region to cn-shanghai.
//
// @param request - ModifyAutoScalingConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyAutoScalingConfigResponse
func (client *Client) ModifyAutoScalingConfigWithOptions(request *ModifyAutoScalingConfigRequest, runtime *dara.RuntimeOptions) (_result *ModifyAutoScalingConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Bandwidth) {
		query["Bandwidth"] = request.Bandwidth
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Resource) {
		query["Resource"] = request.Resource
	}

	if !dara.IsNil(request.Shard) {
		query["Shard"] = request.Shard
	}

	if !dara.IsNil(request.Spec) {
		query["Spec"] = request.Spec
	}

	if !dara.IsNil(request.Storage) {
		query["Storage"] = request.Storage
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyAutoScalingConfig"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyAutoScalingConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Invokes the ModifyAutoScalingConfig operation to modify the elastic scaling feature configuration of an instance.
//
// Description:
//
// <props="china">This API operation allows you to modify the **specification elastic scaling*	- feature, **automatic storage scaling*	- feature, **bandwidth elastic scaling*	- feature, **shard elastic scaling*	- feature, and **resource elastic scaling*	- feature of a database instance:
//
// <props="intl">This API operation allows you to modify the **specification elastic scaling*	- feature, **automatic storage scaling*	- feature, **bandwidth elastic scaling*	- feature, and **resource elastic scaling*	- feature of a database instance:
//
// <props="china">
//
// - The **specification elastic scaling*	- feature is supported for the following database instances:
//
//   - PolarDB for MySQL Cluster Edition. For feature introduction and billing information, see [automatic performance extension](https://help.aliyun.com/document_detail/169686.html).
//
//   - ApsaraDB RDS for MySQL high availability series cloud disk edition. For feature introduction and billing information, see [automatic performance extension](https://help.aliyun.com/document_detail/169686.html).
//
//   - Tair (Redis OSS-compatible) open-source Cloud-native Edition (formerly cloud disk edition). For feature introduction and billing information, see [Enable automatic scaling](https://help.aliyun.com/document_detail/208236.html).
//
// - The **automatic storage scaling*	- feature is supported for the following database instances:
//
//   - ApsaraDB RDS for MySQL high availability series cloud disk instance. For feature introduction and billing information, see [automatic space expansion](https://help.aliyun.com/document_detail/173345.html).
//
// - The **bandwidth elastic scaling*	- feature is supported for the following database instances:
//
//   - Tair (Redis OSS-compatible) Classic Edition (formerly local disk edition) instances. For feature introduction and billing information, see [automatic bandwidth adjustment](https://help.aliyun.com/document_detail/216312.html).
//
// - The **shard elastic scaling*	- feature is supported for the following database instances:
//
//   - Tair (Redis OSS-compatible) open-source Cloud-native Edition (formerly cloud disk edition) instances in the cluster architecture. For feature introduction and billing information, see [automatic shard addition](https://help.aliyun.com/document_detail/358868.html).
//
// - The **resource elastic scaling*	- feature is supported for the following database instances:
//
//   - ApsaraDB RDS for MySQL high availability series local disk edition (general-purpose) and RDS Enterprise Edition (general-purpose). For feature introduction and billing information, see [automatic performance extension](https://help.aliyun.com/document_detail/169686.html).
//
// - Use the latest version of the Alibaba Cloud or DAS SDK.
//
// - When you use the SDK to call DAS, set the region to cn-shanghai.
//
// <props="intl">
//
// - The **specification elastic scaling*	- feature is supported for the following database instances:
//
//   - PolarDB for MySQL Cluster Edition. For feature introduction and billing information, see [automatic performance extension](https://help.aliyun.com/document_detail/169686.html).
//
//   - ApsaraDB RDS for MySQL high availability series cloud disk edition. For feature introduction and billing information, see [automatic performance extension](https://help.aliyun.com/document_detail/169686.html).
//
// - The **automatic storage scaling*	- feature is supported for the following database instances:
//
//   - ApsaraDB RDS for MySQL high availability series cloud disk instance. For feature introduction and billing information, see [automatic space expansion](https://help.aliyun.com/document_detail/173345.html).
//
// - The **bandwidth elastic scaling*	- feature is supported for the following database instances:
//
//   - Tair (Redis OSS-compatible) Classic Edition (formerly local disk edition) instances. For feature introduction and billing information, see [automatic bandwidth adjustment](https://help.aliyun.com/document_detail/216312.html).
//
// - The **resource elastic scaling*	- feature is supported for the following database instances:
//
//   - RDS Enterprise Edition (general-purpose). For feature introduction and billing information, see [automatic performance extension](https://help.aliyun.com/document_detail/169686.html).
//
// - Use the latest version of the Alibaba Cloud or DAS SDK.
//
// - When you use the SDK to call DAS, set the region to cn-shanghai.
//
// @param request - ModifyAutoScalingConfigRequest
//
// @return ModifyAutoScalingConfigResponse
func (client *Client) ModifyAutoScalingConfig(request *ModifyAutoScalingConfigRequest) (_result *ModifyAutoScalingConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyAutoScalingConfigResponse{}
	_body, _err := client.ModifyAutoScalingConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the configuration items of Alibaba Cloud Managed Services.
//
// Description:
//
// To use this API operation, you must meet the following prerequisites:
//
// - Use the latest version of the Alibaba Cloud SDK or DAS SDK.
//
// - When you use an SDK to call DAS, you must set the region to cn-shanghai.
//
// - By default, this API operation enables the latest supported version. For the databases and regions supported by each edition of DAS Enterprise Edition, see [DAS editions and supported features](https://help.aliyun.com/document_detail/156204.html).
//
// @param request - ModifyDasOpsConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyDasOpsConfigResponse
func (client *Client) ModifyDasOpsConfigWithOptions(request *ModifyDasOpsConfigRequest, runtime *dara.RuntimeOptions) (_result *ModifyDasOpsConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Filters) {
		query["Filters"] = request.Filters
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Enable) {
		body["Enable"] = request.Enable
	}

	if !dara.IsNil(request.InstanceId) {
		body["InstanceId"] = request.InstanceId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyDasOpsConfig"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyDasOpsConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the configuration items of Alibaba Cloud Managed Services.
//
// Description:
//
// To use this API operation, you must meet the following prerequisites:
//
// - Use the latest version of the Alibaba Cloud SDK or DAS SDK.
//
// - When you use an SDK to call DAS, you must set the region to cn-shanghai.
//
// - By default, this API operation enables the latest supported version. For the databases and regions supported by each edition of DAS Enterprise Edition, see [DAS editions and supported features](https://help.aliyun.com/document_detail/156204.html).
//
// @param request - ModifyDasOpsConfigRequest
//
// @return ModifyDasOpsConfigResponse
func (client *Client) ModifyDasOpsConfig(request *ModifyDasOpsConfigRequest) (_result *ModifyDasOpsConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyDasOpsConfigResponse{}
	_body, _err := client.ModifyDasOpsConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the audit forwarding configuration.
//
// Description:
//
// To use this operation, you must meet the following prerequisites:
//
// - Use the latest version of the Alibaba Cloud SDK or DAS SDK.
//
// - When you use an SDK to call DAS, you must set the region to cn-shanghai.
//
// - Calling this operation enables the latest supported version by default. For the databases and regions supported by each edition of DAS Enterprise Edition, see [DAS editions and supported features](https://help.aliyun.com/document_detail/156204.html).
//
// @param request - ModifyForwardSqlLogConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifyForwardSqlLogConfigResponse
func (client *Client) ModifyForwardSqlLogConfigWithOptions(request *ModifyForwardSqlLogConfigRequest, runtime *dara.RuntimeOptions) (_result *ModifyForwardSqlLogConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Enable) {
		body["Enable"] = request.Enable
	}

	if !dara.IsNil(request.InstanceId) {
		body["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Service) {
		body["Service"] = request.Service
	}

	if !dara.IsNil(request.Source) {
		body["Source"] = request.Source
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifyForwardSqlLogConfig"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifyForwardSqlLogConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the audit forwarding configuration.
//
// Description:
//
// To use this operation, you must meet the following prerequisites:
//
// - Use the latest version of the Alibaba Cloud SDK or DAS SDK.
//
// - When you use an SDK to call DAS, you must set the region to cn-shanghai.
//
// - Calling this operation enables the latest supported version by default. For the databases and regions supported by each edition of DAS Enterprise Edition, see [DAS editions and supported features](https://help.aliyun.com/document_detail/156204.html).
//
// @param request - ModifyForwardSqlLogConfigRequest
//
// @return ModifyForwardSqlLogConfigResponse
func (client *Client) ModifyForwardSqlLogConfig(request *ModifyForwardSqlLogConfigRequest) (_result *ModifyForwardSqlLogConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifyForwardSqlLogConfigResponse{}
	_body, _err := client.ModifyForwardSqlLogConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies a cross-product whitelist template.
//
// Description:
//
// Before you call this operation, note the following:
//
// - Use the latest version of the Alibaba Cloud SDK or DAS SDK.
//
// - When you use an SDK to call the DAS service, specify the cn-shanghai region.
//
// - This operation uses the latest supported version by default. For more information about the databases and regions that are supported by different versions of DAS Enterprise Edition, see [DAS editions and supported features](https://help.aliyun.com/document_detail/156204.html).
//
// @param request - ModifySecurityIPGroupRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifySecurityIPGroupResponse
func (client *Client) ModifySecurityIPGroupWithOptions(request *ModifySecurityIPGroupRequest, runtime *dara.RuntimeOptions) (_result *ModifySecurityIPGroupResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GIpList) {
		query["GIpList"] = request.GIpList
	}

	if !dara.IsNil(request.GlobalIgName) {
		query["GlobalIgName"] = request.GlobalIgName
	}

	if !dara.IsNil(request.GlobalSecurityGroupId) {
		query["GlobalSecurityGroupId"] = request.GlobalSecurityGroupId
	}

	if !dara.IsNil(request.RegionName) {
		query["RegionName"] = request.RegionName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifySecurityIPGroup"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifySecurityIPGroupResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies a cross-product whitelist template.
//
// Description:
//
// Before you call this operation, note the following:
//
// - Use the latest version of the Alibaba Cloud SDK or DAS SDK.
//
// - When you use an SDK to call the DAS service, specify the cn-shanghai region.
//
// - This operation uses the latest supported version by default. For more information about the databases and regions that are supported by different versions of DAS Enterprise Edition, see [DAS editions and supported features](https://help.aliyun.com/document_detail/156204.html).
//
// @param request - ModifySecurityIPGroupRequest
//
// @return ModifySecurityIPGroupResponse
func (client *Client) ModifySecurityIPGroup(request *ModifySecurityIPGroupRequest) (_result *ModifySecurityIPGroupResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifySecurityIPGroupResponse{}
	_body, _err := client.ModifySecurityIPGroupWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Attaches or detaches a cross-engine whitelist template to or from a user.
//
// Description:
//
// - When using the Alibaba Cloud or DAS SDK, use the latest version.
//
// - When calling DAS by using the SDK, set the region to cn-shanghai.
//
// - For information about the supported database instances, see the [feature overview](https://help.aliyun.com/document_detail/92561.html) of SQL Explorer.
//
// - SQL Explorer (original version) must be enabled for the target database instance. For more information, see [Enable SQL Explorer and Audit](https://help.aliyun.com/document_detail/92561.html).
//
// @param request - ModifySecurityIPGroupRelationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifySecurityIPGroupRelationResponse
func (client *Client) ModifySecurityIPGroupRelationWithOptions(request *ModifySecurityIPGroupRelationRequest, runtime *dara.RuntimeOptions) (_result *ModifySecurityIPGroupRelationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.GlobalSecurityGroupId) {
		query["GlobalSecurityGroupId"] = request.GlobalSecurityGroupId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RegionName) {
		query["RegionName"] = request.RegionName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifySecurityIPGroupRelation"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifySecurityIPGroupRelationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Attaches or detaches a cross-engine whitelist template to or from a user.
//
// Description:
//
// - When using the Alibaba Cloud or DAS SDK, use the latest version.
//
// - When calling DAS by using the SDK, set the region to cn-shanghai.
//
// - For information about the supported database instances, see the [feature overview](https://help.aliyun.com/document_detail/92561.html) of SQL Explorer.
//
// - SQL Explorer (original version) must be enabled for the target database instance. For more information, see [Enable SQL Explorer and Audit](https://help.aliyun.com/document_detail/92561.html).
//
// @param request - ModifySecurityIPGroupRelationRequest
//
// @return ModifySecurityIPGroupRelationResponse
func (client *Client) ModifySecurityIPGroupRelation(request *ModifySecurityIPGroupRelationRequest) (_result *ModifySecurityIPGroupRelationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifySecurityIPGroupRelationResponse{}
	_body, _err := client.ModifySecurityIPGroupRelationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables or configures DAS Enterprise Edition for a database instance.
//
// Description:
//
// To use this operation, the following prerequisites must be met:
//
// - Use the latest version of the Alibaba Cloud or DAS SDK.
//
// - When calling the DAS service by using the SDK, set the region to cn-shanghai.
//
// - By default, this operation enables the latest supported version. For the databases and regions supported by each DAS Enterprise Edition version, see [DAS editions and supported features](https://help.aliyun.com/document_detail/156204.html).
//
// @param request - ModifySqlLogConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ModifySqlLogConfigResponse
func (client *Client) ModifySqlLogConfigWithOptions(request *ModifySqlLogConfigRequest, runtime *dara.RuntimeOptions) (_result *ModifySqlLogConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EnableAudit) {
		query["EnableAudit"] = request.EnableAudit
	}

	if !dara.IsNil(request.Filters) {
		query["Filters"] = request.Filters
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Enable) {
		body["Enable"] = request.Enable
	}

	if !dara.IsNil(request.HotRetention) {
		body["HotRetention"] = request.HotRetention
	}

	if !dara.IsNil(request.InstanceId) {
		body["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.RequestEnable) {
		body["RequestEnable"] = request.RequestEnable
	}

	if !dara.IsNil(request.Retention) {
		body["Retention"] = request.Retention
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ModifySqlLogConfig"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ModifySqlLogConfigResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables or configures DAS Enterprise Edition for a database instance.
//
// Description:
//
// To use this operation, the following prerequisites must be met:
//
// - Use the latest version of the Alibaba Cloud or DAS SDK.
//
// - When calling the DAS service by using the SDK, set the region to cn-shanghai.
//
// - By default, this operation enables the latest supported version. For the databases and regions supported by each DAS Enterprise Edition version, see [DAS editions and supported features](https://help.aliyun.com/document_detail/156204.html).
//
// @param request - ModifySqlLogConfigRequest
//
// @return ModifySqlLogConfigResponse
func (client *Client) ModifySqlLogConfig(request *ModifySqlLogConfigRequest) (_result *ModifySqlLogConfigResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ModifySqlLogConfigResponse{}
	_body, _err := client.ModifySqlLogConfigWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Calls the RunCloudBenchTask operation to execute a stress testing task.
//
// Description:
//
// Database Autonomy Service (DAS) provides the intelligent stress testing feature. This feature helps you determine whether your instance type needs to be scaled out to handle peak service traffic. For more information, see [Intelligent stress testing](https://help.aliyun.com/document_detail/155068.html).
//
// @param request - RunCloudBenchTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RunCloudBenchTaskResponse
func (client *Client) RunCloudBenchTaskWithOptions(request *RunCloudBenchTaskRequest, runtime *dara.RuntimeOptions) (_result *RunCloudBenchTaskResponse, _err error) {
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
		Action:      dara.String("RunCloudBenchTask"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RunCloudBenchTaskResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Calls the RunCloudBenchTask operation to execute a stress testing task.
//
// Description:
//
// Database Autonomy Service (DAS) provides the intelligent stress testing feature. This feature helps you determine whether your instance type needs to be scaled out to handle peak service traffic. For more information, see [Intelligent stress testing](https://help.aliyun.com/document_detail/155068.html).
//
// @param request - RunCloudBenchTaskRequest
//
// @return RunCloudBenchTaskResponse
func (client *Client) RunCloudBenchTask(request *RunCloudBenchTaskRequest) (_result *RunCloudBenchTaskResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &RunCloudBenchTaskResponse{}
	_body, _err := client.RunCloudBenchTaskWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Configures the event subscription settings for a database instance.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
//   - If you use an Alibaba Cloud SDK or a Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
//   - If you use an SDK to call the API operations of DAS, you must set the region ID to cn-shanghai.
//
//   - Make sure that the database instance that you want to manage is connected to DAS.
//
// @param request - SetEventSubscriptionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetEventSubscriptionResponse
func (client *Client) SetEventSubscriptionWithOptions(request *SetEventSubscriptionRequest, runtime *dara.RuntimeOptions) (_result *SetEventSubscriptionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Active) {
		query["Active"] = request.Active
	}

	if !dara.IsNil(request.ChannelType) {
		query["ChannelType"] = request.ChannelType
	}

	if !dara.IsNil(request.ContactGroupName) {
		query["ContactGroupName"] = request.ContactGroupName
	}

	if !dara.IsNil(request.ContactName) {
		query["ContactName"] = request.ContactName
	}

	if !dara.IsNil(request.DispatchRule) {
		query["DispatchRule"] = request.DispatchRule
	}

	if !dara.IsNil(request.EventContext) {
		query["EventContext"] = request.EventContext
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.Level) {
		query["Level"] = request.Level
	}

	if !dara.IsNil(request.MinInterval) {
		query["MinInterval"] = request.MinInterval
	}

	if !dara.IsNil(request.Severity) {
		query["Severity"] = request.Severity
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetEventSubscription"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetEventSubscriptionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Configures the event subscription settings for a database instance.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
//   - If you use an Alibaba Cloud SDK or a Database Autonomy Service (DAS) SDK to call this operation, we recommend that you use the latest version of the SDK.
//
//   - If you use an SDK to call the API operations of DAS, you must set the region ID to cn-shanghai.
//
//   - Make sure that the database instance that you want to manage is connected to DAS.
//
// @param request - SetEventSubscriptionRequest
//
// @return SetEventSubscriptionResponse
func (client *Client) SetEventSubscription(request *SetEventSubscriptionRequest) (_result *SetEventSubscriptionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SetEventSubscriptionResponse{}
	_body, _err := client.SetEventSubscriptionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Asynchronously configures parameters related to the automatic fragment recycling feature for multiple database instances at a time.
//
// Description:
//
// > Asynchronous calls do not immediately return the complete results. To obtain the complete results, you must use the value of **ResultId*	- returned in the response to re-initiate the call until the value of **isFinish*	- is **true**.\\*\\*\\*\\	- In this case, you must call this operation at least twice.
//
// Before you call this operation, take note of the following items:
//
// - If you use an SDK to call the API operations of Database Autonomy Service (DAS), you must set the region ID to cn-shanghai.
//
// - The database instances must be an ApsaraDB RDS for MySQL High-availability Edition instance.
//
// - DAS Enterprise Edition must be enabled for the database instance. You can call the call [DescribeInstanceDasPro](https://help.aliyun.com/document_detail/413866.html) operation to query whether DAS Enterprise Edition is enabled.
//
// - The database instance has four or more CPU cores, and **innodb_file_per_table*	- is set to **ON**.
//
// @param request - UpdateAutoResourceOptimizeRulesAsyncRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAutoResourceOptimizeRulesAsyncResponse
func (client *Client) UpdateAutoResourceOptimizeRulesAsyncWithOptions(request *UpdateAutoResourceOptimizeRulesAsyncRequest, runtime *dara.RuntimeOptions) (_result *UpdateAutoResourceOptimizeRulesAsyncResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConsoleContext) {
		query["ConsoleContext"] = request.ConsoleContext
	}

	if !dara.IsNil(request.InstanceIds) {
		query["InstanceIds"] = request.InstanceIds
	}

	if !dara.IsNil(request.ResultId) {
		query["ResultId"] = request.ResultId
	}

	if !dara.IsNil(request.TableFragmentationRatio) {
		query["TableFragmentationRatio"] = request.TableFragmentationRatio
	}

	if !dara.IsNil(request.TableSpaceSize) {
		query["TableSpaceSize"] = request.TableSpaceSize
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateAutoResourceOptimizeRulesAsync"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAutoResourceOptimizeRulesAsyncResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Asynchronously configures parameters related to the automatic fragment recycling feature for multiple database instances at a time.
//
// Description:
//
// > Asynchronous calls do not immediately return the complete results. To obtain the complete results, you must use the value of **ResultId*	- returned in the response to re-initiate the call until the value of **isFinish*	- is **true**.\\*\\*\\*\\	- In this case, you must call this operation at least twice.
//
// Before you call this operation, take note of the following items:
//
// - If you use an SDK to call the API operations of Database Autonomy Service (DAS), you must set the region ID to cn-shanghai.
//
// - The database instances must be an ApsaraDB RDS for MySQL High-availability Edition instance.
//
// - DAS Enterprise Edition must be enabled for the database instance. You can call the call [DescribeInstanceDasPro](https://help.aliyun.com/document_detail/413866.html) operation to query whether DAS Enterprise Edition is enabled.
//
// - The database instance has four or more CPU cores, and **innodb_file_per_table*	- is set to **ON**.
//
// @param request - UpdateAutoResourceOptimizeRulesAsyncRequest
//
// @return UpdateAutoResourceOptimizeRulesAsyncResponse
func (client *Client) UpdateAutoResourceOptimizeRulesAsync(request *UpdateAutoResourceOptimizeRulesAsyncRequest) (_result *UpdateAutoResourceOptimizeRulesAsyncResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateAutoResourceOptimizeRulesAsyncResponse{}
	_body, _err := client.UpdateAutoResourceOptimizeRulesAsyncWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Enables, modifies, or disables the automatic SQL optimization feature for multiple database instances at a time.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
// - If you use an SDK to call API operations of Database Autonomy Service (DAS), you must set the region ID to cn-shanghai.
//
// - DAS Enterprise Edition must be enabled for the database instance that you want to manage. To enable DAS Enterprise Edition for a database instance, you can call the [EnableDasPro](https://help.aliyun.com/document_detail/411645.html) operation.
//
// - The autonomy service must be enabled for the database instance. For more information, see [Autonomy center](https://help.aliyun.com/document_detail/152139.html).
//
// - This operation supports the following database engines:
//
//   - ApsaraDB RDS for MySQL High-availability Edition or Enterprise Edition
//
//   - PolarDB for MySQL Cluster Edition
//
// @param request - UpdateAutoSqlOptimizeStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAutoSqlOptimizeStatusResponse
func (client *Client) UpdateAutoSqlOptimizeStatusWithOptions(request *UpdateAutoSqlOptimizeStatusRequest, runtime *dara.RuntimeOptions) (_result *UpdateAutoSqlOptimizeStatusResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Instances) {
		query["Instances"] = request.Instances
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateAutoSqlOptimizeStatus"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAutoSqlOptimizeStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Enables, modifies, or disables the automatic SQL optimization feature for multiple database instances at a time.
//
// Description:
//
// Before you call this operation, take note of the following items:
//
// - If you use an SDK to call API operations of Database Autonomy Service (DAS), you must set the region ID to cn-shanghai.
//
// - DAS Enterprise Edition must be enabled for the database instance that you want to manage. To enable DAS Enterprise Edition for a database instance, you can call the [EnableDasPro](https://help.aliyun.com/document_detail/411645.html) operation.
//
// - The autonomy service must be enabled for the database instance. For more information, see [Autonomy center](https://help.aliyun.com/document_detail/152139.html).
//
// - This operation supports the following database engines:
//
//   - ApsaraDB RDS for MySQL High-availability Edition or Enterprise Edition
//
//   - PolarDB for MySQL Cluster Edition
//
// @param request - UpdateAutoSqlOptimizeStatusRequest
//
// @return UpdateAutoSqlOptimizeStatusResponse
func (client *Client) UpdateAutoSqlOptimizeStatus(request *UpdateAutoSqlOptimizeStatusRequest) (_result *UpdateAutoSqlOptimizeStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateAutoSqlOptimizeStatusResponse{}
	_body, _err := client.UpdateAutoSqlOptimizeStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Calls the UpdateAutoThrottleRulesAsync operation to asynchronously configure automatic SQL throttling parameters for specified database instances in batches.
//
// Description:
//
// > An asynchronous call does not immediately return complete results. First, call this operation to obtain the **ResultId**. Then, use the returned **ResultId*	- to initiate the call again until **isFinish*	- is **true**, at which point the complete results are returned. This means that you must call this operation at least twice to obtain complete data.
//
// Before you begin:
//
// - When using the SDK to call DAS, specify the region as cn-shanghai.
//
// - The autonomy service is enabled for the target database instance. For more information, see [Autonomy center](https://help.aliyun.com/document_detail/152139.html).
//
// - The target database instance is one of the following:
//
//   - ApsaraDB RDS for MySQL 5.6, 5.7, or 8.0 high-availability series or RDS Enterprise Edition.
//
//   - PolarDB for MySQL 5.6 Cluster Edition, 5.7 Cluster Edition, or 8.0 Cluster Edition.
//
// @param request - UpdateAutoThrottleRulesAsyncRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAutoThrottleRulesAsyncResponse
func (client *Client) UpdateAutoThrottleRulesAsyncWithOptions(request *UpdateAutoThrottleRulesAsyncRequest, runtime *dara.RuntimeOptions) (_result *UpdateAutoThrottleRulesAsyncResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AbnormalDuration) {
		query["AbnormalDuration"] = request.AbnormalDuration
	}

	if !dara.IsNil(request.ActiveSessions) {
		query["ActiveSessions"] = request.ActiveSessions
	}

	if !dara.IsNil(request.AllowThrottleEndTime) {
		query["AllowThrottleEndTime"] = request.AllowThrottleEndTime
	}

	if !dara.IsNil(request.AllowThrottleStartTime) {
		query["AllowThrottleStartTime"] = request.AllowThrottleStartTime
	}

	if !dara.IsNil(request.AutoKillSession) {
		query["AutoKillSession"] = request.AutoKillSession
	}

	if !dara.IsNil(request.ConsoleContext) {
		query["ConsoleContext"] = request.ConsoleContext
	}

	if !dara.IsNil(request.CpuSessionRelation) {
		query["CpuSessionRelation"] = request.CpuSessionRelation
	}

	if !dara.IsNil(request.CpuUsage) {
		query["CpuUsage"] = request.CpuUsage
	}

	if !dara.IsNil(request.InstanceIds) {
		query["InstanceIds"] = request.InstanceIds
	}

	if !dara.IsNil(request.MaxThrottleTime) {
		query["MaxThrottleTime"] = request.MaxThrottleTime
	}

	if !dara.IsNil(request.ResultId) {
		query["ResultId"] = request.ResultId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateAutoThrottleRulesAsync"),
		Version:     dara.String("2020-01-16"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAutoThrottleRulesAsyncResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Calls the UpdateAutoThrottleRulesAsync operation to asynchronously configure automatic SQL throttling parameters for specified database instances in batches.
//
// Description:
//
// > An asynchronous call does not immediately return complete results. First, call this operation to obtain the **ResultId**. Then, use the returned **ResultId*	- to initiate the call again until **isFinish*	- is **true**, at which point the complete results are returned. This means that you must call this operation at least twice to obtain complete data.
//
// Before you begin:
//
// - When using the SDK to call DAS, specify the region as cn-shanghai.
//
// - The autonomy service is enabled for the target database instance. For more information, see [Autonomy center](https://help.aliyun.com/document_detail/152139.html).
//
// - The target database instance is one of the following:
//
//   - ApsaraDB RDS for MySQL 5.6, 5.7, or 8.0 high-availability series or RDS Enterprise Edition.
//
//   - PolarDB for MySQL 5.6 Cluster Edition, 5.7 Cluster Edition, or 8.0 Cluster Edition.
//
// @param request - UpdateAutoThrottleRulesAsyncRequest
//
// @return UpdateAutoThrottleRulesAsyncResponse
func (client *Client) UpdateAutoThrottleRulesAsync(request *UpdateAutoThrottleRulesAsyncRequest) (_result *UpdateAutoThrottleRulesAsyncResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateAutoThrottleRulesAsyncResponse{}
	_body, _err := client.UpdateAutoThrottleRulesAsyncWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) chatWithSSE_opYieldFunc(_yield chan *ChatResponse, _yieldErr chan error, request *ChatRequest, runtime *dara.RuntimeOptions) {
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

	if !dara.IsNil(request.ForwardedProps) {
		query["ForwardedProps"] = request.ForwardedProps
	}

	if !dara.IsNil(request.Message) {
		query["Message"] = request.Message
	}

	if !dara.IsNil(request.Resume) {
		query["Resume"] = request.Resume
	}

	if !dara.IsNil(request.SessionId) {
		query["SessionId"] = request.SessionId
	}

	if !dara.IsNil(request.Summary) {
		query["Summary"] = request.Summary
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("Chat"),
		Version:     dara.String("2020-01-16"),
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

func (client *Client) getDasAgentSSEWithSSE_opYieldFunc(_yield chan *GetDasAgentSSEResponse, _yieldErr chan error, request *GetDasAgentSSERequest, runtime *dara.RuntimeOptions) {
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

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Query) {
		query["Query"] = request.Query
	}

	if !dara.IsNil(request.SessionId) {
		query["SessionId"] = request.SessionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDasAgentSSE"),
		Version:     dara.String("2020-01-16"),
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

func (client *Client) getYaoChiAgentWithSSE_opYieldFunc(_yield chan *GetYaoChiAgentResponse, _yieldErr chan error, request *GetYaoChiAgentRequest, runtime *dara.RuntimeOptions) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err := request.Validate()
		if _err != nil {
			_yieldErr <- _err
			return
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ExtraInfo) {
		query["ExtraInfo"] = request.ExtraInfo
	}

	if !dara.IsNil(request.ImageKeys) {
		query["ImageKeys"] = request.ImageKeys
	}

	if !dara.IsNil(request.LastEventId) {
		query["LastEventId"] = request.LastEventId
	}

	if !dara.IsNil(request.Messages) {
		query["Messages"] = request.Messages
	}

	if !dara.IsNil(request.Protocol) {
		query["Protocol"] = request.Protocol
	}

	if !dara.IsNil(request.Query) {
		query["Query"] = request.Query
	}

	if !dara.IsNil(request.Resume) {
		query["Resume"] = request.Resume
	}

	if !dara.IsNil(request.SessionId) {
		query["SessionId"] = request.SessionId
	}

	if !dara.IsNil(request.Source) {
		query["Source"] = request.Source
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetYaoChiAgent"),
		Version:     dara.String("2020-01-16"),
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
