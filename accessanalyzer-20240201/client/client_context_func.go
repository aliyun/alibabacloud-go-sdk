// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"context"
	openapiutil "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	"github.com/alibabacloud-go/tea/dara"
)

// Summary:
//
// Archives findings that match the specified archive rule.
//
// @param request - ApplyArchiveRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ApplyArchiveRuleResponse
func (client *Client) ApplyArchiveRuleWithContext(ctx context.Context, request *ApplyArchiveRuleRequest, runtime *dara.RuntimeOptions) (_result *ApplyArchiveRuleResponse, _err error) {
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
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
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
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAnalyzerResponse
func (client *Client) CreateAnalyzerWithContext(ctx context.Context, request *CreateAnalyzerRequest, runtime *dara.RuntimeOptions) (_result *CreateAnalyzerResponse, _err error) {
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
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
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
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateArchiveRuleResponse
func (client *Client) CreateArchiveRuleWithContext(ctx context.Context, request *CreateArchiveRuleRequest, runtime *dara.RuntimeOptions) (_result *CreateArchiveRuleResponse, _err error) {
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
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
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
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteAnalyzerResponse
func (client *Client) DeleteAnalyzerWithContext(ctx context.Context, request *DeleteAnalyzerRequest, runtime *dara.RuntimeOptions) (_result *DeleteAnalyzerResponse, _err error) {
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
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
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
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteArchiveRuleResponse
func (client *Client) DeleteArchiveRuleWithContext(ctx context.Context, request *DeleteArchiveRuleRequest, runtime *dara.RuntimeOptions) (_result *DeleteArchiveRuleResponse, _err error) {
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
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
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
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GenerateFindingRecommendationResponse
func (client *Client) GenerateFindingRecommendationWithContext(ctx context.Context, request *GenerateFindingRecommendationRequest, runtime *dara.RuntimeOptions) (_result *GenerateFindingRecommendationResponse, _err error) {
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
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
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
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAnalyzedResourceResponse
func (client *Client) GetAnalyzedResourceWithContext(ctx context.Context, request *GetAnalyzedResourceRequest, runtime *dara.RuntimeOptions) (_result *GetAnalyzedResourceResponse, _err error) {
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
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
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
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAnalyzerResponse
func (client *Client) GetAnalyzerWithContext(ctx context.Context, request *GetAnalyzerRequest, runtime *dara.RuntimeOptions) (_result *GetAnalyzerResponse, _err error) {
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
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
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
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetArchiveRuleResponse
func (client *Client) GetArchiveRuleWithContext(ctx context.Context, request *GetArchiveRuleRequest, runtime *dara.RuntimeOptions) (_result *GetArchiveRuleResponse, _err error) {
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
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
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
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetFindingResponse
func (client *Client) GetFindingWithContext(ctx context.Context, request *GetFindingRequest, runtime *dara.RuntimeOptions) (_result *GetFindingResponse, _err error) {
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
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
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
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetFindingRecommendationResponse
func (client *Client) GetFindingRecommendationWithContext(ctx context.Context, request *GetFindingRecommendationRequest, runtime *dara.RuntimeOptions) (_result *GetFindingRecommendationResponse, _err error) {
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
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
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
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetFindingsStatisticsResponse
func (client *Client) GetFindingsStatisticsWithContext(ctx context.Context, request *GetFindingsStatisticsRequest, runtime *dara.RuntimeOptions) (_result *GetFindingsStatisticsResponse, _err error) {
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
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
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
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAnalyzedResourcesResponse
func (client *Client) ListAnalyzedResourcesWithContext(ctx context.Context, request *ListAnalyzedResourcesRequest, runtime *dara.RuntimeOptions) (_result *ListAnalyzedResourcesResponse, _err error) {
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
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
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
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAnalyzersResponse
func (client *Client) ListAnalyzersWithContext(ctx context.Context, request *ListAnalyzersRequest, runtime *dara.RuntimeOptions) (_result *ListAnalyzersResponse, _err error) {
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
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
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
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListArchiveRulesResponse
func (client *Client) ListArchiveRulesWithContext(ctx context.Context, request *ListArchiveRulesRequest, runtime *dara.RuntimeOptions) (_result *ListArchiveRulesResponse, _err error) {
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
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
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
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListFindingsResponse
func (client *Client) ListFindingsWithContext(ctx context.Context, request *ListFindingsRequest, runtime *dara.RuntimeOptions) (_result *ListFindingsResponse, _err error) {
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
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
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
// @param runtime - runtime options for this request RuntimeOptions
//
// @return StartResourceScanResponse
func (client *Client) StartResourceScanWithContext(ctx context.Context, request *StartResourceScanRequest, runtime *dara.RuntimeOptions) (_result *StartResourceScanResponse, _err error) {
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
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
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
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateArchiveRuleResponse
func (client *Client) UpdateArchiveRuleWithContext(ctx context.Context, request *UpdateArchiveRuleRequest, runtime *dara.RuntimeOptions) (_result *UpdateArchiveRuleResponse, _err error) {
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
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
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
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateFindingsResponse
func (client *Client) UpdateFindingsWithContext(ctx context.Context, request *UpdateFindingsRequest, runtime *dara.RuntimeOptions) (_result *UpdateFindingsResponse, _err error) {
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
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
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
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ValidatePolicyResponse
func (client *Client) ValidatePolicyWithContext(ctx context.Context, request *ValidatePolicyRequest, runtime *dara.RuntimeOptions) (_result *ValidatePolicyResponse, _err error) {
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
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}
