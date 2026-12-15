// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"context"
	openapiutil "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	"github.com/alibabacloud-go/tea/dara"
)

// Summary:
//
// Grants authorization for clients to upload files directly to the specified bucket and object key, and then use the object URL as OssFileUrl to create a parsing task.
//
// @param request - AuthorizeFileUploadRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return AuthorizeFileUploadResponse
func (client *Client) AuthorizeFileUploadWithContext(ctx context.Context, request *AuthorizeFileUploadRequest, runtime *dara.RuntimeOptions) (_result *AuthorizeFileUploadResponse, _err error) {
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
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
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
// @param tmpReq - CreateDocParserJobRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDocParserJobResponse
func (client *Client) CreateDocParserJobWithContext(ctx context.Context, tmpReq *CreateDocParserJobRequest, runtime *dara.RuntimeOptions) (_result *CreateDocParserJobResponse, _err error) {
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
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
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
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDocParserJobResultResponse
func (client *Client) DescribeDocParserJobResultWithContext(ctx context.Context, request *DescribeDocParserJobResultRequest, runtime *dara.RuntimeOptions) (_result *DescribeDocParserJobResultResponse, _err error) {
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
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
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
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DescribeDocParserJobStatusResponse
func (client *Client) DescribeDocParserJobStatusWithContext(ctx context.Context, request *DescribeDocParserJobStatusRequest, runtime *dara.RuntimeOptions) (_result *DescribeDocParserJobStatusResponse, _err error) {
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
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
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
// @param tmpReq - WebFetchRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return WebFetchResponse
func (client *Client) WebFetchWithContext(ctx context.Context, tmpReq *WebFetchRequest, runtime *dara.RuntimeOptions) (_result *WebFetchResponse, _err error) {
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
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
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
// @param tmpReq - WebSearchRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return WebSearchResponse
func (client *Client) WebSearchWithContext(ctx context.Context, tmpReq *WebSearchRequest, runtime *dara.RuntimeOptions) (_result *WebSearchResponse, _err error) {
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
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}
