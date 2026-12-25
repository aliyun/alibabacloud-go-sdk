// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"context"
	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	openapiutil "github.com/alibabacloud-go/darabonba-openapi/v2/utils"
	"github.com/alibabacloud-go/tea/dara"
)

// Summary:
//
// Cancels a specified conversation turn of the security operations agent and returns the turn status after the cancellation request is processed.
//
// Description:
//
// Cancels a specified conversation turn of the security operations agent. Before calling this operation, call CreateCopilotConversation to create a conversation and obtain the ConversationId. Then, call CreateCopilotChat to initiate a streaming conversation and obtain the TurnId from the response.
//
// @param request - CancelCopilotTurnRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CancelCopilotTurnResponse
func (client *Client) CancelCopilotTurnWithContext(ctx context.Context, request *CancelCopilotTurnRequest, runtime *dara.RuntimeOptions) (_result *CancelCopilotTurnResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ConversationId) {
		body["ConversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TraceId) {
		body["TraceId"] = request.TraceId
	}

	if !dara.IsNil(request.TurnId) {
		body["TurnId"] = request.TurnId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CancelCopilotTurn"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CancelCopilotTurnResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Checks version upgrade items.
//
// Description:
//
// Checks the execution status of a specified upgrade item. When you call this operation, you must specify the upgrade item ID (UpgradeItemId). The response includes the checkpoint status (CheckStatus) and check result (CheckResult) of the upgrade item.
//
// @param request - CheckUpgradeItemRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckUpgradeItemResponse
func (client *Client) CheckUpgradeItemWithContext(ctx context.Context, request *CheckUpgradeItemRequest, runtime *dara.RuntimeOptions) (_result *CheckUpgradeItemResponse, _err error) {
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

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.UpgradeItemId) {
		body["UpgradeItemId"] = request.UpgradeItemId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CheckUpgradeItem"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckUpgradeItemResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates the automatic disposition configuration for users.
//
// Description:
//
// The JsonConfig request parameter is a highly complex JSON configuration. Therefore, we provide a utility class to help with specific configuration examples. For more information, refer to [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - CreateAutoDisposeConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAutoDisposeConfigResponse
func (client *Client) CreateAutoDisposeConfigWithContext(ctx context.Context, request *CreateAutoDisposeConfigRequest, runtime *dara.RuntimeOptions) (_result *CreateAutoDisposeConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AutoDecisionStatus) {
		body["AutoDecisionStatus"] = request.AutoDecisionStatus
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.ProductCode) {
		body["ProductCode"] = request.ProductCode
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAutoDisposeConfig"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAutoDisposeConfigResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sends a message to the security operations agent and returns an event stream through Server-Sent Events (SSE). A conversation can be implicitly created in the same request during the first turn.
//
// Description:
//
// Sends a message to a security operations agent conversation and returns the results as a Server-Sent Events (SSE) event stream.
//
// @param tmpReq - CreateCopilotChatRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCopilotChatResponse
func (client *Client) CreateCopilotChatWithSSECtx(ctx context.Context, tmpReq *CreateCopilotChatRequest, runtime *dara.RuntimeOptions, _yield chan *CreateCopilotChatResponse, _yieldErr chan error) {
	defer close(_yield)
	client.createCopilotChatWithSSECtx_opYieldFunc(_yield, _yieldErr, ctx, tmpReq, runtime)
	return
}

// Summary:
//
// Sends a message to the security operations agent and returns an event stream through Server-Sent Events (SSE). A conversation can be implicitly created in the same request during the first turn.
//
// Description:
//
// Sends a message to a security operations agent conversation and returns the results as a Server-Sent Events (SSE) event stream.
//
// @param tmpReq - CreateCopilotChatRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCopilotChatResponse
func (client *Client) CreateCopilotChatWithContext(ctx context.Context, tmpReq *CreateCopilotChatRequest, runtime *dara.RuntimeOptions) (_result *CreateCopilotChatResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateCopilotChatShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CreateConversation) {
		request.CreateConversationShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CreateConversation, dara.String("CreateConversation"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Messages) {
		request.MessagesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Messages, dara.String("Messages"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientConversationId) {
		body["ClientConversationId"] = request.ClientConversationId
	}

	if !dara.IsNil(request.ClientMessageId) {
		body["ClientMessageId"] = request.ClientMessageId
	}

	if !dara.IsNil(request.ConversationId) {
		body["ConversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.CreateConversationShrink) {
		body["CreateConversation"] = request.CreateConversationShrink
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.MessagesShrink) {
		body["Messages"] = request.MessagesShrink
	}

	if !dara.IsNil(request.Model) {
		body["Model"] = request.Model
	}

	if !dara.IsNil(request.PlanMode) {
		body["PlanMode"] = request.PlanMode
	}

	if !dara.IsNil(request.ProjectId) {
		body["ProjectId"] = request.ProjectId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ReplaceTurnId) {
		body["ReplaceTurnId"] = request.ReplaceTurnId
	}

	if !dara.IsNil(request.RouteTarget) {
		body["RouteTarget"] = request.RouteTarget
	}

	if !dara.IsNil(request.Source) {
		body["Source"] = request.Source
	}

	if !dara.IsNil(request.Stream) {
		body["Stream"] = request.Stream
	}

	if !dara.IsNil(request.ThinkingMode) {
		body["ThinkingMode"] = request.ThinkingMode
	}

	if !dara.IsNil(request.TraceId) {
		body["TraceId"] = request.TraceId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCopilotChat"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("string"),
	}
	_result = &CreateCopilotChatResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a security operations agent session that belongs to the current tenant and owner, and returns the session ID, status, and session configuration.
//
// Description:
//
// Creates a security operations agent session.
//
// @param request - CreateCopilotConversationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateCopilotConversationResponse
func (client *Client) CreateCopilotConversationWithContext(ctx context.Context, request *CreateCopilotConversationRequest, runtime *dara.RuntimeOptions) (_result *CreateCopilotConversationResponse, _err error) {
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

	if !dara.IsNil(request.Model) {
		body["Model"] = request.Model
	}

	if !dara.IsNil(request.PlanMode) {
		body["PlanMode"] = request.PlanMode
	}

	if !dara.IsNil(request.ProjectId) {
		body["ProjectId"] = request.ProjectId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ThinkingMode) {
		body["ThinkingMode"] = request.ThinkingMode
	}

	if !dara.IsNil(request.Title) {
		body["Title"] = request.Title
	}

	if !dara.IsNil(request.TraceId) {
		body["TraceId"] = request.TraceId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCopilotConversation"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateCopilotConversationResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a collector.
//
// Description:
//
// Notifications are subject to frequency and time limits. Each user can receive a maximum of two notifications per day between 08:00 and 20:00, and no notifications are sent at other times.
//
// @param request - CreateDataConnectorRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDataConnectorResponse
func (client *Client) CreateDataConnectorWithContext(ctx context.Context, request *CreateDataConnectorRequest, runtime *dara.RuntimeOptions) (_result *CreateDataConnectorResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AuthConfigId) {
		body["AuthConfigId"] = request.AuthConfigId
	}

	if !dara.IsNil(request.AuthConfigProduct) {
		body["AuthConfigProduct"] = request.AuthConfigProduct
	}

	if !dara.IsNil(request.AuthConfigVendor) {
		body["AuthConfigVendor"] = request.AuthConfigVendor
	}

	if !dara.IsNil(request.DataConnectorConfig) {
		body["DataConnectorConfig"] = request.DataConnectorConfig
	}

	if !dara.IsNil(request.DataConnectorStatus) {
		body["DataConnectorStatus"] = request.DataConnectorStatus
	}

	if !dara.IsNil(request.DataConnectorType) {
		body["DataConnectorType"] = request.DataConnectorType
	}

	if !dara.IsNil(request.DestDataSourceId) {
		body["DestDataSourceId"] = request.DestDataSourceId
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.LogProjectName) {
		body["LogProjectName"] = request.LogProjectName
	}

	if !dara.IsNil(request.LogRegionId) {
		body["LogRegionId"] = request.LogRegionId
	}

	if !dara.IsNil(request.LogStoreName) {
		body["LogStoreName"] = request.LogStoreName
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.SrcDataType) {
		body["SrcDataType"] = request.SrcDataType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDataConnector"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDataConnectorResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a data ingestion policy.
//
// Description:
//
// Creates a data ingestion policy to ingest log data from data sources into threat analysis.
//
// Before you begin:
//
// 1. Call the CreateDataSource operation to create a data source and obtain the data source ID (DataSourceId).
//
// 2. Call the CreateNormalizationRule operation to create a normalization rule and obtain the normalization rule ID (NormalizationRuleId).
//
// @param request - CreateDataIngestionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDataIngestionResponse
func (client *Client) CreateDataIngestionWithContext(ctx context.Context, request *CreateDataIngestionRequest, runtime *dara.RuntimeOptions) (_result *CreateDataIngestionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.CapacityCount) {
		body["CapacityCount"] = request.CapacityCount
	}

	if !dara.IsNil(request.DataIngestionMode) {
		body["DataIngestionMode"] = request.DataIngestionMode
	}

	if !dara.IsNil(request.DataIngestionStateCode) {
		body["DataIngestionStateCode"] = request.DataIngestionStateCode
	}

	if !dara.IsNil(request.DataIngestionType) {
		body["DataIngestionType"] = request.DataIngestionType
	}

	if !dara.IsNil(request.DataSourceEditable) {
		body["DataSourceEditable"] = request.DataSourceEditable
	}

	if !dara.IsNil(request.DataSourceId) {
		body["DataSourceId"] = request.DataSourceId
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.NormalizationRuleEditable) {
		body["NormalizationRuleEditable"] = request.NormalizationRuleEditable
	}

	if !dara.IsNil(request.NormalizationRuleId) {
		body["NormalizationRuleId"] = request.NormalizationRuleId
	}

	if !dara.IsNil(request.ProductId) {
		body["ProductId"] = request.ProductId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.ScanDataSourceId) {
		body["ScanDataSourceId"] = request.ScanDataSourceId
	}

	if !dara.IsNil(request.StreamJobId) {
		body["StreamJobId"] = request.StreamJobId
	}

	if !dara.IsNil(request.UpdateTime) {
		body["UpdateTime"] = request.UpdateTime
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDataIngestion"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDataIngestionResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a dataset.
//
// @param request - CreateDataSetRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDataSetResponse
func (client *Client) CreateDataSetWithContext(ctx context.Context, request *CreateDataSetRequest, runtime *dara.RuntimeOptions) (_result *CreateDataSetResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DataSetDescription) {
		body["DataSetDescription"] = request.DataSetDescription
	}

	if !dara.IsNil(request.DataSetFieldKeyName) {
		body["DataSetFieldKeyName"] = request.DataSetFieldKeyName
	}

	if !dara.IsNil(request.DataSetFieldNames) {
		body["DataSetFieldNames"] = request.DataSetFieldNames
	}

	if !dara.IsNil(request.DataSetFileName) {
		body["DataSetFileName"] = request.DataSetFileName
	}

	if !dara.IsNil(request.DataSetName) {
		body["DataSetName"] = request.DataSetName
	}

	if !dara.IsNil(request.DataSetStatus) {
		body["DataSetStatus"] = request.DataSetStatus
	}

	if !dara.IsNil(request.DataSetType) {
		body["DataSetType"] = request.DataSetType
	}

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.IpWhitelistRecognizers) {
		bodyFlat["IpWhitelistRecognizers"] = request.IpWhitelistRecognizers
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDataSet"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDataSetResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a record in a specified dataset.
//
// Description:
//
// Creates a record in a specified dataset.
//
// @param request - CreateDataSetRecordRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDataSetRecordResponse
func (client *Client) CreateDataSetRecordWithContext(ctx context.Context, request *CreateDataSetRecordRequest, runtime *dara.RuntimeOptions) (_result *CreateDataSetRecordResponse, _err error) {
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

	if !dara.IsNil(request.DataSetId) {
		body["DataSetId"] = request.DataSetId
	}

	if !dara.IsNil(request.DataSetRecordValues) {
		body["DataSetRecordValues"] = request.DataSetRecordValues
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDataSetRecord"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDataSetRecordResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a data source.
//
// Description:
//
// The JsonConfig request parameter involves very complex JSON Configurations. We provide a supporting tool class with specific configuration examples. For more information, see [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param tmpReq - CreateDataSourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDataSourceResponse
func (client *Client) CreateDataSourceWithContext(ctx context.Context, tmpReq *CreateDataSourceRequest, runtime *dara.RuntimeOptions) (_result *CreateDataSourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateDataSourceShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.DataSourceIds) {
		request.DataSourceIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DataSourceIds, dara.String("DataSourceIds"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.DataSourceReferences) {
		request.DataSourceReferencesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DataSourceReferences, dara.String("DataSourceReferences"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DataSourceFrom) {
		body["DataSourceFrom"] = request.DataSourceFrom
	}

	if !dara.IsNil(request.DataSourceIdsShrink) {
		body["DataSourceIds"] = request.DataSourceIdsShrink
	}

	if !dara.IsNil(request.DataSourceName) {
		body["DataSourceName"] = request.DataSourceName
	}

	if !dara.IsNil(request.DataSourceRecognizeEnabled) {
		body["DataSourceRecognizeEnabled"] = request.DataSourceRecognizeEnabled
	}

	if !dara.IsNil(request.DataSourceRecognizer) {
		body["DataSourceRecognizer"] = request.DataSourceRecognizer
	}

	if !dara.IsNil(request.DataSourceReferencesShrink) {
		body["DataSourceReferences"] = request.DataSourceReferencesShrink
	}

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.DataSourceStores) {
		bodyFlat["DataSourceStores"] = request.DataSourceStores
	}

	if !dara.IsNil(request.DataSourceTemplateId) {
		body["DataSourceTemplateId"] = request.DataSourceTemplateId
	}

	if !dara.IsNil(request.DataSourceType) {
		body["DataSourceType"] = request.DataSourceType
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.LogProjectName) {
		body["LogProjectName"] = request.LogProjectName
	}

	if !dara.IsNil(request.LogRegionId) {
		body["LogRegionId"] = request.LogRegionId
	}

	if !dara.IsNil(request.LogStoreName) {
		body["LogStoreName"] = request.LogStoreName
	}

	if !dara.IsNil(request.LogUserId) {
		body["LogUserId"] = request.LogUserId
	}

	if !dara.IsNil(request.Order) {
		body["Order"] = request.Order
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDataSource"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDataSourceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a detection rule.
//
// @param request - CreateDetectionRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDetectionRuleResponse
func (client *Client) CreateDetectionRuleWithContext(ctx context.Context, request *CreateDetectionRuleRequest, runtime *dara.RuntimeOptions) (_result *CreateDetectionRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AlertAttCk) {
		body["AlertAttCk"] = request.AlertAttCk
	}

	if !dara.IsNil(request.AlertAttCkMapping) {
		body["AlertAttCkMapping"] = request.AlertAttCkMapping
	}

	if !dara.IsNil(request.AlertDescription) {
		body["AlertDescription"] = request.AlertDescription
	}

	if !dara.IsNil(request.AlertLevel) {
		body["AlertLevel"] = request.AlertLevel
	}

	if !dara.IsNil(request.AlertLevelMapping) {
		body["AlertLevelMapping"] = request.AlertLevelMapping
	}

	if !dara.IsNil(request.AlertName) {
		body["AlertName"] = request.AlertName
	}

	if !dara.IsNil(request.AlertSchemaId) {
		body["AlertSchemaId"] = request.AlertSchemaId
	}

	if !dara.IsNil(request.AlertTacticId) {
		body["AlertTacticId"] = request.AlertTacticId
	}

	if !dara.IsNil(request.AlertThresholdCount) {
		body["AlertThresholdCount"] = request.AlertThresholdCount
	}

	if !dara.IsNil(request.AlertThresholdGroup) {
		body["AlertThresholdGroup"] = request.AlertThresholdGroup
	}

	if !dara.IsNil(request.AlertThresholdPeriod) {
		body["AlertThresholdPeriod"] = request.AlertThresholdPeriod
	}

	if !dara.IsNil(request.AlertType) {
		body["AlertType"] = request.AlertType
	}

	if !dara.IsNil(request.AlertTypeMapping) {
		body["AlertTypeMapping"] = request.AlertTypeMapping
	}

	if !dara.IsNil(request.DetectionExpressionContent) {
		body["DetectionExpressionContent"] = request.DetectionExpressionContent
	}

	if !dara.IsNil(request.DetectionExpressionType) {
		body["DetectionExpressionType"] = request.DetectionExpressionType
	}

	if !dara.IsNil(request.DetectionRuleDescription) {
		body["DetectionRuleDescription"] = request.DetectionRuleDescription
	}

	if !dara.IsNil(request.DetectionRuleName) {
		body["DetectionRuleName"] = request.DetectionRuleName
	}

	if !dara.IsNil(request.DetectionRuleStatus) {
		body["DetectionRuleStatus"] = request.DetectionRuleStatus
	}

	if !dara.IsNil(request.DetectionRuleTemplateId) {
		body["DetectionRuleTemplateId"] = request.DetectionRuleTemplateId
	}

	if !dara.IsNil(request.DetectionRuleTemplateVersion) {
		body["DetectionRuleTemplateVersion"] = request.DetectionRuleTemplateVersion
	}

	if !dara.IsNil(request.DetectionRuleType) {
		body["DetectionRuleType"] = request.DetectionRuleType
	}

	if !dara.IsNil(request.DetectionRules) {
		body["DetectionRules"] = request.DetectionRules
	}

	if !dara.IsNil(request.EntityMappings) {
		body["EntityMappings"] = request.EntityMappings
	}

	if !dara.IsNil(request.IncidentAggregationExpression) {
		body["IncidentAggregationExpression"] = request.IncidentAggregationExpression
	}

	if !dara.IsNil(request.IncidentAggregationType) {
		body["IncidentAggregationType"] = request.IncidentAggregationType
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.LogCategoryId) {
		body["LogCategoryId"] = request.LogCategoryId
	}

	if !dara.IsNil(request.LogSchemaId) {
		body["LogSchemaId"] = request.LogSchemaId
	}

	if !dara.IsNil(request.PlaybookParameters) {
		body["PlaybookParameters"] = request.PlaybookParameters
	}

	if !dara.IsNil(request.PlaybookUuid) {
		body["PlaybookUuid"] = request.PlaybookUuid
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.ScheduleBeginTime) {
		body["ScheduleBeginTime"] = request.ScheduleBeginTime
	}

	if !dara.IsNil(request.ScheduleExpression) {
		body["ScheduleExpression"] = request.ScheduleExpression
	}

	if !dara.IsNil(request.ScheduleMaxRetries) {
		body["ScheduleMaxRetries"] = request.ScheduleMaxRetries
	}

	if !dara.IsNil(request.ScheduleMaxTimeout) {
		body["ScheduleMaxTimeout"] = request.ScheduleMaxTimeout
	}

	if !dara.IsNil(request.ScheduleType) {
		body["ScheduleType"] = request.ScheduleType
	}

	if !dara.IsNil(request.ScheduleWindow) {
		body["ScheduleWindow"] = request.ScheduleWindow
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDetectionRule"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDetectionRuleResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an export task.
//
// @param request - CreateExportTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateExportTaskResponse
func (client *Client) CreateExportTaskWithContext(ctx context.Context, request *CreateExportTaskRequest, runtime *dara.RuntimeOptions) (_result *CreateExportTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ExportTaskParameter) {
		body["ExportTaskParameter"] = request.ExportTaskParameter
	}

	if !dara.IsNil(request.ExportTaskType) {
		body["ExportTaskType"] = request.ExportTaskType
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateExportTask"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateExportTaskResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates restricted user-side storage.
//
// Description:
//
// The JsonConfig request parameter is a highly complex JSON configuration. To help you configure it, we provide a utility class with specific configuration examples. For more information, see [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - CreateLogStoreRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateLogStoreResponse
func (client *Client) CreateLogStoreWithContext(ctx context.Context, request *CreateLogStoreRequest, runtime *dara.RuntimeOptions) (_result *CreateLogStoreResponse, _err error) {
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

	if !dara.IsNil(request.LogProjectName) {
		body["LogProjectName"] = request.LogProjectName
	}

	if !dara.IsNil(request.LogRegionId) {
		body["LogRegionId"] = request.LogRegionId
	}

	if !dara.IsNil(request.LogStoreName) {
		body["LogStoreName"] = request.LogStoreName
	}

	if !dara.IsNil(request.LogUserId) {
		body["LogUserId"] = request.LogUserId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateLogStore"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateLogStoreResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a normalization rule.
//
// Description:
//
// The request parameter JsonConfig is a complex JSON configuration. A supporting utility class is provided to assist with specific configuration examples. For more information, see [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param tmpReq - CreateNormalizationRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateNormalizationRuleResponse
func (client *Client) CreateNormalizationRuleWithContext(ctx context.Context, tmpReq *CreateNormalizationRuleRequest, runtime *dara.RuntimeOptions) (_result *CreateNormalizationRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateNormalizationRuleShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.NormalizationRuleIds) {
		request.NormalizationRuleIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.NormalizationRuleIds, dara.String("NormalizationRuleIds"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ExtendContentPacked) {
		body["ExtendContentPacked"] = request.ExtendContentPacked
	}

	if !dara.IsNil(request.ExtendFieldStoreMode) {
		body["ExtendFieldStoreMode"] = request.ExtendFieldStoreMode
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.NormalizationCategoryId) {
		body["NormalizationCategoryId"] = request.NormalizationCategoryId
	}

	if !dara.IsNil(request.NormalizationRuleDescription) {
		body["NormalizationRuleDescription"] = request.NormalizationRuleDescription
	}

	if !dara.IsNil(request.NormalizationRuleExpression) {
		body["NormalizationRuleExpression"] = request.NormalizationRuleExpression
	}

	if !dara.IsNil(request.NormalizationRuleFormat) {
		body["NormalizationRuleFormat"] = request.NormalizationRuleFormat
	}

	if !dara.IsNil(request.NormalizationRuleIdsShrink) {
		body["NormalizationRuleIds"] = request.NormalizationRuleIdsShrink
	}

	if !dara.IsNil(request.NormalizationRuleMode) {
		body["NormalizationRuleMode"] = request.NormalizationRuleMode
	}

	if !dara.IsNil(request.NormalizationRuleName) {
		body["NormalizationRuleName"] = request.NormalizationRuleName
	}

	if !dara.IsNil(request.NormalizationRuleType) {
		body["NormalizationRuleType"] = request.NormalizationRuleType
	}

	if !dara.IsNil(request.NormalizationRuleVersion) {
		body["NormalizationRuleVersion"] = request.NormalizationRuleVersion
	}

	if !dara.IsNil(request.NormalizationSchemaId) {
		body["NormalizationSchemaId"] = request.NormalizationSchemaId
	}

	if !dara.IsNil(request.NormalizationSecurityDomainId) {
		body["NormalizationSecurityDomainId"] = request.NormalizationSecurityDomainId
	}

	if !dara.IsNil(request.OrderField) {
		body["OrderField"] = request.OrderField
	}

	if !dara.IsNil(request.ProductId) {
		body["ProductId"] = request.ProductId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.VendorId) {
		body["VendorId"] = request.VendorId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateNormalizationRule"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateNormalizationRuleResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a data source.
//
// Description:
//
// The JsonConfig request parameter involves highly complex JSON configurations. To help you configure it, we provide a utility class with specific configuration examples. For more information, see [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - CreateNormalizationSchemaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateNormalizationSchemaResponse
func (client *Client) CreateNormalizationSchemaWithContext(ctx context.Context, request *CreateNormalizationSchemaRequest, runtime *dara.RuntimeOptions) (_result *CreateNormalizationSchemaResponse, _err error) {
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

	if !dara.IsNil(request.NormalizationCategoryId) {
		body["NormalizationCategoryId"] = request.NormalizationCategoryId
	}

	if !dara.IsNil(request.NormalizationFieldSource) {
		body["NormalizationFieldSource"] = request.NormalizationFieldSource
	}

	if !dara.IsNil(request.NormalizationFields) {
		body["NormalizationFields"] = request.NormalizationFields
	}

	if !dara.IsNil(request.NormalizationSchemaDescription) {
		body["NormalizationSchemaDescription"] = request.NormalizationSchemaDescription
	}

	if !dara.IsNil(request.NormalizationSchemaId) {
		body["NormalizationSchemaId"] = request.NormalizationSchemaId
	}

	if !dara.IsNil(request.NormalizationSchemaName) {
		body["NormalizationSchemaName"] = request.NormalizationSchemaName
	}

	if !dara.IsNil(request.NormalizationSchemaType) {
		body["NormalizationSchemaType"] = request.NormalizationSchemaType
	}

	if !dara.IsNil(request.NormalizationSecurityDomainId) {
		body["NormalizationSecurityDomainId"] = request.NormalizationSecurityDomainId
	}

	if !dara.IsNil(request.ProductId) {
		body["ProductId"] = request.ProductId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.TargetLogStore) {
		body["TargetLogStore"] = request.TargetLogStore
	}

	if !dara.IsNil(request.VendorId) {
		body["VendorId"] = request.VendorId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateNormalizationSchema"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateNormalizationSchemaResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a product.
//
// Description:
//
// The JsonConfig request parameter is a complex JSON configuration. To help you configure it, we provide a utility class with specific configuration examples. For more information, see [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - CreateProductRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateProductResponse
func (client *Client) CreateProductWithContext(ctx context.Context, request *CreateProductRequest, runtime *dara.RuntimeOptions) (_result *CreateProductResponse, _err error) {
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

	if !dara.IsNil(request.ProductName) {
		body["ProductName"] = request.ProductName
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.VendorName) {
		body["VendorName"] = request.VendorName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateProduct"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateProductResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates an automated response rule.
//
// Description:
//
// The JsonConfig request parameter is a complex JSON configuration. To help you configure it, a utility class with specific configuration examples is provided. For more information, refer to [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - CreateResponseRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateResponseRuleResponse
func (client *Client) CreateResponseRuleWithContext(ctx context.Context, request *CreateResponseRuleRequest, runtime *dara.RuntimeOptions) (_result *CreateResponseRuleResponse, _err error) {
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

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResponseActionConfig) {
		body["ResponseActionConfig"] = request.ResponseActionConfig
	}

	if !dara.IsNil(request.ResponseActionType) {
		body["ResponseActionType"] = request.ResponseActionType
	}

	if !dara.IsNil(request.ResponseExecutionCondition) {
		body["ResponseExecutionCondition"] = request.ResponseExecutionCondition
	}

	if !dara.IsNil(request.ResponseExecutionMode) {
		body["ResponseExecutionMode"] = request.ResponseExecutionMode
	}

	if !dara.IsNil(request.ResponseRuleName) {
		body["ResponseRuleName"] = request.ResponseRuleName
	}

	if !dara.IsNil(request.ResponseRulePriority) {
		body["ResponseRulePriority"] = request.ResponseRulePriority
	}

	if !dara.IsNil(request.ResponseRuleRemark) {
		body["ResponseRuleRemark"] = request.ResponseRuleRemark
	}

	if !dara.IsNil(request.ResponseTriggerType) {
		body["ResponseTriggerType"] = request.ResponseTriggerType
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.RoleType) {
		body["RoleType"] = request.RoleType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateResponseRule"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateResponseRuleResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a vendor.
//
// Description:
//
// Creates a vendor. Before you call this operation, make sure that you have purchased the Cloud SIEM service and have a valid order. If you have not purchased the service or the order has expired, the API returns the error "The order doesn\\"t exist or is expired.". Purchase or renew the service before you call this operation.
//
// @param request - CreateVendorRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateVendorResponse
func (client *Client) CreateVendorWithContext(ctx context.Context, request *CreateVendorRequest, runtime *dara.RuntimeOptions) (_result *CreateVendorResponse, _err error) {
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

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.VendorName) {
		body["VendorName"] = request.VendorName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateVendor"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateVendorResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a collector.
//
// @param request - DeleteDataConnectorRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDataConnectorResponse
func (client *Client) DeleteDataConnectorWithContext(ctx context.Context, request *DeleteDataConnectorRequest, runtime *dara.RuntimeOptions) (_result *DeleteDataConnectorResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DataConnectorId) {
		body["DataConnectorId"] = request.DataConnectorId
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDataConnector"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDataConnectorResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an ingestion policy.
//
// Description:
//
// Notification delivery is subject to frequency and time limits. Each user can receive up to two notifications per day between 08:00 and 20:00. No notifications are sent outside this time frame.
//
// @param request - DeleteDataIngestionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDataIngestionResponse
func (client *Client) DeleteDataIngestionWithContext(ctx context.Context, request *DeleteDataIngestionRequest, runtime *dara.RuntimeOptions) (_result *DeleteDataIngestionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DataIngestionId) {
		body["DataIngestionId"] = request.DataIngestionId
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDataIngestion"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDataIngestionResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a dataset.
//
// @param request - DeleteDataSetRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDataSetResponse
func (client *Client) DeleteDataSetWithContext(ctx context.Context, request *DeleteDataSetRequest, runtime *dara.RuntimeOptions) (_result *DeleteDataSetResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DataSetId) {
		body["DataSetId"] = request.DataSetId
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDataSet"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDataSetResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes dataset records.
//
// @param request - DeleteDataSetRecordRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDataSetRecordResponse
func (client *Client) DeleteDataSetRecordWithContext(ctx context.Context, request *DeleteDataSetRecordRequest, runtime *dara.RuntimeOptions) (_result *DeleteDataSetRecordResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DataSetId) {
		body["DataSetId"] = request.DataSetId
	}

	if !dara.IsNil(request.DataSetRecordIds) {
		body["DataSetRecordIds"] = request.DataSetRecordIds
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDataSetRecord"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDataSetRecordResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a data source.
//
// Description:
//
// Deletes a specified data source.
//
// Before you begin: The calling account must have a valid subscription to the SIEM data source management value-added service.
//
// @param request - DeleteDataSourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDataSourceResponse
func (client *Client) DeleteDataSourceWithContext(ctx context.Context, request *DeleteDataSourceRequest, runtime *dara.RuntimeOptions) (_result *DeleteDataSourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DataSourceId) {
		body["DataSourceId"] = request.DataSourceId
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDataSource"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDataSourceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a detection rule.
//
// @param request - DeleteDetectionRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDetectionRuleResponse
func (client *Client) DeleteDetectionRuleWithContext(ctx context.Context, request *DeleteDetectionRuleRequest, runtime *dara.RuntimeOptions) (_result *DeleteDetectionRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DetectionRuleId) {
		body["DetectionRuleId"] = request.DetectionRuleId
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDetectionRule"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDetectionRuleResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a Logstore.
//
// Description:
//
// Deletes a Logstore in a Simple Log Service project.
//
// Before you begin:
//
// - LogProjectName and LogStoreName are required parameters.
//
// - Only channel-type projects are supported. The project name format is aliyun-cloudsiem-channel-{user ID}-{region}. You can obtain the project name by calling ListLogProjects. Logstores in data-type projects cannot be deleted.
//
// - The target Logstore must have been created by calling CreateLogStore.
//
// @param request - DeleteLogStoreRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteLogStoreResponse
func (client *Client) DeleteLogStoreWithContext(ctx context.Context, request *DeleteLogStoreRequest, runtime *dara.RuntimeOptions) (_result *DeleteLogStoreResponse, _err error) {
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

	if !dara.IsNil(request.LogProjectName) {
		body["LogProjectName"] = request.LogProjectName
	}

	if !dara.IsNil(request.LogRegionId) {
		body["LogRegionId"] = request.LogRegionId
	}

	if !dara.IsNil(request.LogStoreName) {
		body["LogStoreName"] = request.LogStoreName
	}

	if !dara.IsNil(request.LogUserId) {
		body["LogUserId"] = request.LogUserId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteLogStore"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteLogStoreResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a normalization rule.
//
// Description:
//
// The JsonConfig request parameter involves complex JSON Configurations. We provide a utility class to help you with specific configuration examples. For more information, see [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - DeleteNormalizationRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteNormalizationRuleResponse
func (client *Client) DeleteNormalizationRuleWithContext(ctx context.Context, request *DeleteNormalizationRuleRequest, runtime *dara.RuntimeOptions) (_result *DeleteNormalizationRuleResponse, _err error) {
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

	if !dara.IsNil(request.NormalizationRuleId) {
		body["NormalizationRuleId"] = request.NormalizationRuleId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteNormalizationRule"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteNormalizationRuleResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a normalization rule version.
//
// Description:
//
// The JsonConfig request parameter is a complex JSON configuration. We provide a supporting utility class to help you with specific configuration examples. For more information, see [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - DeleteNormalizationRuleVersionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteNormalizationRuleVersionResponse
func (client *Client) DeleteNormalizationRuleVersionWithContext(ctx context.Context, request *DeleteNormalizationRuleVersionRequest, runtime *dara.RuntimeOptions) (_result *DeleteNormalizationRuleVersionResponse, _err error) {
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

	if !dara.IsNil(request.NormalizationRuleId) {
		body["NormalizationRuleId"] = request.NormalizationRuleId
	}

	if !dara.IsNil(request.NormalizationRuleVersion) {
		body["NormalizationRuleVersion"] = request.NormalizationRuleVersion
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteNormalizationRuleVersion"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteNormalizationRuleVersionResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a normalization schema.
//
// Description:
//
// The JsonConfig request parameter is a complex JSON configuration. A utility class is provided to help you configure it. For specific configuration examples, see [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - DeleteNormalizationSchemaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteNormalizationSchemaResponse
func (client *Client) DeleteNormalizationSchemaWithContext(ctx context.Context, request *DeleteNormalizationSchemaRequest, runtime *dara.RuntimeOptions) (_result *DeleteNormalizationSchemaResponse, _err error) {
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

	if !dara.IsNil(request.NormalizationSchemaId) {
		body["NormalizationSchemaId"] = request.NormalizationSchemaId
	}

	if !dara.IsNil(request.NormalizationSchemaType) {
		body["NormalizationSchemaType"] = request.NormalizationSchemaType
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteNormalizationSchema"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteNormalizationSchemaResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a product.
//
// Description:
//
// The JsonConfig request parameter involves complex JSON configurations. We provide a utility class to help with specific configuration examples. For more information, refer to [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - DeleteProductRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteProductResponse
func (client *Client) DeleteProductWithContext(ctx context.Context, request *DeleteProductRequest, runtime *dara.RuntimeOptions) (_result *DeleteProductResponse, _err error) {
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

	if !dara.IsNil(request.ProductId) {
		body["ProductId"] = request.ProductId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteProduct"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteProductResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes an automated response rule.
//
// Description:
//
// Notification delivery is subject to frequency and time limits. Each user can receive a maximum of two notifications per day between 08:00 and 20:00. No notifications are sent outside this time frame.
//
// @param request - DeleteResponseRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteResponseRuleResponse
func (client *Client) DeleteResponseRuleWithContext(ctx context.Context, request *DeleteResponseRuleRequest, runtime *dara.RuntimeOptions) (_result *DeleteResponseRuleResponse, _err error) {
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

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResponseRuleId) {
		body["ResponseRuleId"] = request.ResponseRuleId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteResponseRule"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteResponseRuleResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Deletes a vendor.
//
// Description:
//
// Notification delivery is subject to frequency and time limits. Each user can receive a maximum of two notifications per day between 08:00 and 20:00. No notifications are sent at other times.
//
// @param request - DeleteVendorRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteVendorResponse
func (client *Client) DeleteVendorWithContext(ctx context.Context, request *DeleteVendorRequest, runtime *dara.RuntimeOptions) (_result *DeleteVendorResponse, _err error) {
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

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.VendorId) {
		body["VendorId"] = request.VendorId
	}

	if !dara.IsNil(request.VendorName) {
		body["VendorName"] = request.VendorName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteVendor"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteVendorResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Stops the ingestion policy.
//
// Description:
//
// Notification sending is subject to frequency and time limits. Each user can receive a maximum of two notifications per day between 08:00 and 20:00, and no notifications are sent at other times.
//
// @param request - DisableDataIngestionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DisableDataIngestionResponse
func (client *Client) DisableDataIngestionWithContext(ctx context.Context, request *DisableDataIngestionRequest, runtime *dara.RuntimeOptions) (_result *DisableDataIngestionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DataIngestionId) {
		body["DataIngestionId"] = request.DataIngestionId
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DisableDataIngestion"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DisableDataIngestionResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Starts the access policy.
//
// Description:
//
// Notifications are subject to frequency and time limits. Each user can receive up to two notifications per day between 08:00 and 20:00. No notifications are sent outside this time frame.
//
// @param request - EnableDataIngestionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return EnableDataIngestionResponse
func (client *Client) EnableDataIngestionWithContext(ctx context.Context, request *EnableDataIngestionRequest, runtime *dara.RuntimeOptions) (_result *EnableDataIngestionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DataIngestionId) {
		body["DataIngestionId"] = request.DataIngestionId
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.ProductId) {
		body["ProductId"] = request.ProductId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("EnableDataIngestion"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &EnableDataIngestionResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Manually handles alerts in batches.
//
// Description:
//
// The JsonConfig request parameter is a highly complex JSON configuration. A supporting utility class is provided to help with specific configuration examples. For more information, see [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - ExecuteAutoDisposeRecordsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExecuteAutoDisposeRecordsResponse
func (client *Client) ExecuteAutoDisposeRecordsWithContext(ctx context.Context, request *ExecuteAutoDisposeRecordsRequest, runtime *dara.RuntimeOptions) (_result *ExecuteAutoDisposeRecordsResponse, _err error) {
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

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.SelectedEntityList) {
		bodyFlat["SelectedEntityList"] = request.SelectedEntityList
	}

	if !dara.IsNil(request.UnSelectedEntityList) {
		bodyFlat["UnSelectedEntityList"] = request.UnSelectedEntityList
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ExecuteAutoDisposeRecords"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ExecuteAutoDisposeRecordsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Executes a data query.
//
// Description:
//
// The JsonConfig request parameter is a complex JSON configuration. A supporting utility class is provided to help with specific configuration examples. For more information, refer to [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - ExecuteLogQueryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExecuteLogQueryResponse
func (client *Client) ExecuteLogQueryWithContext(ctx context.Context, request *ExecuteLogQueryRequest, runtime *dara.RuntimeOptions) (_result *ExecuteLogQueryResponse, _err error) {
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

	if !dara.IsNil(request.ExtendContentPacked) {
		body["ExtendContentPacked"] = request.ExtendContentPacked
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.LogCondition) {
		body["LogCondition"] = request.LogCondition
	}

	if !dara.IsNil(request.LogProjectName) {
		body["LogProjectName"] = request.LogProjectName
	}

	if !dara.IsNil(request.LogQuery) {
		body["LogQuery"] = request.LogQuery
	}

	if !dara.IsNil(request.LogRegionId) {
		body["LogRegionId"] = request.LogRegionId
	}

	if !dara.IsNil(request.LogStoreName) {
		body["LogStoreName"] = request.LogStoreName
	}

	if !dara.IsNil(request.LogUserId) {
		body["LogUserId"] = request.LogUserId
	}

	if !dara.IsNil(request.NormalizationSchemaId) {
		body["NormalizationSchemaId"] = request.NormalizationSchemaId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.StartTime) {
		body["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ExecuteLogQuery"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ExecuteLogQueryResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a version upgrade.
//
// Description:
//
// The JsonConfig input parameter is a complex JSON configuration string. We provide a utility class to help with specific configuration examples. For more information, see [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// ### Before you begin
//
// 1. Before calling this operation, ensure that a pending upgrade order exists (created through the Alibaba Cloud Management Console or a business flow).
//
// 2. Call ListUpgradeItems to view the items that can be upgraded, and call CheckUpgradeItem to perform a dry run.
//
// 3. If no items can be upgraded, the API returns an error.
//
// @param request - ExecuteUpgradeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ExecuteUpgradeResponse
func (client *Client) ExecuteUpgradeWithContext(ctx context.Context, request *ExecuteUpgradeRequest, runtime *dara.RuntimeOptions) (_result *ExecuteUpgradeResponse, _err error) {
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

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ExecuteUpgrade"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ExecuteUpgradeResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of an alert.
//
// Description:
//
// The JsonConfig request parameter is a highly complex JSON configuration. To help you configure it, we provide a utility class with specific configuration examples. For more information, see [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - GetAlertRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAlertResponse
func (client *Client) GetAlertWithContext(ctx context.Context, request *GetAlertRequest, runtime *dara.RuntimeOptions) (_result *GetAlertResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AlertUuid) {
		body["AlertUuid"] = request.AlertUuid
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.RoleType) {
		body["RoleType"] = request.RoleType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAlert"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAlertResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the automatic disposal configuration for users.
//
// Description:
//
// The request parameter JsonConfig is a highly complex JSON configuration. To simplify this, we provide a utility class for specific configuration examples. For more information, refer to [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - GetAutoDisposeConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetAutoDisposeConfigResponse
func (client *Client) GetAutoDisposeConfigWithContext(ctx context.Context, request *GetAutoDisposeConfigRequest, runtime *dara.RuntimeOptions) (_result *GetAutoDisposeConfigResponse, _err error) {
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

	if !dara.IsNil(request.ProductCode) {
		body["ProductCode"] = request.ProductCode
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetAutoDisposeConfig"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetAutoDisposeConfigResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the metadata, status, configuration, and historical summary of a specified security operations agent session.
//
// Description:
//
// Queries a specified security operations agent session.
//
// @param request - GetCopilotConversationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCopilotConversationResponse
func (client *Client) GetCopilotConversationWithContext(ctx context.Context, request *GetCopilotConversationRequest, runtime *dara.RuntimeOptions) (_result *GetCopilotConversationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ConversationId) {
		body["ConversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TraceId) {
		body["TraceId"] = request.TraceId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetCopilotConversation"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCopilotConversationResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the status of a security operations agent conversation turn.
//
// Description:
//
// Queries a specified security operations agent conversation turn. Before calling this operation, call CreateCopilotConversation to create a session and obtain the ConversationId, and then call CreateCopilotChat to initiate a conversation and obtain the TurnId.
//
// @param request - GetCopilotTurnRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCopilotTurnResponse
func (client *Client) GetCopilotTurnWithContext(ctx context.Context, request *GetCopilotTurnRequest, runtime *dara.RuntimeOptions) (_result *GetCopilotTurnResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ConversationId) {
		body["ConversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TraceId) {
		body["TraceId"] = request.TraceId
	}

	if !dara.IsNil(request.TurnId) {
		body["TurnId"] = request.TurnId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetCopilotTurn"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCopilotTurnResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of the security operations agent conversation turn based on the conversation ID and client message ID.
//
// Description:
//
// Queries the security operations agent conversation turn based on the client message ID. Before calling this operation, call CreateCopilotConversation to create a conversation and then call CreateCopilotChat to initiate the conversation. The ClientMessageId is specified by the client when initiating the conversation.
//
// @param request - GetCopilotTurnByClientMessageIdRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetCopilotTurnByClientMessageIdResponse
func (client *Client) GetCopilotTurnByClientMessageIdWithContext(ctx context.Context, request *GetCopilotTurnByClientMessageIdRequest, runtime *dara.RuntimeOptions) (_result *GetCopilotTurnByClientMessageIdResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientMessageId) {
		body["ClientMessageId"] = request.ClientMessageId
	}

	if !dara.IsNil(request.ConversationId) {
		body["ConversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TraceId) {
		body["TraceId"] = request.TraceId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetCopilotTurnByClientMessageId"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetCopilotTurnByClientMessageIdResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the data batch ingestion configuration.
//
// Description:
//
// The input parameter JsonConfig is a complex JSON configuration string. We provide a utility class to help with specific configuration examples. For more information, refer to [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - GetDataBatchIngestionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDataBatchIngestionResponse
func (client *Client) GetDataBatchIngestionWithContext(ctx context.Context, request *GetDataBatchIngestionRequest, runtime *dara.RuntimeOptions) (_result *GetDataBatchIngestionResponse, _err error) {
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

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDataBatchIngestion"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDataBatchIngestionResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of a data connector.
//
// Description:
//
// Notifications are subject to frequency and time limits. Each user can receive a maximum of two notifications per day between 08:00 and 20:00. No notifications are sent at other times.
//
// @param request - GetDataConnectorRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDataConnectorResponse
func (client *Client) GetDataConnectorWithContext(ctx context.Context, request *GetDataConnectorRequest, runtime *dara.RuntimeOptions) (_result *GetDataConnectorResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DataConnectorId) {
		body["DataConnectorId"] = request.DataConnectorId
	}

	if !dara.IsNil(request.DataConnectorName) {
		body["DataConnectorName"] = request.DataConnectorName
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDataConnector"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDataConnectorResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the details of a data ingestion.
//
// Description:
//
// Queries the details of a data ingestion based on the data ingestion ID.
//
// @param request - GetDataIngestionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDataIngestionResponse
func (client *Client) GetDataIngestionWithContext(ctx context.Context, request *GetDataIngestionRequest, runtime *dara.RuntimeOptions) (_result *GetDataIngestionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DataIngestionId) {
		body["DataIngestionId"] = request.DataIngestionId
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDataIngestion"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDataIngestionResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of user logs in log management.
//
// Description:
//
// Queries the log storage region, project, capacity, Logstore, and multi-account delivery settings of the current account. Before updating the multi-account configuration, read Data.DeliverySettings.ConfigurationVersion and TargetProject, and pass them to the write API as is. The capacity is measured in GB, and the TTL is measured in days. The account UID in DeliverySettings is a string. If reading optional delivery settings fails, the cause is returned in DeliverySettingsError, and other storage information is still returned.
//
// @param request - GetDataStorageRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDataStorageResponse
func (client *Client) GetDataStorageWithContext(ctx context.Context, request *GetDataStorageRequest, runtime *dara.RuntimeOptions) (_result *GetDataStorageResponse, _err error) {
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

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.WithAutoKeyDetect) {
		body["WithAutoKeyDetect"] = request.WithAutoKeyDetect
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDataStorage"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDataStorageResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the counts of detection rules.
//
// @param request - GetDetectionStatisticRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDetectionStatisticResponse
func (client *Client) GetDetectionStatisticWithContext(ctx context.Context, request *GetDetectionStatisticRequest, runtime *dara.RuntimeOptions) (_result *GetDetectionStatisticResponse, _err error) {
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

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDetectionStatistic"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDetectionStatisticResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the progress of an export task.
//
// @param request - GetExportTaskRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetExportTaskResponse
func (client *Client) GetExportTaskWithContext(ctx context.Context, request *GetExportTaskRequest, runtime *dara.RuntimeOptions) (_result *GetExportTaskResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ExportId) {
		body["ExportId"] = request.ExportId
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetExportTask"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetExportTaskResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the global configuration value of the current account by configuration item name.
//
// Description:
//
// To modify a configuration, first read the current configuration value, confirm the fields to modify, and then call UpdateGlobalConfig.
//
// @param request - GetGlobalConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetGlobalConfigResponse
func (client *Client) GetGlobalConfigWithContext(ctx context.Context, request *GetGlobalConfigRequest, runtime *dara.RuntimeOptions) (_result *GetGlobalConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.GlobalConfigName) {
		body["GlobalConfigName"] = request.GlobalConfigName
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetGlobalConfig"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetGlobalConfigResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the details of an event.
//
// Description:
//
// The JsonConfig request parameter is a complex JSON configuration. We provide a supporting utility class to help with specific configuration examples. For more information, refer to [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - GetIncidentRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetIncidentResponse
func (client *Client) GetIncidentWithContext(ctx context.Context, request *GetIncidentRequest, runtime *dara.RuntimeOptions) (_result *GetIncidentResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.IncidentUuid) {
		body["IncidentUuid"] = request.IncidentUuid
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetIncident"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetIncidentResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the AI investigation details of a specified event, including the report identifiers, investigation time, judgment category, summary, conclusion, and report content.
//
// Description:
//
// Queries the generated AI investigation results for a specified event. You can first call ListIncidentInvestigations to obtain the report ID or display ID, and then call this operation to query the details.
//
// The query priority is as follows:
//
// 1. If IncidentInvestigationId is specified, the query is performed by report ID.
//
// 2. If the report ID is not specified but IncidentInvestigationDisplayId is specified, the query is performed by display ID.
//
// 3. If neither identifier is specified, the most recent successfully completed investigation result for the event corresponding to IncidentUuid is returned, sorted in descending order by investigation end time.
//
// If no matching investigation record is found, IncidentInvestigation is empty.
//
// IncidentInvestigationStatus indicates the judgment category in the report. Both IncidentInvestigationReport and IncidentInvestigationOutput are JSON-formatted strings. You must parse them in JSON format before using their fields. Internal fields may change with report versions, and callers must be compatible with missing fields. The examples show only part of the report content.
//
// @param request - GetIncidentInvestigationRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetIncidentInvestigationResponse
func (client *Client) GetIncidentInvestigationWithContext(ctx context.Context, request *GetIncidentInvestigationRequest, runtime *dara.RuntimeOptions) (_result *GetIncidentInvestigationResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.IncidentInvestigationDisplayId) {
		body["IncidentInvestigationDisplayId"] = request.IncidentInvestigationDisplayId
	}

	if !dara.IsNil(request.IncidentInvestigationId) {
		body["IncidentInvestigationId"] = request.IncidentInvestigationId
	}

	if !dara.IsNil(request.IncidentUuid) {
		body["IncidentUuid"] = request.IncidentUuid
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetIncidentInvestigation"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetIncidentInvestigationResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves log credentials.
//
// Description:
//
// The JsonConfig request parameter contains highly complex JSON configurations. We provide a supporting utility class to assist with specific configuration examples. For more information, refer to [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - GetLogTicketRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetLogTicketResponse
func (client *Client) GetLogTicketWithContext(ctx context.Context, request *GetLogTicketRequest, runtime *dara.RuntimeOptions) (_result *GetLogTicketResponse, _err error) {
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

	if !dara.IsNil(request.LogUserId) {
		body["LogUserId"] = request.LogUserId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetLogTicket"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetLogTicketResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves normalization rule information.
//
// Description:
//
// The request parameter JsonConfig involves highly complex JSON configurations. To help you configure it, we provide a utility class with specific configuration examples. For more information, refer to [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - GetNormalizationRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetNormalizationRuleResponse
func (client *Client) GetNormalizationRuleWithContext(ctx context.Context, request *GetNormalizationRuleRequest, runtime *dara.RuntimeOptions) (_result *GetNormalizationRuleResponse, _err error) {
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

	if !dara.IsNil(request.NormalizationRuleId) {
		body["NormalizationRuleId"] = request.NormalizationRuleId
	}

	if !dara.IsNil(request.NormalizationSecurityDomainId) {
		body["NormalizationSecurityDomainId"] = request.NormalizationSecurityDomainId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetNormalizationRule"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetNormalizationRuleResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the version information of a normalization rule.
//
// Description:
//
// The JsonConfig request parameter involves highly complex JSON Configurations. To help you configure it, we provide a supporting utility class with specific configuration examples. For more information, refer to [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - GetNormalizationRuleVersionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetNormalizationRuleVersionResponse
func (client *Client) GetNormalizationRuleVersionWithContext(ctx context.Context, request *GetNormalizationRuleVersionRequest, runtime *dara.RuntimeOptions) (_result *GetNormalizationRuleVersionResponse, _err error) {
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

	if !dara.IsNil(request.NormalizationRuleId) {
		body["NormalizationRuleId"] = request.NormalizationRuleId
	}

	if !dara.IsNil(request.NormalizationRuleVersion) {
		body["NormalizationRuleVersion"] = request.NormalizationRuleVersion
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetNormalizationRuleVersion"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetNormalizationRuleVersionResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the normalized schema.
//
// Description:
//
// The JsonConfig request parameter is a complex JSON configuration. We provide a utility class to assist with specific configuration examples. For more information, see [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - GetNormalizationSchemaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetNormalizationSchemaResponse
func (client *Client) GetNormalizationSchemaWithContext(ctx context.Context, request *GetNormalizationSchemaRequest, runtime *dara.RuntimeOptions) (_result *GetNormalizationSchemaResponse, _err error) {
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

	if !dara.IsNil(request.NormalizationSchemaId) {
		body["NormalizationSchemaId"] = request.NormalizationSchemaId
	}

	if !dara.IsNil(request.NormalizationSchemaType) {
		body["NormalizationSchemaType"] = request.NormalizationSchemaType
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetNormalizationSchema"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetNormalizationSchemaResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the list of resources required to configure data ingestion based on the resource type and query conditions.
//
// Description:
//
// For example, set RemoteConfigType to oss_regions to retrieve the list of OSS regions, and then set it to oss_buckets and specify the target region in RemoteConfigParameter to query the buckets in that region.
//
// @param request - GetRemoteConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetRemoteConfigResponse
func (client *Client) GetRemoteConfigWithContext(ctx context.Context, request *GetRemoteConfigRequest, runtime *dara.RuntimeOptions) (_result *GetRemoteConfigResponse, _err error) {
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

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RemoteConfigParameter) {
		body["RemoteConfigParameter"] = request.RemoteConfigParameter
	}

	if !dara.IsNil(request.RemoteConfigType) {
		body["RemoteConfigType"] = request.RemoteConfigType
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetRemoteConfig"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetRemoteConfigResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the count of automated response rules.
//
// Description:
//
// Notifications are subject to frequency and time restrictions.
//
// Each user can receive a maximum of two notifications per day between 08:00 and 20:00. No notifications are sent outside this time range.
//
// @param request - GetResponseRuleStatisticRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetResponseRuleStatisticResponse
func (client *Client) GetResponseRuleStatisticWithContext(ctx context.Context, request *GetResponseRuleStatisticRequest, runtime *dara.RuntimeOptions) (_result *GetResponseRuleStatisticResponse, _err error) {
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

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.RoleType) {
		body["RoleType"] = request.RoleType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetResponseRuleStatistic"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetResponseRuleStatisticResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves user information.
//
// Description:
//
// The input parameter JsonConfig is a complex JSON configuration. A utility class is provided to help with specific configuration examples. For more information, refer to [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - GetUserConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetUserConfigResponse
func (client *Client) GetUserConfigWithContext(ctx context.Context, request *GetUserConfigRequest, runtime *dara.RuntimeOptions) (_result *GetUserConfigResponse, _err error) {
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

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetUserConfig"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetUserConfigResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of alert groups.
//
// Description:
//
// The JsonConfig request parameter involves complex JSON configurations. We provide a supporting utility class to assist with specific configuration examples. For more information, see [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - ListAlertAggregationsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAlertAggregationsResponse
func (client *Client) ListAlertAggregationsWithContext(ctx context.Context, request *ListAlertAggregationsRequest, runtime *dara.RuntimeOptions) (_result *ListAlertAggregationsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AggregationType) {
		body["AggregationType"] = request.AggregationType
	}

	if !dara.IsNil(request.EndTime) {
		body["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PageNumber) {
		body["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.QueryCondition) {
		body["QueryCondition"] = request.QueryCondition
	}

	if !dara.IsNil(request.QueryViewId) {
		body["QueryViewId"] = request.QueryViewId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.RoleType) {
		body["RoleType"] = request.RoleType
	}

	if !dara.IsNil(request.StartTime) {
		body["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAlertAggregations"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAlertAggregationsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of alerts.
//
// Description:
//
// The input parameter JsonConfig is a complex JSON Configurations. We provide a utility class with configuration examples to help you get started. For more information, refer to [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// ### Before you begin
//
// Before invoking this operation, ensure that Cloud SIEM storage resources (the alert-record Logstore in the Simple Log Service project) are activated. Invoke GetDataStorage to check the storage status. If storage is not activated, purchase SIEM storage first. Otherwise, the invocation will fail.
//
// @param request - ListAlertsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAlertsResponse
func (client *Client) ListAlertsWithContext(ctx context.Context, request *ListAlertsRequest, runtime *dara.RuntimeOptions) (_result *ListAlertsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AlertLevel) {
		body["AlertLevel"] = request.AlertLevel
	}

	if !dara.IsNil(request.AlertUuid) {
		body["AlertUuid"] = request.AlertUuid
	}

	if !dara.IsNil(request.EndTime) {
		body["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.OrderDirection) {
		body["OrderDirection"] = request.OrderDirection
	}

	if !dara.IsNil(request.OrderFieldName) {
		body["OrderFieldName"] = request.OrderFieldName
	}

	if !dara.IsNil(request.PageNumber) {
		body["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.QueryCondition) {
		body["QueryCondition"] = request.QueryCondition
	}

	if !dara.IsNil(request.QueryViewId) {
		body["QueryViewId"] = request.QueryViewId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.RoleType) {
		body["RoleType"] = request.RoleType
	}

	if !dara.IsNil(request.StartTime) {
		body["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAlerts"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAlertsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the list of AI decision-making entities.
//
// Description:
//
// Notifications are subject to frequency and time restrictions. Each user can receive a maximum of two notifications per day between 08:00 and 20:00. No notifications are sent outside this time range.
//
// @param tmpReq - ListAutoDisposeEntitiesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAutoDisposeEntitiesResponse
func (client *Client) ListAutoDisposeEntitiesWithContext(ctx context.Context, tmpReq *ListAutoDisposeEntitiesRequest, runtime *dara.RuntimeOptions) (_result *ListAutoDisposeEntitiesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListAutoDisposeEntitiesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.AutoDisposeRecordIds) {
		request.AutoDisposeRecordIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.AutoDisposeRecordIds, dara.String("AutoDisposeRecordIds"), dara.String("simple"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AutoDisposeRecordIdsShrink) {
		body["AutoDisposeRecordIds"] = request.AutoDisposeRecordIdsShrink
	}

	if !dara.IsNil(request.CurrentPage) {
		body["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.DataSourceType) {
		body["DataSourceType"] = request.DataSourceType
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Uuid) {
		body["Uuid"] = request.Uuid
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAutoDisposeEntities"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAutoDisposeEntitiesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paged query to retrieve persisted visible messages in a specified security operations agent session, allowing control over the sorting direction during paging.
//
// Description:
//
// Queries the message list of a specified security operations agent conversation.
//
// @param request - ListCopilotMessagesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListCopilotMessagesResponse
func (client *Client) ListCopilotMessagesWithContext(ctx context.Context, request *ListCopilotMessagesRequest, runtime *dara.RuntimeOptions) (_result *ListCopilotMessagesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Ascending) {
		body["Ascending"] = request.Ascending
	}

	if !dara.IsNil(request.ConversationId) {
		body["ConversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TraceId) {
		body["TraceId"] = request.TraceId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListCopilotMessages"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListCopilotMessagesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paging query to retrieve data connectors.
//
// @param tmpReq - ListDataConnectorsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDataConnectorsResponse
func (client *Client) ListDataConnectorsWithContext(ctx context.Context, tmpReq *ListDataConnectorsRequest, runtime *dara.RuntimeOptions) (_result *ListDataConnectorsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListDataConnectorsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.DataConnectorIds) {
		request.DataConnectorIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DataConnectorIds, dara.String("DataConnectorIds"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DataConnectorIdsShrink) {
		body["DataConnectorIds"] = request.DataConnectorIdsShrink
	}

	if !dara.IsNil(request.DataConnectorName) {
		body["DataConnectorName"] = request.DataConnectorName
	}

	if !dara.IsNil(request.DataConnectorStatus) {
		body["DataConnectorStatus"] = request.DataConnectorStatus
	}

	if !dara.IsNil(request.DataConnectorType) {
		body["DataConnectorType"] = request.DataConnectorType
	}

	if !dara.IsNil(request.DestDataSourceId) {
		body["DestDataSourceId"] = request.DestDataSourceId
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.OrderField) {
		body["OrderField"] = request.OrderField
	}

	if !dara.IsNil(request.OrderType) {
		body["OrderType"] = request.OrderType
	}

	if !dara.IsNil(request.PageNumber) {
		body["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.SlsIngestionJobName) {
		body["SlsIngestionJobName"] = request.SlsIngestionJobName
	}

	if !dara.IsNil(request.SrcDataType) {
		body["SrcDataType"] = request.SrcDataType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDataConnectors"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDataConnectorsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries data ingestion templates.
//
// Description:
//
// Notifications are subject to frequency and time limits. Each user can receive a maximum of two notifications per day between 08:00 and 20:00. No notifications are sent at other times.
//
// @param request - ListDataIngestionTemplatesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDataIngestionTemplatesResponse
func (client *Client) ListDataIngestionTemplatesWithContext(ctx context.Context, request *ListDataIngestionTemplatesRequest, runtime *dara.RuntimeOptions) (_result *ListDataIngestionTemplatesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DataIngestionTemplateStatus) {
		body["DataIngestionTemplateStatus"] = request.DataIngestionTemplateStatus
	}

	if !dara.IsNil(request.DataSourceTemplateIds) {
		body["DataSourceTemplateIds"] = request.DataSourceTemplateIds
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.PageNumber) {
		body["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ProductId) {
		body["ProductId"] = request.ProductId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDataIngestionTemplates"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDataIngestionTemplatesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of data ingestion policies.
//
// Description:
//
// Notification delivery is subject to frequency and time limits.
//
// Each user can receive a maximum of two notifications per day between 08:00 and 20:00. No notifications are sent outside this time frame.
//
// @param tmpReq - ListDataIngestionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDataIngestionsResponse
func (client *Client) ListDataIngestionsWithContext(ctx context.Context, tmpReq *ListDataIngestionsRequest, runtime *dara.RuntimeOptions) (_result *ListDataIngestionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListDataIngestionsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.DataIngestionIds) {
		request.DataIngestionIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DataIngestionIds, dara.String("DataIngestionIds"), dara.String("simple"))
	}

	if !dara.IsNil(tmpReq.DataIngestionTemplateIds) {
		request.DataIngestionTemplateIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DataIngestionTemplateIds, dara.String("DataIngestionTemplateIds"), dara.String("simple"))
	}

	if !dara.IsNil(tmpReq.NormalizationSchemaIds) {
		request.NormalizationSchemaIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.NormalizationSchemaIds, dara.String("NormalizationSchemaIds"), dara.String("simple"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DataIngestionIdsShrink) {
		body["DataIngestionIds"] = request.DataIngestionIdsShrink
	}

	if !dara.IsNil(request.DataIngestionStatus) {
		body["DataIngestionStatus"] = request.DataIngestionStatus
	}

	if !dara.IsNil(request.DataIngestionTemplateIdsShrink) {
		body["DataIngestionTemplateIds"] = request.DataIngestionTemplateIdsShrink
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.NormalizationSchemaIdsShrink) {
		body["NormalizationSchemaIds"] = request.NormalizationSchemaIdsShrink
	}

	if !dara.IsNil(request.ProductId) {
		body["ProductId"] = request.ProductId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDataIngestions"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDataIngestionsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of dataset records.
//
// @param request - ListDataSetRecordsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDataSetRecordsResponse
func (client *Client) ListDataSetRecordsWithContext(ctx context.Context, request *ListDataSetRecordsRequest, runtime *dara.RuntimeOptions) (_result *ListDataSetRecordsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DataSetId) {
		body["DataSetId"] = request.DataSetId
	}

	if !dara.IsNil(request.DataSetRecordId) {
		body["DataSetRecordId"] = request.DataSetRecordId
	}

	if !dara.IsNil(request.Filter) {
		body["Filter"] = request.Filter
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Order) {
		body["Order"] = request.Order
	}

	if !dara.IsNil(request.OrderField) {
		body["OrderField"] = request.OrderField
	}

	if !dara.IsNil(request.PageNumber) {
		body["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDataSetRecords"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDataSetRecordsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the list of data sets.
//
// @param tmpReq - ListDataSetsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDataSetsResponse
func (client *Client) ListDataSetsWithContext(ctx context.Context, tmpReq *ListDataSetsRequest, runtime *dara.RuntimeOptions) (_result *ListDataSetsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListDataSetsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.DataSetIds) {
		request.DataSetIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DataSetIds, dara.String("DataSetIds"), dara.String("simple"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DataSetId) {
		body["DataSetId"] = request.DataSetId
	}

	if !dara.IsNil(request.DataSetIdsShrink) {
		body["DataSetIds"] = request.DataSetIdsShrink
	}

	if !dara.IsNil(request.DataSetName) {
		body["DataSetName"] = request.DataSetName
	}

	if !dara.IsNil(request.DataSetStatus) {
		body["DataSetStatus"] = request.DataSetStatus
	}

	if !dara.IsNil(request.DataSetType) {
		body["DataSetType"] = request.DataSetType
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.OrderDirection) {
		body["OrderDirection"] = request.OrderDirection
	}

	if !dara.IsNil(request.OrderFieldName) {
		body["OrderFieldName"] = request.OrderFieldName
	}

	if !dara.IsNil(request.PageNumber) {
		body["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDataSets"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDataSetsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries datasource templates.
//
// Description:
//
// Notifications are subject to frequency and time limits. Each user can receive a maximum of two notifications per day between 08:00 and 20:00, and no notifications are sent at other times.
//
// @param tmpReq - ListDataSourceTemplatesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDataSourceTemplatesResponse
func (client *Client) ListDataSourceTemplatesWithContext(ctx context.Context, tmpReq *ListDataSourceTemplatesRequest, runtime *dara.RuntimeOptions) (_result *ListDataSourceTemplatesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListDataSourceTemplatesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.DataSourceTemplateIds) {
		request.DataSourceTemplateIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DataSourceTemplateIds, dara.String("DataSourceTemplateIds"), dara.String("simple"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DataSourceTemplateIdsShrink) {
		body["DataSourceTemplateIds"] = request.DataSourceTemplateIdsShrink
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.PageNumber) {
		body["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDataSourceTemplates"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDataSourceTemplatesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of data sources.
//
// Description:
//
// Notification delivery is subject to frequency and time limits. Each user can receive a maximum of two notifications per day between 08:00 and 20:00. No notifications are sent outside this time frame.
//
// @param tmpReq - ListDataSourcesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDataSourcesResponse
func (client *Client) ListDataSourcesWithContext(ctx context.Context, tmpReq *ListDataSourcesRequest, runtime *dara.RuntimeOptions) (_result *ListDataSourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListDataSourcesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.DataSourceIds) {
		request.DataSourceIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DataSourceIds, dara.String("DataSourceIds"), dara.String("simple"))
	}

	if !dara.IsNil(tmpReq.DataSourceTemplateIds) {
		request.DataSourceTemplateIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DataSourceTemplateIds, dara.String("DataSourceTemplateIds"), dara.String("simple"))
	}

	if !dara.IsNil(tmpReq.LogUserIds) {
		request.LogUserIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.LogUserIds, dara.String("LogUserIds"), dara.String("simple"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.DataSourceFrom) {
		body["DataSourceFrom"] = request.DataSourceFrom
	}

	if !dara.IsNil(request.DataSourceIdsShrink) {
		body["DataSourceIds"] = request.DataSourceIdsShrink
	}

	if !dara.IsNil(request.DataSourceName) {
		body["DataSourceName"] = request.DataSourceName
	}

	if !dara.IsNil(request.DataSourceStatus) {
		body["DataSourceStatus"] = request.DataSourceStatus
	}

	if !dara.IsNil(request.DataSourceStoreStatus) {
		body["DataSourceStoreStatus"] = request.DataSourceStoreStatus
	}

	if !dara.IsNil(request.DataSourceTemplateIdsShrink) {
		body["DataSourceTemplateIds"] = request.DataSourceTemplateIdsShrink
	}

	if !dara.IsNil(request.DataSourceType) {
		body["DataSourceType"] = request.DataSourceType
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.LogProjectName) {
		body["LogProjectName"] = request.LogProjectName
	}

	if !dara.IsNil(request.LogRegionId) {
		body["LogRegionId"] = request.LogRegionId
	}

	if !dara.IsNil(request.LogStoreName) {
		body["LogStoreName"] = request.LogStoreName
	}

	if !dara.IsNil(request.LogUserIdsShrink) {
		body["LogUserIds"] = request.LogUserIdsShrink
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.Order) {
		body["Order"] = request.Order
	}

	if !dara.IsNil(request.OrderField) {
		body["OrderField"] = request.OrderField
	}

	if !dara.IsNil(request.PageNumber) {
		body["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDataSources"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDataSourcesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of detection rules.
//
// Description:
//
// Notifications are subject to frequency and time limits.
//
// Each user can receive a maximum of two notifications per day between 08:00 and 20:00. No notifications are sent at other times.
//
// @param tmpReq - ListDetectionRulesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDetectionRulesResponse
func (client *Client) ListDetectionRulesWithContext(ctx context.Context, tmpReq *ListDetectionRulesRequest, runtime *dara.RuntimeOptions) (_result *ListDetectionRulesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListDetectionRulesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.DetectionRuleIds) {
		request.DetectionRuleIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DetectionRuleIds, dara.String("DetectionRuleIds"), dara.String("simple"))
	}

	if !dara.IsNil(tmpReq.LogSchemaIds) {
		request.LogSchemaIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.LogSchemaIds, dara.String("LogSchemaIds"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AlertAttCk) {
		body["AlertAttCk"] = request.AlertAttCk
	}

	if !dara.IsNil(request.AlertLevel) {
		body["AlertLevel"] = request.AlertLevel
	}

	if !dara.IsNil(request.AlertTacticId) {
		body["AlertTacticId"] = request.AlertTacticId
	}

	if !dara.IsNil(request.AlertType) {
		body["AlertType"] = request.AlertType
	}

	if !dara.IsNil(request.DetectionExpressionType) {
		body["DetectionExpressionType"] = request.DetectionExpressionType
	}

	if !dara.IsNil(request.DetectionRuleId) {
		body["DetectionRuleId"] = request.DetectionRuleId
	}

	if !dara.IsNil(request.DetectionRuleIdsShrink) {
		body["DetectionRuleIds"] = request.DetectionRuleIdsShrink
	}

	if !dara.IsNil(request.DetectionRuleName) {
		body["DetectionRuleName"] = request.DetectionRuleName
	}

	if !dara.IsNil(request.DetectionRuleStatus) {
		body["DetectionRuleStatus"] = request.DetectionRuleStatus
	}

	if !dara.IsNil(request.DetectionRuleType) {
		body["DetectionRuleType"] = request.DetectionRuleType
	}

	if !dara.IsNil(request.IncidentAggregationType) {
		body["IncidentAggregationType"] = request.IncidentAggregationType
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.LogCategoryId) {
		body["LogCategoryId"] = request.LogCategoryId
	}

	if !dara.IsNil(request.LogSchemaId) {
		body["LogSchemaId"] = request.LogSchemaId
	}

	if !dara.IsNil(request.LogSchemaIdsShrink) {
		body["LogSchemaIds"] = request.LogSchemaIdsShrink
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.OrderDirection) {
		body["OrderDirection"] = request.OrderDirection
	}

	if !dara.IsNil(request.OrderFieldName) {
		body["OrderFieldName"] = request.OrderFieldName
	}

	if !dara.IsNil(request.PageNumber) {
		body["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDetectionRules"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDetectionRulesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the successfully completed AI investigation records for a specified incident, including the investigation time, evaluation category, summary, and conclusion.
//
// Description:
//
// The investigation records are sorted in descending order of execution end time, and a maximum of the latest 100 records are returned. The current query does not use page numbers or pagination tokens for pagination.
//
// @param request - ListIncidentInvestigationsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListIncidentInvestigationsResponse
func (client *Client) ListIncidentInvestigationsWithContext(ctx context.Context, request *ListIncidentInvestigationsRequest, runtime *dara.RuntimeOptions) (_result *ListIncidentInvestigationsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.IncidentUuid) {
		body["IncidentUuid"] = request.IncidentUuid
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PageNumber) {
		body["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListIncidentInvestigations"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListIncidentInvestigationsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of events.
//
// Description:
//
// Notifications are subject to frequency and time limits. Each user can receive a maximum of two notifications per day between 08:00 and 20:00. No notifications are sent at other times.
//
// @param tmpReq - ListIncidentsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListIncidentsResponse
func (client *Client) ListIncidentsWithContext(ctx context.Context, tmpReq *ListIncidentsRequest, runtime *dara.RuntimeOptions) (_result *ListIncidentsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListIncidentsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.IncidentUuids) {
		request.IncidentUuidsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.IncidentUuids, dara.String("IncidentUuids"), dara.String("simple"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.IncidentName) {
		query["IncidentName"] = request.IncidentName
	}

	if !dara.IsNil(request.IncidentUuidsShrink) {
		query["IncidentUuids"] = request.IncidentUuidsShrink
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AlertUuid) {
		body["AlertUuid"] = request.AlertUuid
	}

	if !dara.IsNil(request.DetectionRuleIds) {
		body["DetectionRuleIds"] = request.DetectionRuleIds
	}

	if !dara.IsNil(request.EndTime) {
		body["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.Flow) {
		body["Flow"] = request.Flow
	}

	if !dara.IsNil(request.IncidentStatus) {
		body["IncidentStatus"] = request.IncidentStatus
	}

	if !dara.IsNil(request.IncidentStatusList) {
		body["IncidentStatusList"] = request.IncidentStatusList
	}

	if !dara.IsNil(request.IncidentTags) {
		body["IncidentTags"] = request.IncidentTags
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.OrderDirection) {
		body["OrderDirection"] = request.OrderDirection
	}

	if !dara.IsNil(request.OrderFieldName) {
		body["OrderFieldName"] = request.OrderFieldName
	}

	if !dara.IsNil(request.Owners) {
		body["Owners"] = request.Owners
	}

	if !dara.IsNil(request.PageNumber) {
		body["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RelateAssetId) {
		body["RelateAssetId"] = request.RelateAssetId
	}

	if !dara.IsNil(request.RelateEntityId) {
		body["RelateEntityId"] = request.RelateEntityId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.RoleType) {
		body["RoleType"] = request.RoleType
	}

	if !dara.IsNil(request.SnapshotId) {
		body["SnapshotId"] = request.SnapshotId
	}

	if !dara.IsNil(request.StartTime) {
		body["StartTime"] = request.StartTime
	}

	if !dara.IsNil(request.ThreatLevel) {
		body["ThreatLevel"] = request.ThreatLevel
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListIncidents"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListIncidentsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of log projects.
//
// Description:
//
// This operation retrieves a list of log projects associated with threat analysis.
//
// @param request - ListLogProjectsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListLogProjectsResponse
func (client *Client) ListLogProjectsWithContext(ctx context.Context, request *ListLogProjectsRequest, runtime *dara.RuntimeOptions) (_result *ListLogProjectsResponse, _err error) {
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

	if !dara.IsNil(request.LogRegionId) {
		body["LogRegionId"] = request.LogRegionId
	}

	if !dara.IsNil(request.LogUserId) {
		body["LogUserId"] = request.LogUserId
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListLogProjects"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListLogProjectsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves all regions.
//
// Description:
//
// The request parameter JsonConfig involves complex JSON configurations. We provide a supporting utility class to help with specific configuration examples. For more information, refer to [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - ListLogRegionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListLogRegionsResponse
func (client *Client) ListLogRegionsWithContext(ctx context.Context, request *ListLogRegionsRequest, runtime *dara.RuntimeOptions) (_result *ListLogRegionsResponse, _err error) {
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

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListLogRegions"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListLogRegionsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of log stores.
//
// Description:
//
// Sending notifications is subject to frequency and time limits. Each user can receive a maximum of two notifications per day between 08:00 and 20:00, and no notifications are sent at other times.
//
// @param request - ListLogStoresRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListLogStoresResponse
func (client *Client) ListLogStoresWithContext(ctx context.Context, request *ListLogStoresRequest, runtime *dara.RuntimeOptions) (_result *ListLogStoresResponse, _err error) {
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

	if !dara.IsNil(request.LogProjectName) {
		body["LogProjectName"] = request.LogProjectName
	}

	if !dara.IsNil(request.LogRegionId) {
		body["LogRegionId"] = request.LogRegionId
	}

	if !dara.IsNil(request.LogUserId) {
		body["LogUserId"] = request.LogUserId
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListLogStores"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListLogStoresResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the list of standardized categories.
//
// Description:
//
// Notifications are subject to frequency and time restrictions.
//
// Each user can receive a maximum of two notifications per day between 08:00 and 20:00. No notifications are sent outside this time window.
//
// @param request - ListNormalizationCategoriesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListNormalizationCategoriesResponse
func (client *Client) ListNormalizationCategoriesWithContext(ctx context.Context, request *ListNormalizationCategoriesRequest, runtime *dara.RuntimeOptions) (_result *ListNormalizationCategoriesResponse, _err error) {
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

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.NormalizationCategoryType) {
		body["NormalizationCategoryType"] = request.NormalizationCategoryType
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListNormalizationCategories"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListNormalizationCategoriesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the list of normalization fields.
//
// Description:
//
// The input parameter JsonConfig is a complex JSON configuration. A utility class is provided for configuration examples. For more information, refer to [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - ListNormalizationFieldsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListNormalizationFieldsResponse
func (client *Client) ListNormalizationFieldsWithContext(ctx context.Context, request *ListNormalizationFieldsRequest, runtime *dara.RuntimeOptions) (_result *ListNormalizationFieldsResponse, _err error) {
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

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.Name) {
		body["Name"] = request.Name
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.NormalizationFieldSource) {
		body["NormalizationFieldSource"] = request.NormalizationFieldSource
	}

	if !dara.IsNil(request.NormalizationSchemaType) {
		body["NormalizationSchemaType"] = request.NormalizationSchemaType
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListNormalizationFields"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListNormalizationFieldsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the list of security capabilities associated with normalization rules.
//
// Description:
//
// The input parameter JsonConfig is a complex JSON configuration. We provide a utility class to help with specific configuration examples. For more information, refer to [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param tmpReq - ListNormalizationRuleCapacitiesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListNormalizationRuleCapacitiesResponse
func (client *Client) ListNormalizationRuleCapacitiesWithContext(ctx context.Context, tmpReq *ListNormalizationRuleCapacitiesRequest, runtime *dara.RuntimeOptions) (_result *ListNormalizationRuleCapacitiesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListNormalizationRuleCapacitiesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.NormalizationRuleIds) {
		request.NormalizationRuleIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.NormalizationRuleIds, dara.String("NormalizationRuleIds"), dara.String("simple"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.NormalizationRuleId) {
		body["NormalizationRuleId"] = request.NormalizationRuleId
	}

	if !dara.IsNil(request.NormalizationRuleIdsShrink) {
		body["NormalizationRuleIds"] = request.NormalizationRuleIdsShrink
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListNormalizationRuleCapacities"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListNormalizationRuleCapacitiesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of normalization rule versions.
//
// Description:
//
// The JsonConfig request parameter is a complex JSON configuration. We provide a utility class to assist with specific configuration examples. For more information, see [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - ListNormalizationRuleVersionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListNormalizationRuleVersionsResponse
func (client *Client) ListNormalizationRuleVersionsWithContext(ctx context.Context, request *ListNormalizationRuleVersionsRequest, runtime *dara.RuntimeOptions) (_result *ListNormalizationRuleVersionsResponse, _err error) {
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

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.NormalizationRuleId) {
		body["NormalizationRuleId"] = request.NormalizationRuleId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListNormalizationRuleVersions"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListNormalizationRuleVersionsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of normalization rules.
//
// Description:
//
// Notifications are subject to frequency and time restrictions.
//
// Each user can receive a maximum of two notifications per day between 08:00 and 20:00. No notifications are sent outside this time window.
//
// @param tmpReq - ListNormalizationRulesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListNormalizationRulesResponse
func (client *Client) ListNormalizationRulesWithContext(ctx context.Context, tmpReq *ListNormalizationRulesRequest, runtime *dara.RuntimeOptions) (_result *ListNormalizationRulesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListNormalizationRulesShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.NormalizationRuleIds) {
		request.NormalizationRuleIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.NormalizationRuleIds, dara.String("NormalizationRuleIds"), dara.String("simple"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.NormalizationCategoryId) {
		body["NormalizationCategoryId"] = request.NormalizationCategoryId
	}

	if !dara.IsNil(request.NormalizationRuleIdsShrink) {
		body["NormalizationRuleIds"] = request.NormalizationRuleIdsShrink
	}

	if !dara.IsNil(request.NormalizationRuleName) {
		body["NormalizationRuleName"] = request.NormalizationRuleName
	}

	if !dara.IsNil(request.NormalizationRuleType) {
		body["NormalizationRuleType"] = request.NormalizationRuleType
	}

	if !dara.IsNil(request.NormalizationSchemaId) {
		body["NormalizationSchemaId"] = request.NormalizationSchemaId
	}

	if !dara.IsNil(request.NormalizationSecurityDomainId) {
		body["NormalizationSecurityDomainId"] = request.NormalizationSecurityDomainId
	}

	if !dara.IsNil(request.OrderField) {
		body["OrderField"] = request.OrderField
	}

	if !dara.IsNil(request.OrderType) {
		body["OrderType"] = request.OrderType
	}

	if !dara.IsNil(request.PageNumber) {
		body["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ProductId) {
		body["ProductId"] = request.ProductId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.VendorId) {
		body["VendorId"] = request.VendorId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListNormalizationRules"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListNormalizationRulesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of normalization schemas.
//
// Description:
//
// The request parameter JsonConfig is a complex JSON configuration. To help with specific configuration examples, we provide a utility class. For more information, refer to [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - ListNormalizationSchemasRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListNormalizationSchemasResponse
func (client *Client) ListNormalizationSchemasWithContext(ctx context.Context, request *ListNormalizationSchemasRequest, runtime *dara.RuntimeOptions) (_result *ListNormalizationSchemasResponse, _err error) {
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

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.NormalizationCategoryId) {
		body["NormalizationCategoryId"] = request.NormalizationCategoryId
	}

	if !dara.IsNil(request.NormalizationFieldSource) {
		body["NormalizationFieldSource"] = request.NormalizationFieldSource
	}

	if !dara.IsNil(request.NormalizationSchemaType) {
		body["NormalizationSchemaType"] = request.NormalizationSchemaType
	}

	if !dara.IsNil(request.NormalizationSecurityDomainId) {
		body["NormalizationSecurityDomainId"] = request.NormalizationSecurityDomainId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListNormalizationSchemas"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListNormalizationSchemasResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the list of security domains.
//
// Description:
//
// The input parameter JsonConfig is a complex JSON configuration. We provide a utility class and configuration examples. For more information, refer to [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - ListNormalizationSecurityDomainsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListNormalizationSecurityDomainsResponse
func (client *Client) ListNormalizationSecurityDomainsWithContext(ctx context.Context, request *ListNormalizationSecurityDomainsRequest, runtime *dara.RuntimeOptions) (_result *ListNormalizationSecurityDomainsResponse, _err error) {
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

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListNormalizationSecurityDomains"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListNormalizationSecurityDomainsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the list of products.
//
// Description:
//
// The JsonConfig request parameter involves complex JSON configurations. We provide a supporting utility class with specific configuration examples. For more information, refer to [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param tmpReq - ListProductsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListProductsResponse
func (client *Client) ListProductsWithContext(ctx context.Context, tmpReq *ListProductsRequest, runtime *dara.RuntimeOptions) (_result *ListProductsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListProductsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.ProductIds) {
		request.ProductIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.ProductIds, dara.String("ProductIds"), dara.String("simple"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.ProductIdsShrink) {
		body["ProductIds"] = request.ProductIdsShrink
	}

	if !dara.IsNil(request.ProductName) {
		body["ProductName"] = request.ProductName
	}

	if !dara.IsNil(request.ProductType) {
		body["ProductType"] = request.ProductType
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.VendorId) {
		body["VendorId"] = request.VendorId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListProducts"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListProductsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of query views.
//
// Description:
//
// The input parameter JsonConfig is a complex JSON configuration. We provide a utility class with specific configuration examples. For more information, see [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - ListQueryViewsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListQueryViewsResponse
func (client *Client) ListQueryViewsWithContext(ctx context.Context, request *ListQueryViewsRequest, runtime *dara.RuntimeOptions) (_result *ListQueryViewsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.RegionId) {
		query["RegionId"] = request.RegionId
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.QueryViewScene) {
		body["QueryViewScene"] = request.QueryViewScene
	}

	if !dara.IsNil(request.QueryViewType) {
		body["QueryViewType"] = request.QueryViewType
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.RoleType) {
		body["RoleType"] = request.RoleType
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListQueryViews"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListQueryViewsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the hit records and condition details of automatic response rules within a specified time period.
//
// Description:
//
// You can filter by alert or event ID, execution mode, and match result. If no logs are found, you cannot determine whether the rule was matched.
//
// A match only indicates that the rule conditions were met. Check the handling records or playbook execution records to confirm whether the action was successful.
//
// @param request - ListResponseRuleExecutionLogsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListResponseRuleExecutionLogsResponse
func (client *Client) ListResponseRuleExecutionLogsWithContext(ctx context.Context, request *ListResponseRuleExecutionLogsRequest, runtime *dara.RuntimeOptions) (_result *ListResponseRuleExecutionLogsResponse, _err error) {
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

	body := map[string]interface{}{}
	if !dara.IsNil(request.EndTime) {
		body["EndTime"] = request.EndTime
	}

	if !dara.IsNil(request.ExecutionMode) {
		body["ExecutionMode"] = request.ExecutionMode
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.MatchResult) {
		body["MatchResult"] = request.MatchResult
	}

	if !dara.IsNil(request.PageNumber) {
		body["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResponseRuleId) {
		body["ResponseRuleId"] = request.ResponseRuleId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.RoleType) {
		body["RoleType"] = request.RoleType
	}

	if !dara.IsNil(request.SourceId) {
		body["SourceId"] = request.SourceId
	}

	if !dara.IsNil(request.StartTime) {
		body["StartTime"] = request.StartTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListResponseRuleExecutionLogs"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListResponseRuleExecutionLogsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the list of fields for automated response rules.
//
// Description:
//
// Notifications are subject to frequency and time limits.
//
// Each user can receive a maximum of two notifications per day between 08:00 and 20:00. No notifications are sent outside this time frame.
//
// @param request - ListResponseRuleFieldsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListResponseRuleFieldsResponse
func (client *Client) ListResponseRuleFieldsWithContext(ctx context.Context, request *ListResponseRuleFieldsRequest, runtime *dara.RuntimeOptions) (_result *ListResponseRuleFieldsResponse, _err error) {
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

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResponseTriggerType) {
		body["ResponseTriggerType"] = request.ResponseTriggerType
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.RoleType) {
		body["RoleType"] = request.RoleType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListResponseRuleFields"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListResponseRuleFieldsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries automatic response rules by page.
//
// Description:
//
// Notification sending is limited by frequency and time. Each user can receive a maximum of two notifications per day between 08:00 and 20:00, and no notifications are sent at other times.
//
// @param request - ListResponseRulesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListResponseRulesResponse
func (client *Client) ListResponseRulesWithContext(ctx context.Context, request *ListResponseRulesRequest, runtime *dara.RuntimeOptions) (_result *ListResponseRulesResponse, _err error) {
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

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PageNumber) {
		body["PageNumber"] = request.PageNumber
	}

	if !dara.IsNil(request.PageSize) {
		body["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ReadOnly) {
		body["ReadOnly"] = request.ReadOnly
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResponseActionType) {
		body["ResponseActionType"] = request.ResponseActionType
	}

	if !dara.IsNil(request.ResponseExecutionMode) {
		body["ResponseExecutionMode"] = request.ResponseExecutionMode
	}

	if !dara.IsNil(request.ResponseRuleId) {
		body["ResponseRuleId"] = request.ResponseRuleId
	}

	if !dara.IsNil(request.ResponseRuleName) {
		body["ResponseRuleName"] = request.ResponseRuleName
	}

	if !dara.IsNil(request.ResponseRuleStatus) {
		body["ResponseRuleStatus"] = request.ResponseRuleStatus
	}

	if !dara.IsNil(request.ResponseRuleType) {
		body["ResponseRuleType"] = request.ResponseRuleType
	}

	if !dara.IsNil(request.ResponseTriggerType) {
		body["ResponseTriggerType"] = request.ResponseTriggerType
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.RoleType) {
		body["RoleType"] = request.RoleType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListResponseRules"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListResponseRulesResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries a list of tags.
//
// Description:
//
// The input parameter JsonConfig is a complex JSON Configurations string. We provide a utility class with specific configuration examples. For more information, refer to [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - ListTagsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListTagsResponse
func (client *Client) ListTagsWithContext(ctx context.Context, request *ListTagsRequest, runtime *dara.RuntimeOptions) (_result *ListTagsResponse, _err error) {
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

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.RoleType) {
		body["RoleType"] = request.RoleType
	}

	if !dara.IsNil(request.TargetRelation) {
		body["TargetRelation"] = request.TargetRelation
	}

	if !dara.IsNil(request.TargetType) {
		body["TargetType"] = request.TargetType
	}

	if !dara.IsNil(request.TargetUuid) {
		body["TargetUuid"] = request.TargetUuid
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListTags"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListTagsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves the list of traffic statistics.
//
// Description:
//
// The input parameter JsonConfig is a complex JSON configuration. A utility class is provided to help with specific configuration examples. For more information, refer to [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param tmpReq - ListTrafficStatisticsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListTrafficStatisticsResponse
func (client *Client) ListTrafficStatisticsWithContext(ctx context.Context, tmpReq *ListTrafficStatisticsRequest, runtime *dara.RuntimeOptions) (_result *ListTrafficStatisticsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListTrafficStatisticsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.LogUserIds) {
		request.LogUserIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.LogUserIds, dara.String("LogUserIds"), dara.String("simple"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.LogUserIdsShrink) {
		body["LogUserIds"] = request.LogUserIdsShrink
	}

	if !dara.IsNil(request.ProductId) {
		body["ProductId"] = request.ProductId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RegionTag) {
		body["RegionTag"] = request.RegionTag
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.TrafficStatisticPeriod) {
		body["TrafficStatisticPeriod"] = request.TrafficStatisticPeriod
	}

	if !dara.IsNil(request.TrafficStatisticPeriodType) {
		body["TrafficStatisticPeriodType"] = request.TrafficStatisticPeriodType
	}

	if !dara.IsNil(request.TrafficStatisticType) {
		body["TrafficStatisticType"] = request.TrafficStatisticType
	}

	if !dara.IsNil(request.TrafficType) {
		body["TrafficType"] = request.TrafficType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListTrafficStatistics"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListTrafficStatisticsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of upgrade items.
//
// Description:
//
// The JsonConfig input parameter is a complex JSON configuration. To help you configure it, we provide a utility class with specific configuration examples. Refer to [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - ListUpgradeItemsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListUpgradeItemsResponse
func (client *Client) ListUpgradeItemsWithContext(ctx context.Context, request *ListUpgradeItemsRequest, runtime *dara.RuntimeOptions) (_result *ListUpgradeItemsResponse, _err error) {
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

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListUpgradeItems"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListUpgradeItemsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Retrieves a list of vendors.
//
// Description:
//
// Notification delivery is subject to frequency and time limits. Each user can receive a maximum of two notifications per day between 08:00 and 20:00. No notifications are sent outside this time frame.
//
// @param tmpReq - ListVendorsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListVendorsResponse
func (client *Client) ListVendorsWithContext(ctx context.Context, tmpReq *ListVendorsRequest, runtime *dara.RuntimeOptions) (_result *ListVendorsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ListVendorsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.VendorIds) {
		request.VendorIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.VendorIds, dara.String("VendorIds"), dara.String("simple"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.VendorIdsShrink) {
		body["VendorIds"] = request.VendorIdsShrink
	}

	if !dara.IsNil(request.VendorName) {
		body["VendorName"] = request.VendorName
	}

	if !dara.IsNil(request.VendorType) {
		body["VendorType"] = request.VendorType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListVendors"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListVendorsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Refreshes a data source.
//
// Description:
//
// Notifications are subject to frequency and time restrictions.
//
// Each user can receive a maximum of two notifications per day between 08:00 and 20:00. No notifications are sent outside this time window.
//
// @param request - RefreshDataSourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return RefreshDataSourceResponse
func (client *Client) RefreshDataSourceWithContext(ctx context.Context, request *RefreshDataSourceRequest, runtime *dara.RuntimeOptions) (_result *RefreshDataSourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DataSourceId) {
		body["DataSourceId"] = request.DataSourceId
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("RefreshDataSource"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &RefreshDataSourceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Resets the log storage for a user.
//
// @param request - ResetDataStorageRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ResetDataStorageResponse
func (client *Client) ResetDataStorageWithContext(ctx context.Context, request *ResetDataStorageRequest, runtime *dara.RuntimeOptions) (_result *ResetDataStorageResponse, _err error) {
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

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ResetDataStorage"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ResetDataStorageResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Resumes the Server-Sent Events (SSE) event stream for a specified security operations agent turn incrementally based on the run cursor.
//
// Description:
//
// Resumes the event stream for a security operations agent conversation turn from a specified cursor.
//
// @param tmpReq - ResumeCopilotTurnStreamRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ResumeCopilotTurnStreamResponse
func (client *Client) ResumeCopilotTurnStreamWithSSECtx(ctx context.Context, tmpReq *ResumeCopilotTurnStreamRequest, runtime *dara.RuntimeOptions, _yield chan *ResumeCopilotTurnStreamResponse, _yieldErr chan error) {
	defer close(_yield)
	client.resumeCopilotTurnStreamWithSSECtx_opYieldFunc(_yield, _yieldErr, ctx, tmpReq, runtime)
	return
}

// Summary:
//
// Resumes the Server-Sent Events (SSE) event stream for a specified security operations agent turn incrementally based on the run cursor.
//
// Description:
//
// Resumes the event stream for a security operations agent conversation turn from a specified cursor.
//
// @param tmpReq - ResumeCopilotTurnStreamRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ResumeCopilotTurnStreamResponse
func (client *Client) ResumeCopilotTurnStreamWithContext(ctx context.Context, tmpReq *ResumeCopilotTurnStreamRequest, runtime *dara.RuntimeOptions) (_result *ResumeCopilotTurnStreamResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &ResumeCopilotTurnStreamShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CursorByRun) {
		request.CursorByRunShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CursorByRun, dara.String("CursorByRun"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ConversationId) {
		body["ConversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.CursorByRunShrink) {
		body["CursorByRun"] = request.CursorByRunShrink
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TraceId) {
		body["TraceId"] = request.TraceId
	}

	if !dara.IsNil(request.TurnId) {
		body["TurnId"] = request.TurnId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ResumeCopilotTurnStream"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("string"),
	}
	_result = &ResumeCopilotTurnStreamResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Sets the default version of a normalization rule.
//
// Description:
//
// Notifications are subject to frequency and time limits. Each user can receive a maximum of two notifications per day between 08:00 and 20:00. No notifications are sent at other times.
//
// @param request - SetDefaultNormalizationRuleVersionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SetDefaultNormalizationRuleVersionResponse
func (client *Client) SetDefaultNormalizationRuleVersionWithContext(ctx context.Context, request *SetDefaultNormalizationRuleVersionRequest, runtime *dara.RuntimeOptions) (_result *SetDefaultNormalizationRuleVersionResponse, _err error) {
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

	if !dara.IsNil(request.NormalizationRuleId) {
		body["NormalizationRuleId"] = request.NormalizationRuleId
	}

	if !dara.IsNil(request.NormalizationRuleVersion) {
		body["NormalizationRuleVersion"] = request.NormalizationRuleVersion
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SetDefaultNormalizationRuleVersion"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SetDefaultNormalizationRuleVersionResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates an alert.
//
// Description:
//
// Notification delivery is subject to frequency and time limits. Each user can receive up to two notifications per day between 08:00 and 20:00, and no notifications are sent outside this time frame.
//
// @param request - UpdateAlertRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAlertResponse
func (client *Client) UpdateAlertWithContext(ctx context.Context, request *UpdateAlertRequest, runtime *dara.RuntimeOptions) (_result *UpdateAlertResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AlertStatus) {
		body["AlertStatus"] = request.AlertStatus
	}

	if !dara.IsNil(request.AlertUuid) {
		body["AlertUuid"] = request.AlertUuid
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.RoleType) {
		body["RoleType"] = request.RoleType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateAlert"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAlertResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the auto-dispose configuration.
//
// Description:
//
// The `JsonConfig` parameter is a complex JSON configuration. See the [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java) for helper utility classes and configuration examples.
//
// @param request - UpdateAutoDisposeConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAutoDisposeConfigResponse
func (client *Client) UpdateAutoDisposeConfigWithContext(ctx context.Context, request *UpdateAutoDisposeConfigRequest, runtime *dara.RuntimeOptions) (_result *UpdateAutoDisposeConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AutoDecisionStatus) {
		body["AutoDecisionStatus"] = request.AutoDecisionStatus
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.ProductCode) {
		body["ProductCode"] = request.ProductCode
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateAutoDisposeConfig"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAutoDisposeConfigResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates an automatic alert analysis record.
//
// Description:
//
// The AutoDecisionEntityList parameter is a JSON-formatted string. A helper class is available to simplify its creation. For an example, see the [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - UpdateAutoDisposeRecordRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateAutoDisposeRecordResponse
func (client *Client) UpdateAutoDisposeRecordWithContext(ctx context.Context, request *UpdateAutoDisposeRecordRequest, runtime *dara.RuntimeOptions) (_result *UpdateAutoDisposeRecordResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AutoDecisionConclusion) {
		body["AutoDecisionConclusion"] = request.AutoDecisionConclusion
	}

	if !dara.IsNil(request.AutoDecisionEntityList) {
		body["AutoDecisionEntityList"] = request.AutoDecisionEntityList
	}

	if !dara.IsNil(request.AutoDecisionResult) {
		body["AutoDecisionResult"] = request.AutoDecisionResult
	}

	if !dara.IsNil(request.AutoDisposeRecordId) {
		body["AutoDisposeRecordId"] = request.AutoDisposeRecordId
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateAutoDisposeRecord"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateAutoDisposeRecordResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a batch data ingestion task.
//
// Description:
//
// The JsonConfig request parameter is a complex JSON configuration. A supporting tool class that contains configuration examples is provided to help you. For more information, see the [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param tmpReq - UpdateDataBatchIngestionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDataBatchIngestionResponse
func (client *Client) UpdateDataBatchIngestionWithContext(ctx context.Context, tmpReq *UpdateDataBatchIngestionRequest, runtime *dara.RuntimeOptions) (_result *UpdateDataBatchIngestionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateDataBatchIngestionShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.DataIngestionIds) {
		request.DataIngestionIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DataIngestionIds, dara.String("DataIngestionIds"), dara.String("simple"))
	}

	if !dara.IsNil(tmpReq.LogUserIds) {
		request.LogUserIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.LogUserIds, dara.String("LogUserIds"), dara.String("simple"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AutoScanNew) {
		body["AutoScanNew"] = request.AutoScanNew
	}

	if !dara.IsNil(request.DataBatchIngestionMode) {
		body["DataBatchIngestionMode"] = request.DataBatchIngestionMode
	}

	if !dara.IsNil(request.DataIngestionIdsShrink) {
		body["DataIngestionIds"] = request.DataIngestionIdsShrink
	}

	if !dara.IsNil(request.DataSourceRecognizeEnabled) {
		body["DataSourceRecognizeEnabled"] = request.DataSourceRecognizeEnabled
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.LogUserIdsShrink) {
		body["LogUserIds"] = request.LogUserIdsShrink
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDataBatchIngestion"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDataBatchIngestionResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a collector.
//
// Description:
//
// Notifications are subject to frequency and time restrictions.
//
// Each user can receive a maximum of two notifications per day between 08:00 and 20:00 (UTC+8). No notifications are sent outside this time range.
//
// @param request - UpdateDataConnectorRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDataConnectorResponse
func (client *Client) UpdateDataConnectorWithContext(ctx context.Context, request *UpdateDataConnectorRequest, runtime *dara.RuntimeOptions) (_result *UpdateDataConnectorResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AuthConfigId) {
		body["AuthConfigId"] = request.AuthConfigId
	}

	if !dara.IsNil(request.AuthConfigProduct) {
		body["AuthConfigProduct"] = request.AuthConfigProduct
	}

	if !dara.IsNil(request.AuthConfigVendor) {
		body["AuthConfigVendor"] = request.AuthConfigVendor
	}

	if !dara.IsNil(request.DataConnectorConfig) {
		body["DataConnectorConfig"] = request.DataConnectorConfig
	}

	if !dara.IsNil(request.DataConnectorId) {
		body["DataConnectorId"] = request.DataConnectorId
	}

	if !dara.IsNil(request.DataConnectorStatus) {
		body["DataConnectorStatus"] = request.DataConnectorStatus
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDataConnector"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDataConnectorResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the ingestion policy.
//
// Description:
//
// Notification sending is subject to frequency and time limits. Each user can receive a maximum of two notifications per day between 08:00 and 20:00, and no notifications are sent at other times.
//
// @param request - UpdateDataIngestionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDataIngestionResponse
func (client *Client) UpdateDataIngestionWithContext(ctx context.Context, request *UpdateDataIngestionRequest, runtime *dara.RuntimeOptions) (_result *UpdateDataIngestionResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DataIngestionId) {
		body["DataIngestionId"] = request.DataIngestionId
	}

	if !dara.IsNil(request.DataIngestionMode) {
		body["DataIngestionMode"] = request.DataIngestionMode
	}

	if !dara.IsNil(request.DataSourceId) {
		body["DataSourceId"] = request.DataSourceId
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.NormalizationRuleId) {
		body["NormalizationRuleId"] = request.NormalizationRuleId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDataIngestion"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDataIngestionResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the data ingestion template.
//
// Description:
//
// Notifications are subject to frequency and time limits. Each user can receive a maximum of two notifications per day between 08:00 and 20:00. No notifications are sent at other times.
//
// @param request - UpdateDataIngestionTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDataIngestionTemplateResponse
func (client *Client) UpdateDataIngestionTemplateWithContext(ctx context.Context, request *UpdateDataIngestionTemplateRequest, runtime *dara.RuntimeOptions) (_result *UpdateDataIngestionTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DataIngestionStatus) {
		body["DataIngestionStatus"] = request.DataIngestionStatus
	}

	if !dara.IsNil(request.DataIngestionTemplateId) {
		body["DataIngestionTemplateId"] = request.DataIngestionTemplateId
	}

	if !dara.IsNil(request.DataIngestionTemplateName) {
		body["DataIngestionTemplateName"] = request.DataIngestionTemplateName
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.NormalizationRuleId) {
		body["NormalizationRuleId"] = request.NormalizationRuleId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDataIngestionTemplate"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDataIngestionTemplateResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a dataset.
//
// Description:
//
// Notification delivery is subject to frequency and time limits. Each user can receive up to two notifications per day between 08:00 and 20:00. No notifications are sent outside this time frame.
//
// @param request - UpdateDataSetRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDataSetResponse
func (client *Client) UpdateDataSetWithContext(ctx context.Context, request *UpdateDataSetRequest, runtime *dara.RuntimeOptions) (_result *UpdateDataSetResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DataSetDescription) {
		body["DataSetDescription"] = request.DataSetDescription
	}

	if !dara.IsNil(request.DataSetFileName) {
		body["DataSetFileName"] = request.DataSetFileName
	}

	if !dara.IsNil(request.DataSetId) {
		body["DataSetId"] = request.DataSetId
	}

	if !dara.IsNil(request.DataSetName) {
		body["DataSetName"] = request.DataSetName
	}

	if !dara.IsNil(request.DataSetStatus) {
		body["DataSetStatus"] = request.DataSetStatus
	}

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.IpWhitelistRecognizers) {
		bodyFlat["IpWhitelistRecognizers"] = request.IpWhitelistRecognizers
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDataSet"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDataSetResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates dataset records.
//
// Description:
//
// Notifications are subject to frequency and time limits. Each user can receive up to two notifications per day between 08:00 and 20:00, and no notifications are sent outside this period.
//
// @param request - UpdateDataSetRecordRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDataSetRecordResponse
func (client *Client) UpdateDataSetRecordWithContext(ctx context.Context, request *UpdateDataSetRecordRequest, runtime *dara.RuntimeOptions) (_result *UpdateDataSetRecordResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DataSetFileName) {
		body["DataSetFileName"] = request.DataSetFileName
	}

	if !dara.IsNil(request.DataSetId) {
		body["DataSetId"] = request.DataSetId
	}

	if !dara.IsNil(request.DataSetRecords) {
		body["DataSetRecords"] = request.DataSetRecords
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDataSetRecord"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDataSetRecordResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a data source.
//
// Description:
//
// The JsonConfig request parameter involves complex JSON configurations. A supporting utility class is provided to assist with specific configuration examples. For more information, see [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - UpdateDataSourceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDataSourceResponse
func (client *Client) UpdateDataSourceWithContext(ctx context.Context, request *UpdateDataSourceRequest, runtime *dara.RuntimeOptions) (_result *UpdateDataSourceResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.DataSourceFrom) {
		body["DataSourceFrom"] = request.DataSourceFrom
	}

	if !dara.IsNil(request.DataSourceId) {
		body["DataSourceId"] = request.DataSourceId
	}

	if !dara.IsNil(request.DataSourceName) {
		body["DataSourceName"] = request.DataSourceName
	}

	if !dara.IsNil(request.DataSourceRecognizeEnabled) {
		body["DataSourceRecognizeEnabled"] = request.DataSourceRecognizeEnabled
	}

	bodyFlat := map[string]interface{}{}
	if !dara.IsNil(request.DataSourceStores) {
		bodyFlat["DataSourceStores"] = request.DataSourceStores
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.LogProjectName) {
		body["LogProjectName"] = request.LogProjectName
	}

	if !dara.IsNil(request.LogRegionId) {
		body["LogRegionId"] = request.LogRegionId
	}

	if !dara.IsNil(request.LogStoreName) {
		body["LogStoreName"] = request.LogStoreName
	}

	if !dara.IsNil(request.LogUserId) {
		body["LogUserId"] = request.LogUserId
	}

	if !dara.IsNil(request.OrderField) {
		body["OrderField"] = request.OrderField
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	body = dara.ToMap(body,
		openapiutil.Query(bodyFlat))
	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDataSource"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDataSourceResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies a data source template.
//
// Description:
//
// The JsonConfig request parameter involves highly complex JSON configurations. To simplify this, we provide a supporting utility class to help with specific configuration examples. For more information, refer to [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param tmpReq - UpdateDataSourceTemplateRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDataSourceTemplateResponse
func (client *Client) UpdateDataSourceTemplateWithContext(ctx context.Context, tmpReq *UpdateDataSourceTemplateRequest, runtime *dara.RuntimeOptions) (_result *UpdateDataSourceTemplateResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateDataSourceTemplateShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.LogUserIds) {
		request.LogUserIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.LogUserIds, dara.String("LogUserIds"), dara.String("simple"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DataSourceRecognizeEnabled) {
		query["DataSourceRecognizeEnabled"] = request.DataSourceRecognizeEnabled
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AutoScanNew) {
		body["AutoScanNew"] = request.AutoScanNew
	}

	if !dara.IsNil(request.DataSourceTemplateId) {
		body["DataSourceTemplateId"] = request.DataSourceTemplateId
	}

	if !dara.IsNil(request.DataSourceTemplateName) {
		body["DataSourceTemplateName"] = request.DataSourceTemplateName
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.LogProjectPattern) {
		body["LogProjectPattern"] = request.LogProjectPattern
	}

	if !dara.IsNil(request.LogRegionIds) {
		body["LogRegionIds"] = request.LogRegionIds
	}

	if !dara.IsNil(request.LogStorePattern) {
		body["LogStorePattern"] = request.LogStorePattern
	}

	if !dara.IsNil(request.LogUserIdsShrink) {
		body["LogUserIds"] = request.LogUserIdsShrink
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
		Body:  openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDataSourceTemplate"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDataSourceTemplateResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the log storage region in log management.
//
// Description:
//
// Updates the log storage region or the global switch for multi-account centralized delivery. Submit these two operations separately. Before modifying the global switch, call GetDataStorage and use the returned ConfigurationVersion and TargetProject values. Do not copy the fixed version and account from the examples. The current V2 version does not support the legacy DeliveryStatus global switch. After the update, call GetDataStorage again to obtain the latest configuration.
//
// @param request - UpdateDataStorageRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDataStorageResponse
func (client *Client) UpdateDataStorageWithContext(ctx context.Context, request *UpdateDataStorageRequest, runtime *dara.RuntimeOptions) (_result *UpdateDataStorageResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.ConfigurationVersion) {
		body["ConfigurationVersion"] = request.ConfigurationVersion
	}

	if !dara.IsNil(request.DataStorageRegionId) {
		body["DataStorageRegionId"] = request.DataStorageRegionId
	}

	if !dara.IsNil(request.DeliveryStatus) {
		body["DeliveryStatus"] = request.DeliveryStatus
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.MultiAccountDeliveryEnabled) {
		body["MultiAccountDeliveryEnabled"] = request.MultiAccountDeliveryEnabled
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.TargetProject) {
		body["TargetProject"] = request.TargetProject
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDataStorage"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDataStorageResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the log delivery status.
//
// Description:
//
// Before you call this operation, make sure that the Cloud Security Center (Cloud SIEM) data storage service is activated for your account and the data storage order has not expired. You can call the GetDataStorage operation to check the status of the data storage order.
//
// @param tmpReq - UpdateDataStorageDeliveryRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDataStorageDeliveryResponse
func (client *Client) UpdateDataStorageDeliveryWithContext(ctx context.Context, tmpReq *UpdateDataStorageDeliveryRequest, runtime *dara.RuntimeOptions) (_result *UpdateDataStorageDeliveryResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateDataStorageDeliveryShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.SelectedAccountIds) {
		request.SelectedAccountIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SelectedAccountIds, dara.String("SelectedAccountIds"), dara.String("simple"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.AutoIncludeNewAccounts) {
		body["AutoIncludeNewAccounts"] = request.AutoIncludeNewAccounts
	}

	if !dara.IsNil(request.ConfigurationVersion) {
		body["ConfigurationVersion"] = request.ConfigurationVersion
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.LogCode) {
		body["LogCode"] = request.LogCode
	}

	if !dara.IsNil(request.LogDeliveryStatus) {
		body["LogDeliveryStatus"] = request.LogDeliveryStatus
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.SelectedAccountIdsShrink) {
		body["SelectedAccountIds"] = request.SelectedAccountIdsShrink
	}

	if !dara.IsNil(request.SubUserId) {
		body["SubUserId"] = request.SubUserId
	}

	if !dara.IsNil(request.TargetProject) {
		body["TargetProject"] = request.TargetProject
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDataStorageDelivery"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDataStorageDeliveryResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the storage duration of logs.
//
// @param request - UpdateDataStorageTtlRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDataStorageTtlResponse
func (client *Client) UpdateDataStorageTtlWithContext(ctx context.Context, request *UpdateDataStorageTtlRequest, runtime *dara.RuntimeOptions) (_result *UpdateDataStorageTtlResponse, _err error) {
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

	if !dara.IsNil(request.LogStoreColdTtl) {
		body["LogStoreColdTtl"] = request.LogStoreColdTtl
	}

	if !dara.IsNil(request.LogStoreHotTtl) {
		body["LogStoreHotTtl"] = request.LogStoreHotTtl
	}

	if !dara.IsNil(request.LogStoreName) {
		body["LogStoreName"] = request.LogStoreName
	}

	if !dara.IsNil(request.LogStoreTtl) {
		body["LogStoreTtl"] = request.LogStoreTtl
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDataStorageTtl"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDataStorageTtlResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a detection rule.
//
// Description:
//
// The JsonConfig request parameter is a complex JSON configuration. We provide a utility class to help with specific configuration examples. For more information, refer to [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - UpdateDetectionRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDetectionRuleResponse
func (client *Client) UpdateDetectionRuleWithContext(ctx context.Context, request *UpdateDetectionRuleRequest, runtime *dara.RuntimeOptions) (_result *UpdateDetectionRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.AlertAttCk) {
		body["AlertAttCk"] = request.AlertAttCk
	}

	if !dara.IsNil(request.AlertAttCkMapping) {
		body["AlertAttCkMapping"] = request.AlertAttCkMapping
	}

	if !dara.IsNil(request.AlertDescription) {
		body["AlertDescription"] = request.AlertDescription
	}

	if !dara.IsNil(request.AlertLevel) {
		body["AlertLevel"] = request.AlertLevel
	}

	if !dara.IsNil(request.AlertLevelMapping) {
		body["AlertLevelMapping"] = request.AlertLevelMapping
	}

	if !dara.IsNil(request.AlertName) {
		body["AlertName"] = request.AlertName
	}

	if !dara.IsNil(request.AlertSchemaId) {
		body["AlertSchemaId"] = request.AlertSchemaId
	}

	if !dara.IsNil(request.AlertTacticId) {
		body["AlertTacticId"] = request.AlertTacticId
	}

	if !dara.IsNil(request.AlertThresholdCount) {
		body["AlertThresholdCount"] = request.AlertThresholdCount
	}

	if !dara.IsNil(request.AlertThresholdGroup) {
		body["AlertThresholdGroup"] = request.AlertThresholdGroup
	}

	if !dara.IsNil(request.AlertThresholdPeriod) {
		body["AlertThresholdPeriod"] = request.AlertThresholdPeriod
	}

	if !dara.IsNil(request.AlertType) {
		body["AlertType"] = request.AlertType
	}

	if !dara.IsNil(request.AlertTypeMapping) {
		body["AlertTypeMapping"] = request.AlertTypeMapping
	}

	if !dara.IsNil(request.DetectionExpressionContent) {
		body["DetectionExpressionContent"] = request.DetectionExpressionContent
	}

	if !dara.IsNil(request.DetectionExpressionType) {
		body["DetectionExpressionType"] = request.DetectionExpressionType
	}

	if !dara.IsNil(request.DetectionRuleDescription) {
		body["DetectionRuleDescription"] = request.DetectionRuleDescription
	}

	if !dara.IsNil(request.DetectionRuleId) {
		body["DetectionRuleId"] = request.DetectionRuleId
	}

	if !dara.IsNil(request.DetectionRuleName) {
		body["DetectionRuleName"] = request.DetectionRuleName
	}

	if !dara.IsNil(request.DetectionRuleStatus) {
		body["DetectionRuleStatus"] = request.DetectionRuleStatus
	}

	if !dara.IsNil(request.DetectionRuleTemplateId) {
		body["DetectionRuleTemplateId"] = request.DetectionRuleTemplateId
	}

	if !dara.IsNil(request.DetectionRuleTemplateVersion) {
		body["DetectionRuleTemplateVersion"] = request.DetectionRuleTemplateVersion
	}

	if !dara.IsNil(request.DetectionRuleType) {
		body["DetectionRuleType"] = request.DetectionRuleType
	}

	if !dara.IsNil(request.EntityMappings) {
		body["EntityMappings"] = request.EntityMappings
	}

	if !dara.IsNil(request.IncidentAggregationExpression) {
		body["IncidentAggregationExpression"] = request.IncidentAggregationExpression
	}

	if !dara.IsNil(request.IncidentAggregationType) {
		body["IncidentAggregationType"] = request.IncidentAggregationType
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.LogCategoryId) {
		body["LogCategoryId"] = request.LogCategoryId
	}

	if !dara.IsNil(request.LogSchemaId) {
		body["LogSchemaId"] = request.LogSchemaId
	}

	if !dara.IsNil(request.PlaybookParameters) {
		body["PlaybookParameters"] = request.PlaybookParameters
	}

	if !dara.IsNil(request.PlaybookUuid) {
		body["PlaybookUuid"] = request.PlaybookUuid
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.ScheduleBeginTime) {
		body["ScheduleBeginTime"] = request.ScheduleBeginTime
	}

	if !dara.IsNil(request.ScheduleExpression) {
		body["ScheduleExpression"] = request.ScheduleExpression
	}

	if !dara.IsNil(request.ScheduleMaxRetries) {
		body["ScheduleMaxRetries"] = request.ScheduleMaxRetries
	}

	if !dara.IsNil(request.ScheduleMaxTimeout) {
		body["ScheduleMaxTimeout"] = request.ScheduleMaxTimeout
	}

	if !dara.IsNil(request.ScheduleType) {
		body["ScheduleType"] = request.ScheduleType
	}

	if !dara.IsNil(request.ScheduleWindow) {
		body["ScheduleWindow"] = request.ScheduleWindow
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDetectionRule"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDetectionRuleResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the global configuration of the current account by configuration item name.
//
// Description:
//
// When updating the observability configuration, first call GetGlobalConfig to retrieve the original values and retain the fields that do not require modification. You cannot change a configured storage region by using this operation. After the update, query the configuration again to verify the changes.
//
// @param request - UpdateGlobalConfigRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateGlobalConfigResponse
func (client *Client) UpdateGlobalConfigWithContext(ctx context.Context, request *UpdateGlobalConfigRequest, runtime *dara.RuntimeOptions) (_result *UpdateGlobalConfigResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.GlobalConfigName) {
		body["GlobalConfigName"] = request.GlobalConfigName
	}

	if !dara.IsNil(request.GlobalConfigValue) {
		body["GlobalConfigValue"] = request.GlobalConfigValue
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateGlobalConfig"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateGlobalConfigResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a normalization rule.
//
// Description:
//
// The JsonConfig request parameter contains complex JSON configurations. We provide a utility class to help with specific configuration examples. For more information, see [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param tmpReq - UpdateNormalizationRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateNormalizationRuleResponse
func (client *Client) UpdateNormalizationRuleWithContext(ctx context.Context, tmpReq *UpdateNormalizationRuleRequest, runtime *dara.RuntimeOptions) (_result *UpdateNormalizationRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateNormalizationRuleShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.NormalizationRuleIds) {
		request.NormalizationRuleIdsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.NormalizationRuleIds, dara.String("NormalizationRuleIds"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ExtendContentPacked) {
		body["ExtendContentPacked"] = request.ExtendContentPacked
	}

	if !dara.IsNil(request.ExtendFieldStoreMode) {
		body["ExtendFieldStoreMode"] = request.ExtendFieldStoreMode
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.NormalizationCategoryId) {
		body["NormalizationCategoryId"] = request.NormalizationCategoryId
	}

	if !dara.IsNil(request.NormalizationRuleDescription) {
		body["NormalizationRuleDescription"] = request.NormalizationRuleDescription
	}

	if !dara.IsNil(request.NormalizationRuleExpression) {
		body["NormalizationRuleExpression"] = request.NormalizationRuleExpression
	}

	if !dara.IsNil(request.NormalizationRuleFormat) {
		body["NormalizationRuleFormat"] = request.NormalizationRuleFormat
	}

	if !dara.IsNil(request.NormalizationRuleId) {
		body["NormalizationRuleId"] = request.NormalizationRuleId
	}

	if !dara.IsNil(request.NormalizationRuleIdsShrink) {
		body["NormalizationRuleIds"] = request.NormalizationRuleIdsShrink
	}

	if !dara.IsNil(request.NormalizationRuleMode) {
		body["NormalizationRuleMode"] = request.NormalizationRuleMode
	}

	if !dara.IsNil(request.NormalizationRuleName) {
		body["NormalizationRuleName"] = request.NormalizationRuleName
	}

	if !dara.IsNil(request.NormalizationRuleType) {
		body["NormalizationRuleType"] = request.NormalizationRuleType
	}

	if !dara.IsNil(request.NormalizationSchemaId) {
		body["NormalizationSchemaId"] = request.NormalizationSchemaId
	}

	if !dara.IsNil(request.NormalizationSecurityDomainId) {
		body["NormalizationSecurityDomainId"] = request.NormalizationSecurityDomainId
	}

	if !dara.IsNil(request.OrderField) {
		body["OrderField"] = request.OrderField
	}

	if !dara.IsNil(request.ProductId) {
		body["ProductId"] = request.ProductId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.VendorId) {
		body["VendorId"] = request.VendorId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateNormalizationRule"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateNormalizationRuleResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a normalization schema.
//
// Description:
//
// The input parameter JsonConfig is a complex JSON configuration. A utility class is provided to help with specific configuration examples. For more information, refer to [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - UpdateNormalizationSchemaRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateNormalizationSchemaResponse
func (client *Client) UpdateNormalizationSchemaWithContext(ctx context.Context, request *UpdateNormalizationSchemaRequest, runtime *dara.RuntimeOptions) (_result *UpdateNormalizationSchemaResponse, _err error) {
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

	if !dara.IsNil(request.NormalizationFields) {
		body["NormalizationFields"] = request.NormalizationFields
	}

	if !dara.IsNil(request.NormalizationSchemaDescription) {
		body["NormalizationSchemaDescription"] = request.NormalizationSchemaDescription
	}

	if !dara.IsNil(request.NormalizationSchemaId) {
		body["NormalizationSchemaId"] = request.NormalizationSchemaId
	}

	if !dara.IsNil(request.NormalizationSchemaName) {
		body["NormalizationSchemaName"] = request.NormalizationSchemaName
	}

	if !dara.IsNil(request.NormalizationSchemaType) {
		body["NormalizationSchemaType"] = request.NormalizationSchemaType
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateNormalizationSchema"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateNormalizationSchemaResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a product.
//
// Description:
//
// The JsonConfig request parameter involves complex JSON configurations. To help with specific configuration examples, we provide a utility class. For more information, see [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - UpdateProductRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateProductResponse
func (client *Client) UpdateProductWithContext(ctx context.Context, request *UpdateProductRequest, runtime *dara.RuntimeOptions) (_result *UpdateProductResponse, _err error) {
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

	if !dara.IsNil(request.ProductId) {
		body["ProductId"] = request.ProductId
	}

	if !dara.IsNil(request.ProductName) {
		body["ProductName"] = request.ProductName
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.VendorName) {
		body["VendorName"] = request.VendorName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateProduct"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateProductResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates an automated response rule.
//
// Description:
//
// The JsonConfig request parameter is a complex JSON configuration. A supporting utility class with specific configuration examples is provided to help you configure it. For more information, see [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - UpdateResponseRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateResponseRuleResponse
func (client *Client) UpdateResponseRuleWithContext(ctx context.Context, request *UpdateResponseRuleRequest, runtime *dara.RuntimeOptions) (_result *UpdateResponseRuleResponse, _err error) {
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

	if !dara.IsNil(request.MaxResults) {
		body["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		body["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResponseActionConfig) {
		body["ResponseActionConfig"] = request.ResponseActionConfig
	}

	if !dara.IsNil(request.ResponseActionType) {
		body["ResponseActionType"] = request.ResponseActionType
	}

	if !dara.IsNil(request.ResponseExecutionCondition) {
		body["ResponseExecutionCondition"] = request.ResponseExecutionCondition
	}

	if !dara.IsNil(request.ResponseExecutionMode) {
		body["ResponseExecutionMode"] = request.ResponseExecutionMode
	}

	if !dara.IsNil(request.ResponseRuleId) {
		body["ResponseRuleId"] = request.ResponseRuleId
	}

	if !dara.IsNil(request.ResponseRuleName) {
		body["ResponseRuleName"] = request.ResponseRuleName
	}

	if !dara.IsNil(request.ResponseRulePriority) {
		body["ResponseRulePriority"] = request.ResponseRulePriority
	}

	if !dara.IsNil(request.ResponseRuleRemark) {
		body["ResponseRuleRemark"] = request.ResponseRuleRemark
	}

	if !dara.IsNil(request.ResponseRuleStatus) {
		body["ResponseRuleStatus"] = request.ResponseRuleStatus
	}

	if !dara.IsNil(request.ResponseTriggerType) {
		body["ResponseTriggerType"] = request.ResponseTriggerType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateResponseRule"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateResponseRuleResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates the custom tags and remarks for a specified alert, incident, or entity.
//
// Description:
//
// Pass the complete list of tags to be retained after the update. Failing to provide tags or passing an empty list may clear existing custom tags. When updating entity tags, you must also specify the associated incident through TargetRelation.
//
// @param tmpReq - UpdateTagsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateTagsResponse
func (client *Client) UpdateTagsWithContext(ctx context.Context, tmpReq *UpdateTagsRequest, runtime *dara.RuntimeOptions) (_result *UpdateTagsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateTagsShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.Tags) {
		request.TagsShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Tags, dara.String("Tags"), dara.String("simple"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.Remark) {
		body["Remark"] = request.Remark
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.RoleType) {
		body["RoleType"] = request.RoleType
	}

	if !dara.IsNil(request.TagsShrink) {
		body["Tags"] = request.TagsShrink
	}

	if !dara.IsNil(request.TargetRelation) {
		body["TargetRelation"] = request.TargetRelation
	}

	if !dara.IsNil(request.TargetType) {
		body["TargetType"] = request.TargetType
	}

	if !dara.IsNil(request.TargetUuid) {
		body["TargetUuid"] = request.TargetUuid
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateTags"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateTagsResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Updates a vendor.
//
// Description:
//
// Notification delivery is subject to frequency and time limits. Each user can receive up to two notifications per day between 08:00 and 20:00. No notifications are sent outside this time frame.
//
// @param request - UpdateVendorRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateVendorResponse
func (client *Client) UpdateVendorWithContext(ctx context.Context, request *UpdateVendorRequest, runtime *dara.RuntimeOptions) (_result *UpdateVendorResponse, _err error) {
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

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.VendorId) {
		body["VendorId"] = request.VendorId
	}

	if !dara.IsNil(request.VendorName) {
		body["VendorName"] = request.VendorName
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateVendor"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateVendorResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Validates the log storage.
//
// Description:
//
// The JsonConfig request parameter is a complex JSON configuration. To simplify this, we provide a utility class to assist with specific configuration examples. For more information, refer to the [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - ValidateLogStoreRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ValidateLogStoreResponse
func (client *Client) ValidateLogStoreWithContext(ctx context.Context, request *ValidateLogStoreRequest, runtime *dara.RuntimeOptions) (_result *ValidateLogStoreResponse, _err error) {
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

	if !dara.IsNil(request.LogProjectName) {
		body["LogProjectName"] = request.LogProjectName
	}

	if !dara.IsNil(request.LogRegionId) {
		body["LogRegionId"] = request.LogRegionId
	}

	if !dara.IsNil(request.LogStoreName) {
		body["LogStoreName"] = request.LogStoreName
	}

	if !dara.IsNil(request.LogUserId) {
		body["LogUserId"] = request.LogUserId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ValidateLogStore"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ValidateLogStoreResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Validates normalization rules.
//
// Description:
//
// The JsonConfig request parameter involves complex JSON configurations. To simplify the configuration process, a supporting utility class is provided with specific configuration examples. For more information, see [Demo](https://github.com/aliyun/cloud-siem-client/blob/master/src/main/java/com/aliyun/security/cloudsiem/client/sample/JobBuilderSample.java).
//
// @param request - ValidateNormalizationRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ValidateNormalizationRuleResponse
func (client *Client) ValidateNormalizationRuleWithContext(ctx context.Context, request *ValidateNormalizationRuleRequest, runtime *dara.RuntimeOptions) (_result *ValidateNormalizationRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.Data) {
		body["Data"] = request.Data
	}

	if !dara.IsNil(request.ExtendFieldStoreMode) {
		body["ExtendFieldStoreMode"] = request.ExtendFieldStoreMode
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.LogSample) {
		body["LogSample"] = request.LogSample
	}

	if !dara.IsNil(request.NormalizationCategoryId) {
		body["NormalizationCategoryId"] = request.NormalizationCategoryId
	}

	if !dara.IsNil(request.NormalizationRuleExpression) {
		body["NormalizationRuleExpression"] = request.NormalizationRuleExpression
	}

	if !dara.IsNil(request.NormalizationRuleMode) {
		body["NormalizationRuleMode"] = request.NormalizationRuleMode
	}

	if !dara.IsNil(request.NormalizationSchemaId) {
		body["NormalizationSchemaId"] = request.NormalizationSchemaId
	}

	if !dara.IsNil(request.ProductId) {
		body["ProductId"] = request.ProductId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.VendorId) {
		body["VendorId"] = request.VendorId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ValidateNormalizationRule"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ValidateNormalizationRuleResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Simulates an automatic response rule by using samples to check whether each sample matches.
//
// Description:
//
// You can simulate a new rule or temporarily adjust a saved rule. Simulation does not save the rule or execute actions.
//
// When you simulate by source ID, only the current snapshot is read. Therefore, the result for event update rules is UNKNOWN. To query historical match records, call ListResponseRuleExecutionLogs.
//
// @param request - ValidateResponseRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ValidateResponseRuleResponse
func (client *Client) ValidateResponseRuleWithContext(ctx context.Context, request *ValidateResponseRuleRequest, runtime *dara.RuntimeOptions) (_result *ValidateResponseRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	body := map[string]interface{}{}
	if !dara.IsNil(request.InputMode) {
		body["InputMode"] = request.InputMode
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ResponseActionConfig) {
		body["ResponseActionConfig"] = request.ResponseActionConfig
	}

	if !dara.IsNil(request.ResponseActionType) {
		body["ResponseActionType"] = request.ResponseActionType
	}

	if !dara.IsNil(request.ResponseExecutionCondition) {
		body["ResponseExecutionCondition"] = request.ResponseExecutionCondition
	}

	if !dara.IsNil(request.ResponseExecutionMode) {
		body["ResponseExecutionMode"] = request.ResponseExecutionMode
	}

	if !dara.IsNil(request.ResponseRuleId) {
		body["ResponseRuleId"] = request.ResponseRuleId
	}

	if !dara.IsNil(request.ResponseTriggerType) {
		body["ResponseTriggerType"] = request.ResponseTriggerType
	}

	if !dara.IsNil(request.ReturnSamples) {
		body["ReturnSamples"] = request.ReturnSamples
	}

	if !dara.IsNil(request.RoleFor) {
		body["RoleFor"] = request.RoleFor
	}

	if !dara.IsNil(request.RoleType) {
		body["RoleType"] = request.RoleType
	}

	if !dara.IsNil(request.SamplesJson) {
		body["SamplesJson"] = request.SamplesJson
	}

	if !dara.IsNil(request.SourceIdsJson) {
		body["SourceIdsJson"] = request.SourceIdsJson
	}

	if !dara.IsNil(request.SourceType) {
		body["SourceType"] = request.SourceType
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ValidateResponseRule"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ValidateResponseRuleResponse{}
	_body, _err := client.CallApiWithCtx(ctx, params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

func (client *Client) createCopilotChatWithSSECtx_opYieldFunc(_yield chan *CreateCopilotChatResponse, _yieldErr chan error, ctx context.Context, tmpReq *CreateCopilotChatRequest, runtime *dara.RuntimeOptions) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err := tmpReq.Validate()
		if _err != nil {
			_yieldErr <- _err
			return
		}
	}
	request := &CreateCopilotChatShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CreateConversation) {
		request.CreateConversationShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CreateConversation, dara.String("CreateConversation"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.Messages) {
		request.MessagesShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.Messages, dara.String("Messages"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ClientConversationId) {
		body["ClientConversationId"] = request.ClientConversationId
	}

	if !dara.IsNil(request.ClientMessageId) {
		body["ClientMessageId"] = request.ClientMessageId
	}

	if !dara.IsNil(request.ConversationId) {
		body["ConversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.CreateConversationShrink) {
		body["CreateConversation"] = request.CreateConversationShrink
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.MessagesShrink) {
		body["Messages"] = request.MessagesShrink
	}

	if !dara.IsNil(request.Model) {
		body["Model"] = request.Model
	}

	if !dara.IsNil(request.PlanMode) {
		body["PlanMode"] = request.PlanMode
	}

	if !dara.IsNil(request.ProjectId) {
		body["ProjectId"] = request.ProjectId
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.ReplaceTurnId) {
		body["ReplaceTurnId"] = request.ReplaceTurnId
	}

	if !dara.IsNil(request.RouteTarget) {
		body["RouteTarget"] = request.RouteTarget
	}

	if !dara.IsNil(request.Source) {
		body["Source"] = request.Source
	}

	if !dara.IsNil(request.Stream) {
		body["Stream"] = request.Stream
	}

	if !dara.IsNil(request.ThinkingMode) {
		body["ThinkingMode"] = request.ThinkingMode
	}

	if !dara.IsNil(request.TraceId) {
		body["TraceId"] = request.TraceId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateCopilotChat"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("string"),
	}
	sseResp := make(chan *openapi.SSEResponse, 1)
	go client.CallSSEApiWithCtx(ctx, params, req, runtime, sseResp, _yieldErr)
	for resp := range sseResp {
		if !dara.IsNil(resp.Event) && !dara.IsNil(resp.Event.Data) {
			data := dara.StringValue(resp.Event.Data)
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

func (client *Client) resumeCopilotTurnStreamWithSSECtx_opYieldFunc(_yield chan *ResumeCopilotTurnStreamResponse, _yieldErr chan error, ctx context.Context, tmpReq *ResumeCopilotTurnStreamRequest, runtime *dara.RuntimeOptions) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err := tmpReq.Validate()
		if _err != nil {
			_yieldErr <- _err
			return
		}
	}
	request := &ResumeCopilotTurnStreamShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.CursorByRun) {
		request.CursorByRunShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.CursorByRun, dara.String("CursorByRun"), dara.String("json"))
	}

	body := map[string]interface{}{}
	if !dara.IsNil(request.ConversationId) {
		body["ConversationId"] = request.ConversationId
	}

	if !dara.IsNil(request.CursorByRunShrink) {
		body["CursorByRun"] = request.CursorByRunShrink
	}

	if !dara.IsNil(request.Lang) {
		body["Lang"] = request.Lang
	}

	if !dara.IsNil(request.RegionId) {
		body["RegionId"] = request.RegionId
	}

	if !dara.IsNil(request.TraceId) {
		body["TraceId"] = request.TraceId
	}

	if !dara.IsNil(request.TurnId) {
		body["TurnId"] = request.TurnId
	}

	req := &openapiutil.OpenApiRequest{
		Body: openapiutil.ParseToMap(body),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ResumeCopilotTurnStream"),
		Version:     dara.String("2024-12-12"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("string"),
	}
	sseResp := make(chan *openapi.SSEResponse, 1)
	go client.CallSSEApiWithCtx(ctx, params, req, runtime, sseResp, _yieldErr)
	for resp := range sseResp {
		if !dara.IsNil(resp.Event) && !dara.IsNil(resp.Event.Data) {
			data := dara.StringValue(resp.Event.Data)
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
