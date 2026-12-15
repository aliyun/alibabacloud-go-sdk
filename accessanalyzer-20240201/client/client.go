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
	client.ProductId = dara.String("AccessAnalyzer")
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
	client.Endpoint, _err = client.GetEndpoint(dara.String("accessanalyzer"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// Archives findings that match the specified archive rule.
//
// @param request - ApplyArchiveRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ApplyArchiveRuleResponse
func (client *Client) ApplyArchiveRuleWithOptions(request *ApplyArchiveRuleRequest, runtime *dara.RuntimeOptions) (_result *ApplyArchiveRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AnalyzerName) {
		query["AnalyzerName"] = request.AnalyzerName
	}

	if !dara.IsNil(request.RuleName) {
		query["RuleName"] = request.RuleName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ApplyArchiveRule"),
		Version:     dara.String("2024-02-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ApplyArchiveRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Archives findings that match the specified archive rule.
//
// @param request - ApplyArchiveRuleRequest
//
// @return ApplyArchiveRuleResponse
func (client *Client) ApplyArchiveRule(request *ApplyArchiveRuleRequest) (_result *ApplyArchiveRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ApplyArchiveRuleResponse{}
	_body, _err := client.ApplyArchiveRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a new Analyzer to analyze over-privileged access or external access for an account or resource directory.
//
// @param request - CreateAnalyzerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAnalyzerResponse
func (client *Client) CreateAnalyzerWithOptions(request *CreateAnalyzerRequest, runtime *dara.RuntimeOptions) (_result *CreateAnalyzerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AnalyzerName) {
		body["AnalyzerName"] = request.AnalyzerName
	}

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.Configuration) {
		bodyFlat["Configuration"] = request.Configuration
	}

	if !dara.IsNil(request.Scope) {
		body["Scope"] = request.Scope
	}

	if !dara.IsNil(request.Type) {
		body["Type"] = request.Type
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAnalyzer"),
		Version:     dara.String("2024-02-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAnalyzerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a new Analyzer to analyze over-privileged access or external access for an account or resource directory.
//
// @param request - CreateAnalyzerRequest
//
// @return CreateAnalyzerResponse
func (client *Client) CreateAnalyzer(request *CreateAnalyzerRequest) (_result *CreateAnalyzerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateAnalyzerResponse{}
	_body, _err := client.CreateAnalyzerWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates an archive rule for an analyzer to automatically archive findings that meet the specified conditions.
//
// Description:
//
// Note: The Filter field does not support Status as a filter key. You can create a maximum of 100 archive rules for each analyzer.
//
// @param request - CreateArchiveRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateArchiveRuleResponse
func (client *Client) CreateArchiveRuleWithOptions(request *CreateArchiveRuleRequest, runtime *dara.RuntimeOptions) (_result *CreateArchiveRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AnalyzerName) {
		body["AnalyzerName"] = request.AnalyzerName
	}

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.Filter) {
		bodyFlat["Filter"] = request.Filter
	}

	if !dara.IsNil(request.RuleName) {
		body["RuleName"] = request.RuleName
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateArchiveRule"),
		Version:     dara.String("2024-02-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateArchiveRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an archive rule for an analyzer to automatically archive findings that meet the specified conditions.
//
// Description:
//
// Note: The Filter field does not support Status as a filter key. You can create a maximum of 100 archive rules for each analyzer.
//
// @param request - CreateArchiveRuleRequest
//
// @return CreateArchiveRuleResponse
func (client *Client) CreateArchiveRule(request *CreateArchiveRuleRequest) (_result *CreateArchiveRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateArchiveRuleResponse{}
	_body, _err := client.CreateArchiveRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an Analyzer with the specified name.
//
// @param request - DeleteAnalyzerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteAnalyzerResponse
func (client *Client) DeleteAnalyzerWithOptions(request *DeleteAnalyzerRequest, runtime *dara.RuntimeOptions) (_result *DeleteAnalyzerResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AnalyzerName) {
		body["AnalyzerName"] = request.AnalyzerName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteAnalyzer"),
		Version:     dara.String("2024-02-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteAnalyzerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an Analyzer with the specified name.
//
// @param request - DeleteAnalyzerRequest
//
// @return DeleteAnalyzerResponse
func (client *Client) DeleteAnalyzer(request *DeleteAnalyzerRequest) (_result *DeleteAnalyzerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteAnalyzerResponse{}
	_body, _err := client.DeleteAnalyzerWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Deletes an archive rule under a specified Analyzer.
//
// @param request - DeleteArchiveRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteArchiveRuleResponse
func (client *Client) DeleteArchiveRuleWithOptions(request *DeleteArchiveRuleRequest, runtime *dara.RuntimeOptions) (_result *DeleteArchiveRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AnalyzerName) {
		body["AnalyzerName"] = request.AnalyzerName
	}

	if !dara.IsNil(request.RuleName) {
		body["RuleName"] = request.RuleName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteArchiveRule"),
		Version:     dara.String("2024-02-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteArchiveRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an archive rule under a specified Analyzer.
//
// @param request - DeleteArchiveRuleRequest
//
// @return DeleteArchiveRuleResponse
func (client *Client) DeleteArchiveRule(request *DeleteArchiveRuleRequest) (_result *DeleteArchiveRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteArchiveRuleResponse{}
	_body, _err := client.DeleteArchiveRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Generates governance recommendations based on the specified analyzer and finding.
//
// @param request - GenerateFindingRecommendationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GenerateFindingRecommendationResponse
func (client *Client) GenerateFindingRecommendationWithOptions(request *GenerateFindingRecommendationRequest, runtime *dara.RuntimeOptions) (_result *GenerateFindingRecommendationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AnalyzerName) {
		query["AnalyzerName"] = request.AnalyzerName
	}

	if !dara.IsNil(request.FindingId) {
		query["FindingId"] = request.FindingId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GenerateFindingRecommendation"),
		Version:     dara.String("2024-02-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GenerateFindingRecommendationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Generates governance recommendations based on the specified analyzer and finding.
//
// @param request - GenerateFindingRecommendationRequest
//
// @return GenerateFindingRecommendationResponse
func (client *Client) GenerateFindingRecommendation(request *GenerateFindingRecommendationRequest) (_result *GenerateFindingRecommendationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GenerateFindingRecommendationResponse{}
	_body, _err := client.GenerateFindingRecommendationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the analysis details of a specified resource in Analyzer.
//
// @param request - GetAnalyzedResourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAnalyzedResourceResponse
func (client *Client) GetAnalyzedResourceWithOptions(request *GetAnalyzedResourceRequest, runtime *dara.RuntimeOptions) (_result *GetAnalyzedResourceResponse, _err error) {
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
		Action:      dara.String("GetAnalyzedResource"),
		Version:     dara.String("2024-02-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAnalyzedResourceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the analysis details of a specified resource in Analyzer.
//
// @param request - GetAnalyzedResourceRequest
//
// @return GetAnalyzedResourceResponse
func (client *Client) GetAnalyzedResource(request *GetAnalyzedResourceRequest) (_result *GetAnalyzedResourceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAnalyzedResourceResponse{}
	_body, _err := client.GetAnalyzedResourceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of an Analyzer with the specified name.
//
// @param request - GetAnalyzerRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAnalyzerResponse
func (client *Client) GetAnalyzerWithOptions(request *GetAnalyzerRequest, runtime *dara.RuntimeOptions) (_result *GetAnalyzerResponse, _err error) {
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
		Action:      dara.String("GetAnalyzer"),
		Version:     dara.String("2024-02-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAnalyzerResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an Analyzer with the specified name.
//
// @param request - GetAnalyzerRequest
//
// @return GetAnalyzerResponse
func (client *Client) GetAnalyzer(request *GetAnalyzerRequest) (_result *GetAnalyzerResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetAnalyzerResponse{}
	_body, _err := client.GetAnalyzerWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of an archive rule under a specified analyzer.
//
// @param request - GetArchiveRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetArchiveRuleResponse
func (client *Client) GetArchiveRuleWithOptions(request *GetArchiveRuleRequest, runtime *dara.RuntimeOptions) (_result *GetArchiveRuleResponse, _err error) {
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
		Action:      dara.String("GetArchiveRule"),
		Version:     dara.String("2024-02-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetArchiveRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of an archive rule under a specified analyzer.
//
// @param request - GetArchiveRuleRequest
//
// @return GetArchiveRuleResponse
func (client *Client) GetArchiveRule(request *GetArchiveRuleRequest) (_result *GetArchiveRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetArchiveRuleResponse{}
	_body, _err := client.GetArchiveRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the details of a specified finding.
//
// @param request - GetFindingRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetFindingResponse
func (client *Client) GetFindingWithOptions(request *GetFindingRequest, runtime *dara.RuntimeOptions) (_result *GetFindingResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AnalyzerName) {
		query["AnalyzerName"] = request.AnalyzerName
	}

	if !dara.IsNil(request.FindingId) {
		query["FindingId"] = request.FindingId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetFinding"),
		Version:     dara.String("2024-02-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetFindingResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a specified finding.
//
// @param request - GetFindingRequest
//
// @return GetFindingResponse
func (client *Client) GetFinding(request *GetFindingRequest) (_result *GetFindingResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetFindingResponse{}
	_body, _err := client.GetFindingWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the governance recommendations generated for a specified finding.
//
// @param request - GetFindingRecommendationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetFindingRecommendationResponse
func (client *Client) GetFindingRecommendationWithOptions(request *GetFindingRecommendationRequest, runtime *dara.RuntimeOptions) (_result *GetFindingRecommendationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AnalyzerName) {
		query["AnalyzerName"] = request.AnalyzerName
	}

	if !dara.IsNil(request.FindingId) {
		query["FindingId"] = request.FindingId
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
		Action:      dara.String("GetFindingRecommendation"),
		Version:     dara.String("2024-02-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetFindingRecommendationResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the governance recommendations generated for a specified finding.
//
// @param request - GetFindingRecommendationRequest
//
// @return GetFindingRecommendationResponse
func (client *Client) GetFindingRecommendation(request *GetFindingRecommendationRequest) (_result *GetFindingRecommendationResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetFindingRecommendationResponse{}
	_body, _err := client.GetFindingRecommendationWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Retrieves the statistics information of analysis results for a specified analyzer.
//
// @param request - GetFindingsStatisticsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetFindingsStatisticsResponse
func (client *Client) GetFindingsStatisticsWithOptions(request *GetFindingsStatisticsRequest, runtime *dara.RuntimeOptions) (_result *GetFindingsStatisticsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AnalyzerName) {
		query["AnalyzerName"] = request.AnalyzerName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetFindingsStatistics"),
		Version:     dara.String("2024-02-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetFindingsStatisticsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the statistics information of analysis results for a specified analyzer.
//
// @param request - GetFindingsStatisticsRequest
//
// @return GetFindingsStatisticsResponse
func (client *Client) GetFindingsStatistics(request *GetFindingsStatisticsRequest) (_result *GetFindingsStatisticsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetFindingsStatisticsResponse{}
	_body, _err := client.GetFindingsStatisticsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists the analyzed resources.
//
// @param request - ListAnalyzedResourcesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAnalyzedResourcesResponse
func (client *Client) ListAnalyzedResourcesWithOptions(request *ListAnalyzedResourcesRequest, runtime *dara.RuntimeOptions) (_result *ListAnalyzedResourcesResponse, _err error) {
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
		Action:      dara.String("ListAnalyzedResources"),
		Version:     dara.String("2024-02-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAnalyzedResourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists the analyzed resources.
//
// @param request - ListAnalyzedResourcesRequest
//
// @return ListAnalyzedResourcesResponse
func (client *Client) ListAnalyzedResources(request *ListAnalyzedResourcesRequest) (_result *ListAnalyzedResourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAnalyzedResourcesResponse{}
	_body, _err := client.ListAnalyzedResourcesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists all analyzers and supports filtering results based on specified conditions.
//
// @param request - ListAnalyzersRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAnalyzersResponse
func (client *Client) ListAnalyzersWithOptions(request *ListAnalyzersRequest, runtime *dara.RuntimeOptions) (_result *ListAnalyzersResponse, _err error) {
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
		Action:      dara.String("ListAnalyzers"),
		Version:     dara.String("2024-02-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAnalyzersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists all analyzers and supports filtering results based on specified conditions.
//
// @param request - ListAnalyzersRequest
//
// @return ListAnalyzersResponse
func (client *Client) ListAnalyzers(request *ListAnalyzersRequest) (_result *ListAnalyzersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAnalyzersResponse{}
	_body, _err := client.ListAnalyzersWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries all archive rules under a specified analyzer.
//
// @param request - ListArchiveRulesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListArchiveRulesResponse
func (client *Client) ListArchiveRulesWithOptions(request *ListArchiveRulesRequest, runtime *dara.RuntimeOptions) (_result *ListArchiveRulesResponse, _err error) {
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
		Action:      dara.String("ListArchiveRules"),
		Version:     dara.String("2024-02-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListArchiveRulesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries all archive rules under a specified analyzer.
//
// @param request - ListArchiveRulesRequest
//
// @return ListArchiveRulesResponse
func (client *Client) ListArchiveRules(request *ListArchiveRulesRequest) (_result *ListArchiveRulesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListArchiveRulesResponse{}
	_body, _err := client.ListArchiveRulesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Lists all findings under a specified analyzer. You can filter results by specifying filter conditions.
//
// @param request - ListFindingsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListFindingsResponse
func (client *Client) ListFindingsWithOptions(request *ListFindingsRequest, runtime *dara.RuntimeOptions) (_result *ListFindingsResponse, _err error) {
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
		Action:      dara.String("ListFindings"),
		Version:     dara.String("2024-02-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("GET"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListFindingsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Lists all findings under a specified analyzer. You can filter results by specifying filter conditions.
//
// @param request - ListFindingsRequest
//
// @return ListFindingsResponse
func (client *Client) ListFindings(request *ListFindingsRequest) (_result *ListFindingsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListFindingsResponse{}
	_body, _err := client.ListFindingsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Initiates an analysis scan for a specified resource.
//
// @param request - StartResourceScanRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StartResourceScanResponse
func (client *Client) StartResourceScanWithOptions(request *StartResourceScanRequest, runtime *dara.RuntimeOptions) (_result *StartResourceScanResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AnalyzerName) {
		query["AnalyzerName"] = request.AnalyzerName
	}

	if !dara.IsNil(request.ResourceArn) {
		query["ResourceArn"] = request.ResourceArn
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("StartResourceScan"),
		Version:     dara.String("2024-02-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &StartResourceScanResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Initiates an analysis scan for a specified resource.
//
// @param request - StartResourceScanRequest
//
// @return StartResourceScanResponse
func (client *Client) StartResourceScan(request *StartResourceScanRequest) (_result *StartResourceScanResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &StartResourceScanResponse{}
	_body, _err := client.StartResourceScanWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Updates an existing archive rule.
//
// @param request - UpdateArchiveRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateArchiveRuleResponse
func (client *Client) UpdateArchiveRuleWithOptions(request *UpdateArchiveRuleRequest, runtime *dara.RuntimeOptions) (_result *UpdateArchiveRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AnalyzerName) {
		body["AnalyzerName"] = request.AnalyzerName
	}

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.Filter) {
		bodyFlat["Filter"] = request.Filter
	}

	if !dara.IsNil(request.RuleName) {
		body["RuleName"] = request.RuleName
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateArchiveRule"),
		Version:     dara.String("2024-02-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateArchiveRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates an existing archive rule.
//
// @param request - UpdateArchiveRuleRequest
//
// @return UpdateArchiveRuleResponse
func (client *Client) UpdateArchiveRule(request *UpdateArchiveRuleRequest) (_result *UpdateArchiveRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateArchiveRuleResponse{}
	_body, _err := client.UpdateArchiveRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the status of one or more specified findings. Findings with a resolved status cannot be modified.
//
// @param request - UpdateFindingsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateFindingsResponse
func (client *Client) UpdateFindingsWithOptions(request *UpdateFindingsRequest, runtime *dara.RuntimeOptions) (_result *UpdateFindingsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AnalyzerName) {
		body["AnalyzerName"] = request.AnalyzerName
	}

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.FindingIds) {
		bodyFlat["FindingIds"] = request.FindingIds
	}

	if !dara.IsNil(request.ResourceArn) {
		body["ResourceArn"] = request.ResourceArn
	}

	if !dara.IsNil(request.Status) {
		body["Status"] = request.Status
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateFindings"),
		Version:     dara.String("2024-02-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateFindingsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the status of one or more specified findings. Findings with a resolved status cannot be modified.
//
// @param request - UpdateFindingsRequest
//
// @return UpdateFindingsResponse
func (client *Client) UpdateFindings(request *UpdateFindingsRequest) (_result *UpdateFindingsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateFindingsResponse{}
	_body, _err := client.UpdateFindingsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Validates an access policy and returns a list of analysis results.
//
// @param request - ValidatePolicyRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ValidatePolicyResponse
func (client *Client) ValidatePolicyWithOptions(request *ValidatePolicyRequest, runtime *dara.RuntimeOptions) (_result *ValidatePolicyResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PolicyDocument) {
		body["PolicyDocument"] = request.PolicyDocument
	}

	if !dara.IsNil(request.PolicyType) {
		body["PolicyType"] = request.PolicyType
	}

	if !dara.IsNil(request.ValidatePolicyResourceType) {
		body["ValidatePolicyResourceType"] = request.ValidatePolicyResourceType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ValidatePolicy"),
		Version:     dara.String("2024-02-01"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ValidatePolicyResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Validates an access policy and returns a list of analysis results.
//
// @param request - ValidatePolicyRequest
//
// @return ValidatePolicyResponse
func (client *Client) ValidatePolicy(request *ValidatePolicyRequest) (_result *ValidatePolicyResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ValidatePolicyResponse{}
	_body, _err := client.ValidatePolicyWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}
