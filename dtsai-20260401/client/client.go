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
	client.ProductId = dara.String("DtsAI")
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
	client.Endpoint, _err = client.GetEndpoint(dara.String("dtsai"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
	if _err != nil {
		return _err
	}

	return nil
}

func (client *Client) _postOSSObject(bucketName *string, form map[string]interface{}, runtime *dara.RuntimeOptions) (_result map[string]interface{}, _err error) {
	_runtime := dara.NewRuntimeObject(map[string]interface{}{
		"key":            dara.ToString(dara.Default(dara.StringValue(runtime.Key), dara.StringValue(client.Key))),
		"cert":           dara.ToString(dara.Default(dara.StringValue(runtime.Cert), dara.StringValue(client.Cert))),
		"ca":             dara.ToString(dara.Default(dara.StringValue(runtime.Ca), dara.StringValue(client.Ca))),
		"readTimeout":    dara.ForceInt(dara.Default(dara.IntValue(runtime.ReadTimeout), dara.IntValue(client.ReadTimeout))),
		"connectTimeout": dara.ForceInt(dara.Default(dara.IntValue(runtime.ConnectTimeout), dara.IntValue(client.ConnectTimeout))),
		"httpProxy":      dara.ToString(dara.Default(dara.StringValue(runtime.HttpProxy), dara.StringValue(client.HttpProxy))),
		"httpsProxy":     dara.ToString(dara.Default(dara.StringValue(runtime.HttpsProxy), dara.StringValue(client.HttpsProxy))),
		"noProxy":        dara.ToString(dara.Default(dara.StringValue(runtime.NoProxy), dara.StringValue(client.NoProxy))),
		"socks5Proxy":    dara.ToString(dara.Default(dara.StringValue(runtime.Socks5Proxy), dara.StringValue(client.Socks5Proxy))),
		"socks5NetWork":  dara.ToString(dara.Default(dara.StringValue(runtime.Socks5NetWork), dara.StringValue(client.Socks5NetWork))),
		"maxIdleConns":   dara.ForceInt(dara.Default(dara.IntValue(runtime.MaxIdleConns), dara.IntValue(client.MaxIdleConns))),
		"retryOptions":   client.RetryOptions,
		"ignoreSSL":      dara.ForceBoolean(dara.Default(dara.BoolValue(runtime.IgnoreSSL), false)),
		"tlsMinVersion":  dara.StringValue(client.TlsMinVersion),
	})

	var retryPolicyContext *dara.RetryPolicyContext
	var request_ *dara.Request
	var response_ *dara.Response
	var _resultErr error
	retriesAttempted := int(0)
	retryPolicyContext = &dara.RetryPolicyContext{
		RetriesAttempted: retriesAttempted,
	}

	_result = make(map[string]interface{})
	for dara.ShouldRetry(_runtime.RetryOptions, retryPolicyContext) {
		_resultErr = nil
		_backoffDelayTime := dara.GetBackoffDelay(_runtime.RetryOptions, retryPolicyContext)
		dara.Sleep(_backoffDelayTime)

		request_ = dara.NewRequest()
		boundary := dara.GetBoundary()
		tmp := dara.ToString(form["host"])
		host := dara.StringValue(bucketName) + "." + tmp
		request_.Protocol = dara.String("HTTPS")
		request_.Method = dara.String("POST")
		request_.Pathname = dara.String("/")
		request_.Headers = map[string]*string{
			"host":       dara.String(host),
			"date":       openapiutil.GetDateUTCString(),
			"user-agent": openapiutil.GetUserAgent(dara.String("")),
		}
		request_.Headers["content-type"] = dara.String("multipart/form-data; boundary=" + boundary)
		request_.Body = dara.ToFileForm(form, boundary)
		response_, _err = dara.DoRequest(request_, _runtime)
		if _err != nil {
			retriesAttempted++
			retryPolicyContext = &dara.RetryPolicyContext{
				RetriesAttempted: retriesAttempted,
				HttpRequest:      request_,
				HttpResponse:     response_,
				Exception:        _err,
			}
			_resultErr = _err
			continue
		}

		_result, _err = _postOSSObject_opResponse(response_)
		if _err != nil {
			retriesAttempted++
			retryPolicyContext = &dara.RetryPolicyContext{
				RetriesAttempted: retriesAttempted,
				HttpRequest:      request_,
				HttpResponse:     response_,
				Exception:        _err,
			}
			_resultErr = _err
			continue
		}

		return _result, _err
	}
	if dara.BoolValue(client.DisableSDKError) != true {
		_resultErr = dara.TeaSDKError(_resultErr)
	}
	return _result, _resultErr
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
// Grants authorization for clients to upload files directly to the specified bucket and object key, and then use the object URL as OssFileUrl to create a parsing task.
//
// @param request - AuthorizeFileUploadRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AuthorizeFileUploadResponse
func (client *Client) AuthorizeFileUploadWithOptions(request *AuthorizeFileUploadRequest, runtime *dara.RuntimeOptions) (_result *AuthorizeFileUploadResponse, _err error) {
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

	if !dara.IsNil(request.BatchSize) {
		query["BatchSize"] = request.BatchSize
	}

	if !dara.IsNil(request.FileFormat) {
		query["FileFormat"] = request.FileFormat
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("AuthorizeFileUpload"),
		Version:     dara.String("2026-04-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &AuthorizeFileUploadResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Grants authorization for clients to upload files directly to the specified bucket and object key, and then use the object URL as OssFileUrl to create a parsing task.
//
// @param request - AuthorizeFileUploadRequest
//
// @return AuthorizeFileUploadResponse
func (client *Client) AuthorizeFileUpload(request *AuthorizeFileUploadRequest) (_result *AuthorizeFileUploadResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &AuthorizeFileUploadResponse{}
	_body, _err := client.AuthorizeFileUploadWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a document parsing task.
//
// Description:
//
// - Region: Only the China (Beijing) region is supported.
//
// - Billing: Free to use during the public preview. No fees are charged.
//
// @param tmpReq - CreateDocParserJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDocParserJobResponse
func (client *Client) CreateDocParserJobWithOptions(tmpReq *CreateDocParserJobRequest, runtime *dara.RuntimeOptions) (_result *CreateDocParserJobResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateDocParserJobShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Reserved) {
		request.ReservedShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Reserved, dara.String("Reserved"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AgentName) {
		query["AgentName"] = request.AgentName
	}

	if !dara.IsNil(request.AsrLanguage) {
		query["AsrLanguage"] = request.AsrLanguage
	}

	if !dara.IsNil(request.AudioClipOutput) {
		query["AudioClipOutput"] = request.AudioClipOutput
	}

	if !dara.IsNil(request.AudioWindowSeconds) {
		query["AudioWindowSeconds"] = request.AudioWindowSeconds
	}

	if !dara.IsNil(request.ChunkSummary) {
		query["ChunkSummary"] = request.ChunkSummary
	}

	if !dara.IsNil(request.DocumentStructure) {
		query["DocumentStructure"] = request.DocumentStructure
	}

	if !dara.IsNil(request.FileFormat) {
		query["FileFormat"] = request.FileFormat
	}

	if !dara.IsNil(request.FileName) {
		query["FileName"] = request.FileName
	}

	if !dara.IsNil(request.FileUrl) {
		query["FileUrl"] = request.FileUrl
	}

	if !dara.IsNil(request.FrameOutput) {
		query["FrameOutput"] = request.FrameOutput
	}

	if !dara.IsNil(request.GlobalSummary) {
		query["GlobalSummary"] = request.GlobalSummary
	}

	if !dara.IsNil(request.ImageMode) {
		query["ImageMode"] = request.ImageMode
	}

	if !dara.IsNil(request.ImageUnderstanding) {
		query["ImageUnderstanding"] = request.ImageUnderstanding
	}

	if !dara.IsNil(request.MediaChunkIntervalSeconds) {
		query["MediaChunkIntervalSeconds"] = request.MediaChunkIntervalSeconds
	}

	if !dara.IsNil(request.MediaChunkStrategy) {
		query["MediaChunkStrategy"] = request.MediaChunkStrategy
	}

	if !dara.IsNil(request.MediaFramesPerMinute) {
		query["MediaFramesPerMinute"] = request.MediaFramesPerMinute
	}

	if !dara.IsNil(request.MediaMaxFrameBudget) {
		query["MediaMaxFrameBudget"] = request.MediaMaxFrameBudget
	}

	if !dara.IsNil(request.MediaMinFrameBudget) {
		query["MediaMinFrameBudget"] = request.MediaMinFrameBudget
	}

	if !dara.IsNil(request.OssFileUrl) {
		query["OssFileUrl"] = request.OssFileUrl
	}

	if !dara.IsNil(request.OutputFormat) {
		query["OutputFormat"] = request.OutputFormat
	}

	if !dara.IsNil(request.ParseScene) {
		query["ParseScene"] = request.ParseScene
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ReservedShrink) {
		query["Reserved"] = request.ReservedShrink
	}

	if !dara.IsNil(request.ResponseMode) {
		query["ResponseMode"] = request.ResponseMode
	}

	if !dara.IsNil(request.ResultType) {
		query["ResultType"] = request.ResultType
	}

	if !dara.IsNil(request.TableFormat) {
		query["TableFormat"] = request.TableFormat
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDocParserJob"),
		Version:     dara.String("2026-04-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDocParserJobResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a document parsing task.
//
// Description:
//
// - Region: Only the China (Beijing) region is supported.
//
// - Billing: Free to use during the public preview. No fees are charged.
//
// @param request - CreateDocParserJobRequest
//
// @return CreateDocParserJobResponse
func (client *Client) CreateDocParserJob(request *CreateDocParserJobRequest) (_result *CreateDocParserJobResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateDocParserJobResponse{}
	_body, _err := client.CreateDocParserJobWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) CreateDocParserJobAdvance(request *CreateDocParserJobAdvanceRequest, runtime *dara.RuntimeOptions) (_result *CreateDocParserJobResponse, _err error) {
	// Step 0: init client
	if dara.IsNil(client.Credential) {
		_err = &openapi.ClientError{
			Code:    dara.String("InvalidCredentials"),
			Message: dara.String("Please set up the credentials correctly. If you are setting them through environment variables, please ensure that ALIBABA_CLOUD_ACCESS_KEY_ID and ALIBABA_CLOUD_ACCESS_KEY_SECRET are set correctly. See https://help.aliyun.com/zh/sdk/developer-reference/configure-the-alibaba-cloud-accesskey-environment-variable-on-linux-macos-and-windows-systems for more details."),
		}
		return _result, _err
	}

	credentialModel, _err := client.Credential.GetCredential()
	if _err != nil {
		return _result, _err
	}

	accessKeyId := dara.StringValue(credentialModel.AccessKeyId)
	accessKeySecret := dara.StringValue(credentialModel.AccessKeySecret)
	securityToken := dara.StringValue(credentialModel.SecurityToken)
	credentialType := dara.StringValue(credentialModel.Type)
	openPlatformEndpoint := dara.StringValue(client.OpenPlatformEndpoint)
	if dara.IsNil(dara.String(openPlatformEndpoint)) || openPlatformEndpoint == "" {
		openPlatformEndpoint = "openplatform.aliyuncs.com"
	}

	if dara.IsNil(dara.String(credentialType)) {
		credentialType = "access_key"
	}

	authConfig := &openapiutil.Config{
		AccessKeyId:     dara.String(accessKeyId),
		AccessKeySecret: dara.String(accessKeySecret),
		SecurityToken:   dara.String(securityToken),
		Type:            dara.String(credentialType),
		Endpoint:        dara.String(openPlatformEndpoint),
		Protocol:        client.Protocol,
		RegionId:        client.RegionId,
	}
	authClient, _err := openapi.NewClient(authConfig)
	if _err != nil {
		return _result, _err
	}

	authRequest := map[string]*string{
		"Product":  dara.String("DtsAI"),
		"RegionId": client.RegionId,
	}
	authReq := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(authRequest),
	}
	authParams := &openapiutil.Params{
		Action:      dara.String("AuthorizeFileUpload"),
		Version:     dara.String("2019-12-19"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	authResponse := map[string]interface{}{}
	fileObj := &dara.FileField{}
	ossHeader := map[string]interface{}{}
	tmpBody := map[string]interface{}{}
	useAccelerate := false
	authResponseBody := make(map[string]*string)
	createDocParserJobReq := &CreateDocParserJobRequest{}
	openapiutil.Convert(request, createDocParserJobReq)
	if !dara.IsNil(request.FileUrlObject) {
		authResponse, _err = authClient.CallApi(authParams, authReq, runtime)
		if _err != nil {
			return _result, _err
		}

		tmpBody = dara.ToMap(authResponse["body"])
		useAccelerate = dara.ForceBoolean(tmpBody["UseAccelerate"])
		authResponseBody = openapiutil.StringifyMapValue(tmpBody)
		fileObj = &dara.FileField{
			Filename:    authResponseBody["ObjectKey"],
			Content:     request.FileUrlObject,
			ContentType: dara.String(""),
		}
		ossHeader = map[string]interface{}{
			"host":                  dara.StringValue(authResponseBody["Endpoint"]),
			"OSSAccessKeyId":        dara.StringValue(authResponseBody["AccessKeyId"]),
			"policy":                dara.StringValue(authResponseBody["EncodedPolicy"]),
			"Signature":             dara.StringValue(authResponseBody["Signature"]),
			"key":                   dara.StringValue(authResponseBody["ObjectKey"]),
			"file":                  fileObj,
			"success_action_status": "201",
		}
		_, _err = client._uploadOSSObject(authResponseBody["Bucket"], ossHeader, dara.Bool(useAccelerate), runtime)
		if _err != nil {
			return _result, _err
		}
		createDocParserJobReq.FileUrl = dara.String("http://" + dara.StringValue(authResponseBody["Bucket"]) + "." + dara.StringValue(authResponseBody["Endpoint"]) + "/" + dara.StringValue(authResponseBody["ObjectKey"]))
	}

	createDocParserJobResp, _err := client.CreateDocParserJobWithOptions(createDocParserJobReq, runtime)
	if _err != nil {
		return _result, _err
	}

	_result = createDocParserJobResp
	return _result, _err
}

// Summary:
//
// Retrieves the result of a document parsing task.
//
// Description:
//
// - Region: Only the China (Beijing) region is supported.
//
// - Billing: Free to use during the public preview. No fees are charged.
//
// - Call the DescribeDocParserJobResult operation to retrieve the parsing result of a document parsing task. Call this operation only after the DescribeDocParserJobStatus operation returns success for the Status parameter. The task result is retained for 72 hours and cannot be retrieved after it expires.
//
// @param request - DescribeDocParserJobResultRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDocParserJobResultResponse
func (client *Client) DescribeDocParserJobResultWithOptions(request *DescribeDocParserJobResultRequest, runtime *dara.RuntimeOptions) (_result *DescribeDocParserJobResultResponse, _err error) {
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

	if !dara.IsNil(request.JobId) {
		query["JobId"] = request.JobId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResultType) {
		query["ResultType"] = request.ResultType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDocParserJobResult"),
		Version:     dara.String("2026-04-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDocParserJobResultResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the result of a document parsing task.
//
// Description:
//
// - Region: Only the China (Beijing) region is supported.
//
// - Billing: Free to use during the public preview. No fees are charged.
//
// - Call the DescribeDocParserJobResult operation to retrieve the parsing result of a document parsing task. Call this operation only after the DescribeDocParserJobStatus operation returns success for the Status parameter. The task result is retained for 72 hours and cannot be retrieved after it expires.
//
// @param request - DescribeDocParserJobResultRequest
//
// @return DescribeDocParserJobResultResponse
func (client *Client) DescribeDocParserJobResult(request *DescribeDocParserJobResultRequest) (_result *DescribeDocParserJobResultResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDocParserJobResultResponse{}
	_body, _err := client.DescribeDocParserJobResultWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the status of a document parsing task.
//
// Description:
//
// - Region: Only China (Beijing) is supported.
//
// - Billing: Free of charge during the public preview.
//
// @param request - DescribeDocParserJobStatusRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDocParserJobStatusResponse
func (client *Client) DescribeDocParserJobStatusWithOptions(request *DescribeDocParserJobStatusRequest, runtime *dara.RuntimeOptions) (_result *DescribeDocParserJobStatusResponse, _err error) {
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

	if !dara.IsNil(request.JobId) {
		query["JobId"] = request.JobId
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DescribeDocParserJobStatus"),
		Version:     dara.String("2026-04-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DescribeDocParserJobStatusResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the status of a document parsing task.
//
// Description:
//
// - Region: Only China (Beijing) is supported.
//
// - Billing: Free of charge during the public preview.
//
// @param request - DescribeDocParserJobStatusRequest
//
// @return DescribeDocParserJobStatusResponse
func (client *Client) DescribeDocParserJobStatus(request *DescribeDocParserJobStatusRequest) (_result *DescribeDocParserJobStatusResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DescribeDocParserJobStatusResponse{}
	_body, _err := client.DescribeDocParserJobStatusWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the content of a web page.
//
// Description:
//
// - Region: Supported regions are China (Beijing) (`cn-beijing`) and Hong Kong (China) (`cn-hongkong`).
//
// - Billing: This feature is free of charge during the public preview.
//
// General notes:
//
// - WebFetch and WebSearch are AI-based automated information retrieval tools. Search keywords, target web pages, and content extraction results are automatically generated and processed by DTS based on your instructions. There may be misinterpretations, omissions, or errors.
//
// - The information returned by these two features is sourced from third-party public networks. DTS does not verify, review, or endorse this information. The content does not represent the views or positions of DTS. The original sources are responsible for its authenticity, accuracy, completeness, timeliness, and legality.
//
// - DTS makes no express or implied warranties regarding the accuracy, completeness, timeliness, legality, security, or fitness for a particular purpose of the search and collection results. DTS also does not guarantee that the service will always be available, uninterrupted, or error-free.
//
// - You must independently assess and assume the risks of using the results. Before using the results for decision-making, citation, external publication, commercial use, or other scenarios, verify the content and comply with relevant laws, regulations, and the terms and intellectual property requirements of third-party websites. You are solely responsible for any losses or disputes arising from the use of the results.
//
// - The results do not constitute professional advice or recommendations in legal, medical, financial, investment, or other professional fields. For important matters, consult qualified professionals.
//
// @param tmpReq - WebFetchRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return WebFetchResponse
func (client *Client) WebFetchWithOptions(tmpReq *WebFetchRequest, runtime *dara.RuntimeOptions) (_result *WebFetchResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &WebFetchShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Reserved) {
		request.ReservedShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Reserved, dara.String("Reserved"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AgentName) {
		query["AgentName"] = request.AgentName
	}

	if !dara.IsNil(request.IncludeScreenshot) {
		query["IncludeScreenshot"] = request.IncludeScreenshot
	}

	if !dara.IsNil(request.OutputFormat) {
		query["OutputFormat"] = request.OutputFormat
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ReservedShrink) {
		query["Reserved"] = request.ReservedShrink
	}

	if !dara.IsNil(request.Url) {
		query["Url"] = request.Url
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("WebFetch"),
		Version:     dara.String("2026-04-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &WebFetchResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the content of a web page.
//
// Description:
//
// - Region: Supported regions are China (Beijing) (`cn-beijing`) and Hong Kong (China) (`cn-hongkong`).
//
// - Billing: This feature is free of charge during the public preview.
//
// General notes:
//
// - WebFetch and WebSearch are AI-based automated information retrieval tools. Search keywords, target web pages, and content extraction results are automatically generated and processed by DTS based on your instructions. There may be misinterpretations, omissions, or errors.
//
// - The information returned by these two features is sourced from third-party public networks. DTS does not verify, review, or endorse this information. The content does not represent the views or positions of DTS. The original sources are responsible for its authenticity, accuracy, completeness, timeliness, and legality.
//
// - DTS makes no express or implied warranties regarding the accuracy, completeness, timeliness, legality, security, or fitness for a particular purpose of the search and collection results. DTS also does not guarantee that the service will always be available, uninterrupted, or error-free.
//
// - You must independently assess and assume the risks of using the results. Before using the results for decision-making, citation, external publication, commercial use, or other scenarios, verify the content and comply with relevant laws, regulations, and the terms and intellectual property requirements of third-party websites. You are solely responsible for any losses or disputes arising from the use of the results.
//
// - The results do not constitute professional advice or recommendations in legal, medical, financial, investment, or other professional fields. For important matters, consult qualified professionals.
//
// @param request - WebFetchRequest
//
// @return WebFetchResponse
func (client *Client) WebFetch(request *WebFetchRequest) (_result *WebFetchResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &WebFetchResponse{}
	_body, _err := client.WebFetchWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Searches the web.
//
// Description:
//
// - Region: Supports China North 2 (Beijing, `cn-beijing`) and Hong Kong (China) (`cn-hongkong`).
//
// - Billing: Free during the public preview. No fees are charged.
//
// - SLA: This feature is not covered by the DTS Service-Level Agreement (SLA).
//
// General notes:
//
// - WebFetch and WebSearch are AI-based automated information retrieval tools. Search keywords, target web pages, and content extraction results are automatically generated and processed by DTS based on your instructions. Misunderstandings, omissions, or errors may occur.
//
// - The information returned by both features originates from third-party public networks. DTS does not verify, review, or endorse this information. The content does not represent the views or positions of DTS. The original sources are responsible for its authenticity, accuracy, completeness, timeliness, and legality.
//
// - DTS makes no express or implied warranties regarding the accuracy, completeness, timeliness, legality, security, or fitness for a particular purpose of the search and collection results. DTS also does not guarantee that the service will always be available, uninterrupted, or error-free.
//
// - You must evaluate and bear the risks of using the results. Before using the results for decision-making, citation, public release, commercial use, or other scenarios, verify the content and comply with relevant laws, regulations, and the terms and intellectual property requirements of third-party websites. You are solely responsible for any losses or disputes arising from the use of the results.
//
// - The results do not constitute professional advice in legal, medical, financial, investment, or other fields. For important matters, consult qualified professionals.
//
// @param tmpReq - WebSearchRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return WebSearchResponse
func (client *Client) WebSearchWithOptions(tmpReq *WebSearchRequest, runtime *dara.RuntimeOptions) (_result *WebSearchResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &WebSearchShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Reserved) {
		request.ReservedShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Reserved, dara.String("Reserved"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AgentName) {
		query["AgentName"] = request.AgentName
	}

	if !dara.IsNil(request.IncludeOriginalUrl) {
		query["IncludeOriginalUrl"] = request.IncludeOriginalUrl
	}

	if !dara.IsNil(request.IncludeScreenshot) {
		query["IncludeScreenshot"] = request.IncludeScreenshot
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.Query) {
		query["Query"] = request.Query
	}

	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ReservedShrink) {
		query["Reserved"] = request.ReservedShrink
	}

	if !dara.IsNil(request.SearchEngine) {
		query["SearchEngine"] = request.SearchEngine
	}

	if !dara.IsNil(request.UrlScopeDomains) {
		query["UrlScopeDomains"] = request.UrlScopeDomains
	}

	if !dara.IsNil(request.UrlScopeMode) {
		query["UrlScopeMode"] = request.UrlScopeMode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("WebSearch"),
		Version:     dara.String("2026-04-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &WebSearchResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Searches the web.
//
// Description:
//
// - Region: Supports China North 2 (Beijing, `cn-beijing`) and Hong Kong (China) (`cn-hongkong`).
//
// - Billing: Free during the public preview. No fees are charged.
//
// - SLA: This feature is not covered by the DTS Service-Level Agreement (SLA).
//
// General notes:
//
// - WebFetch and WebSearch are AI-based automated information retrieval tools. Search keywords, target web pages, and content extraction results are automatically generated and processed by DTS based on your instructions. Misunderstandings, omissions, or errors may occur.
//
// - The information returned by both features originates from third-party public networks. DTS does not verify, review, or endorse this information. The content does not represent the views or positions of DTS. The original sources are responsible for its authenticity, accuracy, completeness, timeliness, and legality.
//
// - DTS makes no express or implied warranties regarding the accuracy, completeness, timeliness, legality, security, or fitness for a particular purpose of the search and collection results. DTS also does not guarantee that the service will always be available, uninterrupted, or error-free.
//
// - You must evaluate and bear the risks of using the results. Before using the results for decision-making, citation, public release, commercial use, or other scenarios, verify the content and comply with relevant laws, regulations, and the terms and intellectual property requirements of third-party websites. You are solely responsible for any losses or disputes arising from the use of the results.
//
// - The results do not constitute professional advice in legal, medical, financial, investment, or other fields. For important matters, consult qualified professionals.
//
// @param request - WebSearchRequest
//
// @return WebSearchResponse
func (client *Client) WebSearch(request *WebSearchRequest) (_result *WebSearchResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &WebSearchResponse{}
	_body, _err := client.WebSearchWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func (client *Client) _uploadOSSObject(bucketName *string, form map[string]interface{}, useAccelerate *bool, runtime *dara.RuntimeOptions) (_result map[string]interface{}, _err error) {
	ossPrivateUrl := dara.StringValue(client.GetOSSPrivateUrl(runtime))
	if !dara.IsNil(dara.String(ossPrivateUrl)) && ossPrivateUrl != "" {
		_result = make(map[string]interface{})
		_body, _err := client.PostOSSObjectWithURL(dara.String(ossPrivateUrl), bucketName, form, runtime)
		if _err != nil {
			return _result, _err
		}
		_result = _body
		return _result, _err
	}

	form["host"] = openapiutil.GetEndpoint(dara.String(dara.ToString(form["host"])), useAccelerate, client.EndpointType)
	_result = make(map[string]interface{})
	_body, _err := client._postOSSObject(bucketName, form, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

func _postOSSObject_opResponse(response_ *dara.Response) (_result map[string]interface{}, _err error) {
	var respMap map[string]interface{}
	bodyStr, _err := dara.ReadAsString(response_.Body)
	if _err != nil {
		return _result, _err
	}

	if (dara.IntValue(response_.StatusCode) >= 400) && (dara.IntValue(response_.StatusCode) < 600) {
		respMap = dara.ParseXml(bodyStr, nil)
		err := dara.ToMap(respMap["Error"])
		_err = &openapi.ClientError{
			Code:    dara.String(dara.ToString(err["Code"])),
			Message: dara.String(dara.ToString(err["Message"])),
			Data: map[string]interface{}{
				"httpCode":  dara.IntValue(response_.StatusCode),
				"requestId": dara.ToString(err["RequestId"]),
				"hostId":    dara.ToString(err["HostId"]),
			},
		}
		return _result, _err
	}

	respMap = dara.ParseXml(bodyStr, nil)
	_result = make(map[string]interface{})
	_err = dara.Convert(dara.ToMap(respMap), &_result)

	return _result, _err
}
