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
	client.ProductId = dara.String("Sddp")
	gatewayClient, _err := gatewayclient.NewClient()
	if _err != nil {
		return _err
	}

	client.Spi = gatewayClient
	client.EndpointRule = dara.String("regional")
	client.EndpointMap = map[string]*string{
		"cn-hongkong": dara.String("sddp-api.cn-hongkong.aliyuncs.com"),
	}
	_err = client.CheckConfig(config)
	if _err != nil {
		return _err
	}
	client.Endpoint, _err = client.GetEndpoint(dara.String("sddp"), client.RegionId, client.EndpointRule, client.Network, client.Suffix, client.EndpointMap, client.Endpoint)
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
// Checks the prerequisites for column encryption on an instance.
//
// Description:
//
// Checks the permissions, DPI engine, and running conditions of an instance before creating column encryption. You must check both ErrorCode and ErrorMessage in the response. Only an ErrorCode value of Success indicates that the check is passed. A successful request itself does not indicate that the instance meets all encryption conditions. This check does not create a column encryption rule.
//
// Parameter examples are for format illustration only. When you invoke the operation, replace them with the region, resource identity, and configuration values obtained from the current account.
//
// Use the endpoint for service registration of the region where the target asset is located and apply the Settings for the common parameter RegionId, such as cn-zhangjiakou. The product encoding and instance identity must match the target asset.
//
// @param request - CheckDataMaskingInstanceRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CheckDataMaskingInstanceResponse
func (client *Client) CheckDataMaskingInstanceWithOptions(request *CheckDataMaskingInstanceRequest, runtime *dara.RuntimeOptions) (_result *CheckDataMaskingInstanceResponse, _err error) {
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

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.ProductId) {
		query["ProductId"] = request.ProductId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CheckDataMaskingInstance"),
		Version:     dara.String("2026-01-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CheckDataMaskingInstanceResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Checks the prerequisites for column encryption on an instance.
//
// Description:
//
// Checks the permissions, DPI engine, and running conditions of an instance before creating column encryption. You must check both ErrorCode and ErrorMessage in the response. Only an ErrorCode value of Success indicates that the check is passed. A successful request itself does not indicate that the instance meets all encryption conditions. This check does not create a column encryption rule.
//
// Parameter examples are for format illustration only. When you invoke the operation, replace them with the region, resource identity, and configuration values obtained from the current account.
//
// Use the endpoint for service registration of the region where the target asset is located and apply the Settings for the common parameter RegionId, such as cn-zhangjiakou. The product encoding and instance identity must match the target asset.
//
// @param request - CheckDataMaskingInstanceRequest
//
// @return CheckDataMaskingInstanceResponse
func (client *Client) CheckDataMaskingInstance(request *CheckDataMaskingInstanceRequest) (_result *CheckDataMaskingInstanceResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CheckDataMaskingInstanceResponse{}
	_body, _err := client.CheckDataMaskingInstanceWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a custom rule.
//
// @param request - CreateAuditRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateAuditRuleResponse
func (client *Client) CreateAuditRuleWithOptions(request *CreateAuditRuleRequest, runtime *dara.RuntimeOptions) (_result *CreateAuditRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AggConfig) {
		query["AggConfig"] = request.AggConfig
	}

	if !dara.IsNil(request.Category) {
		query["Category"] = request.Category
	}

	if !dara.IsNil(request.Content) {
		query["Content"] = request.Content
	}

	if !dara.IsNil(request.ContentCategory) {
		query["ContentCategory"] = request.ContentCategory
	}

	if !dara.IsNil(request.Description) {
		query["Description"] = request.Description
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.MatchType) {
		query["MatchType"] = request.MatchType
	}

	if !dara.IsNil(request.ModelRuleIds) {
		query["ModelRuleIds"] = request.ModelRuleIds
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.ProductId) {
		query["ProductId"] = request.ProductId
	}

	if !dara.IsNil(request.RiskLevelId) {
		query["RiskLevelId"] = request.RiskLevelId
	}

	if !dara.IsNil(request.RuleType) {
		query["RuleType"] = request.RuleType
	}

	if !dara.IsNil(request.SourceIp) {
		query["SourceIp"] = request.SourceIp
	}

	if !dara.IsNil(request.StatExpress) {
		query["StatExpress"] = request.StatExpress
	}

	if !dara.IsNil(request.Status) {
		query["Status"] = request.Status
	}

	if !dara.IsNil(request.SupportForm) {
		query["SupportForm"] = request.SupportForm
	}

	if !dara.IsNil(request.Target) {
		query["Target"] = request.Target
	}

	if !dara.IsNil(request.TemplateRuleIds) {
		query["TemplateRuleIds"] = request.TemplateRuleIds
	}

	if !dara.IsNil(request.WarnLevel) {
		query["WarnLevel"] = request.WarnLevel
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateAuditRule"),
		Version:     dara.String("2026-01-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateAuditRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a custom rule.
//
// @param request - CreateAuditRuleRequest
//
// @return CreateAuditRuleResponse
func (client *Client) CreateAuditRule(request *CreateAuditRuleRequest) (_result *CreateAuditRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateAuditRuleResponse{}
	_body, _err := client.CreateAuditRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Grants authorization for sensitive data detection, data auditing, data detection and response, and configuration risk features for specified data assets in batches.
//
// Description:
//
// You can include multiple assets in a single request and specify the features to configure for each asset. Before enabling a feature, the service verifies whether the asset exists, whether the feature is supported, and the available authorization quota. If you need to manually connect to a database, specify the account, password, and database name based on the asset type.
//
// After the request passes the verification, the service processes the authorization asynchronously. A returned `RequestId` indicates that the request is accepted. You can call `ListDataAssets` to query the feature status of the assets.
//
// @param tmpReq - CreateDataAssetRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDataAssetResponse
func (client *Client) CreateDataAssetWithOptions(tmpReq *CreateDataAssetRequest, runtime *dara.RuntimeOptions) (_result *CreateDataAssetResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateDataAssetShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.DataAssetList) {
		request.DataAssetListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.DataAssetList, dara.String("DataAssetList"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.DataAssetListShrink) {
		query["DataAssetList"] = request.DataAssetListShrink
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDataAsset"),
		Version:     dara.String("2026-01-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDataAssetResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Grants authorization for sensitive data detection, data auditing, data detection and response, and configuration risk features for specified data assets in batches.
//
// Description:
//
// You can include multiple assets in a single request and specify the features to configure for each asset. Before enabling a feature, the service verifies whether the asset exists, whether the feature is supported, and the available authorization quota. If you need to manually connect to a database, specify the account, password, and database name based on the asset type.
//
// After the request passes the verification, the service processes the authorization asynchronously. A returned `RequestId` indicates that the request is accepted. You can call `ListDataAssets` to query the feature status of the assets.
//
// @param request - CreateDataAssetRequest
//
// @return CreateDataAssetResponse
func (client *Client) CreateDataAsset(request *CreateDataAssetRequest) (_result *CreateDataAssetResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateDataAssetResponse{}
	_body, _err := client.CreateDataAssetWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates a column encryption rule.
//
// Description:
//
// Creates a column encryption rule for specified databases, tables, and columns under the same instance. Before you invoke this operation, check the instance status, supported algorithms, keys, target columns, and accounts. SubRuleList is a list of targets grouped by table, and Columns is a comma-separated character string of column names. Accounts in UserList are granted the fullAccess plaintext access permissions. A successful request only indicates that the request is accepted. You must invoke ListDataMaskingColumns and ListDataAssetAccounts to confirm the column status, account access permissions, and expiration time.
//
// The parameter examples are for format illustration only. Replace them with the region, resource identity, and configuration values obtained by querying the current account when you invoke this operation.
//
// Use the service registration endpoint of the region where the target asset is located and configure the Settings for the common parameter RegionId, such as cn-zhangjiakou. The product encoding and instance identity must match the target asset.
//
// This operation returns only RequestId. Request acceptance does not mean that the business operation is complete. You should read back the status as described in the operation description.
//
// @param tmpReq - CreateDataMaskingRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateDataMaskingRuleResponse
func (client *Client) CreateDataMaskingRuleWithOptions(tmpReq *CreateDataMaskingRuleRequest, runtime *dara.RuntimeOptions) (_result *CreateDataMaskingRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &CreateDataMaskingRuleShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.SubRuleList) {
		request.SubRuleListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SubRuleList, dara.String("SubRuleList"), dara.String("json"))
	}

	if !dara.IsNil(tmpReq.UserList) {
		request.UserListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UserList, dara.String("UserList"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.EncAlgorithm) {
		query["EncAlgorithm"] = request.EncAlgorithm
	}

	if !dara.IsNil(request.EncryptionKeyId) {
		query["EncryptionKeyId"] = request.EncryptionKeyId
	}

	if !dara.IsNil(request.EncryptionKeyMode) {
		query["EncryptionKeyMode"] = request.EncryptionKeyMode
	}

	if !dara.IsNil(request.EngineType) {
		query["EngineType"] = request.EngineType
	}

	if !dara.IsNil(request.ExpireTime) {
		query["ExpireTime"] = request.ExpireTime
	}

	if !dara.IsNil(request.ExpireTimeOperation) {
		query["ExpireTimeOperation"] = request.ExpireTimeOperation
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.ProductId) {
		query["ProductId"] = request.ProductId
	}

	if !dara.IsNil(request.RiskHandleId) {
		query["RiskHandleId"] = request.RiskHandleId
	}

	if !dara.IsNil(request.SubRuleListShrink) {
		query["SubRuleList"] = request.SubRuleListShrink
	}

	if !dara.IsNil(request.UserListShrink) {
		query["UserList"] = request.UserListShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateDataMaskingRule"),
		Version:     dara.String("2026-01-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateDataMaskingRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates a column encryption rule.
//
// Description:
//
// Creates a column encryption rule for specified databases, tables, and columns under the same instance. Before you invoke this operation, check the instance status, supported algorithms, keys, target columns, and accounts. SubRuleList is a list of targets grouped by table, and Columns is a comma-separated character string of column names. Accounts in UserList are granted the fullAccess plaintext access permissions. A successful request only indicates that the request is accepted. You must invoke ListDataMaskingColumns and ListDataAssetAccounts to confirm the column status, account access permissions, and expiration time.
//
// The parameter examples are for format illustration only. Replace them with the region, resource identity, and configuration values obtained by querying the current account when you invoke this operation.
//
// Use the service registration endpoint of the region where the target asset is located and configure the Settings for the common parameter RegionId, such as cn-zhangjiakou. The product encoding and instance identity must match the target asset.
//
// This operation returns only RequestId. Request acceptance does not mean that the business operation is complete. You should read back the status as described in the operation description.
//
// @param request - CreateDataMaskingRuleRequest
//
// @return CreateDataMaskingRuleResponse
func (client *Client) CreateDataMaskingRule(request *CreateDataMaskingRuleRequest) (_result *CreateDataMaskingRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateDataMaskingRuleResponse{}
	_body, _err := client.CreateDataMaskingRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Creates multiple correction records.
//
// Description:
//
// Corrects column-level detection results in Data Security Center in batches. After you submit the data columns to be corrected and the target detection rules, the service creates or updates the corresponding correction records.
//
// @param request - CreateRevisionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return CreateRevisionsResponse
func (client *Client) CreateRevisionsWithOptions(request *CreateRevisionsRequest, runtime *dara.RuntimeOptions) (_result *CreateRevisionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ClientToken) {
		query["ClientToken"] = request.ClientToken
	}

	if !dara.IsNil(request.IsSyncReadOnlyResult) {
		query["IsSyncReadOnlyResult"] = request.IsSyncReadOnlyResult
	}

	if !dara.IsNil(request.RevisionList) {
		query["RevisionList"] = request.RevisionList
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("CreateRevisions"),
		Version:     dara.String("2026-01-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &CreateRevisionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Creates multiple correction records.
//
// Description:
//
// Corrects column-level detection results in Data Security Center in batches. After you submit the data columns to be corrected and the target detection rules, the service creates or updates the corresponding correction records.
//
// @param request - CreateRevisionsRequest
//
// @return CreateRevisionsResponse
func (client *Client) CreateRevisions(request *CreateRevisionsRequest) (_result *CreateRevisionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &CreateRevisionsResponse{}
	_body, _err := client.CreateRevisionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Disables encryption for specified columns.
//
// Description:
//
// Disables encryption rules for specified columns in the same instance. SubRuleList precisely specifies databases, tables, and columns. If no rule is matched, no new operation object is created. The shutdown request is processed asynchronously. Use ListDataMaskingColumns to verify that the columns recover to NotEncrypted or that the target rules are removed. DeleteFailed indicates that the shutdown operation failed.
//
// Parameter examples are for format illustration only. When you invoke the API, replace them with the region, resource identity, and configuration values queried for the current account.
//
// Use the service registration endpoint of the region where the target asset is located, and configure the Settings for the common parameter RegionId, such as cn-zhangjiakou. The product encoding and instance identity must match the target asset.
//
// This API operation returns only RequestId. Request acceptance does not mean that the business operation is completed. You should read back the status as described in the API documentation.
//
// @param tmpReq - DeleteDataMaskingRuleRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DeleteDataMaskingRuleResponse
func (client *Client) DeleteDataMaskingRuleWithOptions(tmpReq *DeleteDataMaskingRuleRequest, runtime *dara.RuntimeOptions) (_result *DeleteDataMaskingRuleResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &DeleteDataMaskingRuleShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.SubRuleList) {
		request.SubRuleListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.SubRuleList, dara.String("SubRuleList"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.EngineType) {
		query["EngineType"] = request.EngineType
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.ProductId) {
		query["ProductId"] = request.ProductId
	}

	if !dara.IsNil(request.SubRuleListShrink) {
		query["SubRuleList"] = request.SubRuleListShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DeleteDataMaskingRule"),
		Version:     dara.String("2026-01-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DeleteDataMaskingRuleResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Disables encryption for specified columns.
//
// Description:
//
// Disables encryption rules for specified columns in the same instance. SubRuleList precisely specifies databases, tables, and columns. If no rule is matched, no new operation object is created. The shutdown request is processed asynchronously. Use ListDataMaskingColumns to verify that the columns recover to NotEncrypted or that the target rules are removed. DeleteFailed indicates that the shutdown operation failed.
//
// Parameter examples are for format illustration only. When you invoke the API, replace them with the region, resource identity, and configuration values queried for the current account.
//
// Use the service registration endpoint of the region where the target asset is located, and configure the Settings for the common parameter RegionId, such as cn-zhangjiakou. The product encoding and instance identity must match the target asset.
//
// This API operation returns only RequestId. Request acceptance does not mean that the business operation is completed. You should read back the status as described in the API documentation.
//
// @param request - DeleteDataMaskingRuleRequest
//
// @return DeleteDataMaskingRuleResponse
func (client *Client) DeleteDataMaskingRule(request *DeleteDataMaskingRuleRequest) (_result *DeleteDataMaskingRuleResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DeleteDataMaskingRuleResponse{}
	_body, _err := client.DeleteDataMaskingRuleWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Asynchronously detects an OSS object by using a specified detection template, or queries the task status, rule hits, and sensitive data samples by using a result ID.
//
// Description:
//
// ### Submit a detection task
//
// Call DetectOssObject in the region where the bucket is located. Pass BucketRegionId, BucketName, ObjectKey, and TemplateId, and omit ResultId. Save the returned ResultId for subsequent queries. Omitting ResultId each time submits a new task.
//
// The following example uses template 10 to detect a CSV file. Replace the template ID and object information in the example with actual values.
//
// ```text
//
// BucketRegionId=cn-zhangjiakou
//
// BucketName=example-bucket
//
// ObjectKey=examples/devices.csv
//
// TemplateId=10
//
// ```
//
// ### Query detection results
//
// Use the account that submitted the task to call DetectOssObject again in the same region. Keep BucketRegionId, BucketName, and ObjectKey unchanged, and pass the ResultId returned during submission. You can omit TemplateId at this time.
//
// The following is an example of query parameters. Replace ResultId with the value returned during submission.
//
// ```text
//
// BucketRegionId=cn-zhangjiakou
//
// BucketName=example-bucket
//
// ObjectKey=examples/devices.csv
//
// ResultId=832bce4f-2bb5-40cb-9777-b4502ac955af
//
// ```
//
// - PROCESSING indicates that detection is in progress. Use the same ResultId to query again later.
//
// - SUCCESS indicates that detection is complete. Read Result.IsSensitive to determine whether sensitive data is matched.
//
// - FAILED indicates that detection failed. Troubleshoot the issue based on ErrorMessage.
//
// The task status cache is retained for 24 hours. Query it promptly. If scan_not_found is returned, verify the account, region, bucket, object name, and ResultId. You must resubmit the task after the task record expires.
//
// ### Interpret matched results
//
// For example, if one rule in a file is matched 100 times and the API returns 10 samples, RuleCount is 1, Count for the rule is 100, and SensitiveCount is 10.
//
// Data in SensitiveData may contain the original sensitive text. Restrict access permissions and avoid writing samples directly to logs.
//
// @param request - DetectOssObjectRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return DetectOssObjectResponse
func (client *Client) DetectOssObjectWithOptions(request *DetectOssObjectRequest, runtime *dara.RuntimeOptions) (_result *DetectOssObjectResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.BucketName) {
		query["BucketName"] = request.BucketName
	}

	if !dara.IsNil(request.BucketRegionId) {
		query["BucketRegionId"] = request.BucketRegionId
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.ObjectKey) {
		query["ObjectKey"] = request.ObjectKey
	}

	if !dara.IsNil(request.ResultId) {
		query["ResultId"] = request.ResultId
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("DetectOssObject"),
		Version:     dara.String("2026-01-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &DetectOssObjectResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Asynchronously detects an OSS object by using a specified detection template, or queries the task status, rule hits, and sensitive data samples by using a result ID.
//
// Description:
//
// ### Submit a detection task
//
// Call DetectOssObject in the region where the bucket is located. Pass BucketRegionId, BucketName, ObjectKey, and TemplateId, and omit ResultId. Save the returned ResultId for subsequent queries. Omitting ResultId each time submits a new task.
//
// The following example uses template 10 to detect a CSV file. Replace the template ID and object information in the example with actual values.
//
// ```text
//
// BucketRegionId=cn-zhangjiakou
//
// BucketName=example-bucket
//
// ObjectKey=examples/devices.csv
//
// TemplateId=10
//
// ```
//
// ### Query detection results
//
// Use the account that submitted the task to call DetectOssObject again in the same region. Keep BucketRegionId, BucketName, and ObjectKey unchanged, and pass the ResultId returned during submission. You can omit TemplateId at this time.
//
// The following is an example of query parameters. Replace ResultId with the value returned during submission.
//
// ```text
//
// BucketRegionId=cn-zhangjiakou
//
// BucketName=example-bucket
//
// ObjectKey=examples/devices.csv
//
// ResultId=832bce4f-2bb5-40cb-9777-b4502ac955af
//
// ```
//
// - PROCESSING indicates that detection is in progress. Use the same ResultId to query again later.
//
// - SUCCESS indicates that detection is complete. Read Result.IsSensitive to determine whether sensitive data is matched.
//
// - FAILED indicates that detection failed. Troubleshoot the issue based on ErrorMessage.
//
// The task status cache is retained for 24 hours. Query it promptly. If scan_not_found is returned, verify the account, region, bucket, object name, and ResultId. You must resubmit the task after the task record expires.
//
// ### Interpret matched results
//
// For example, if one rule in a file is matched 100 times and the API returns 10 samples, RuleCount is 1, Count for the rule is 100, and SensitiveCount is 10.
//
// Data in SensitiveData may contain the original sensitive text. Restrict access permissions and avoid writing samples directly to logs.
//
// @param request - DetectOssObjectRequest
//
// @return DetectOssObjectResponse
func (client *Client) DetectOssObject(request *DetectOssObjectRequest) (_result *DetectOssObjectResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &DetectOssObjectResponse{}
	_body, _err := client.DetectOssObjectWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the statistics on account permissions for column encryption.
//
// Description:
//
// Queries the permission statistics of database accounts in the current region by product scope. Plaintext accounts correspond to FullAccessCount. Restricted access and decryption-prohibited accounts are counted in RestrictedAccessCount and NoneAccessCount, respectively. The number of accounts without configured permissions can be obtained by subtracting the number of the preceding three types of accounts from TotalCount. This operation does not accept filter conditions such as instances, databases, tables, or columns.
//
// Parameter examples are for format illustration only. Replace them with the region, resource identity, and configuration values obtained from the current account when you invoke this operation.
//
// Use the service registration endpoint of the region where the target asset resides and configure the Settings for the common parameter RegionId, such as cn-zhangjiakou. The product encoding and instance identity must be consistent with those of the target asset.
//
// @param request - GetDataMaskingAccountCountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDataMaskingAccountCountResponse
func (client *Client) GetDataMaskingAccountCountWithOptions(request *GetDataMaskingAccountCountRequest, runtime *dara.RuntimeOptions) (_result *GetDataMaskingAccountCountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.ProductIds) {
		query["ProductIds"] = request.ProductIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDataMaskingAccountCount"),
		Version:     dara.String("2026-01-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDataMaskingAccountCountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the statistics on account permissions for column encryption.
//
// Description:
//
// Queries the permission statistics of database accounts in the current region by product scope. Plaintext accounts correspond to FullAccessCount. Restricted access and decryption-prohibited accounts are counted in RestrictedAccessCount and NoneAccessCount, respectively. The number of accounts without configured permissions can be obtained by subtracting the number of the preceding three types of accounts from TotalCount. This operation does not accept filter conditions such as instances, databases, tables, or columns.
//
// Parameter examples are for format illustration only. Replace them with the region, resource identity, and configuration values obtained from the current account when you invoke this operation.
//
// Use the service registration endpoint of the region where the target asset resides and configure the Settings for the common parameter RegionId, such as cn-zhangjiakou. The product encoding and instance identity must be consistent with those of the target asset.
//
// @param request - GetDataMaskingAccountCountRequest
//
// @return GetDataMaskingAccountCountResponse
func (client *Client) GetDataMaskingAccountCount(request *GetDataMaskingAccountCountRequest) (_result *GetDataMaskingAccountCountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetDataMaskingAccountCountResponse{}
	_body, _err := client.GetDataMaskingAccountCountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the statistics on the number of encrypted columns.
//
// Description:
//
// Queries the total number of columns, the number of sensitive columns, the number of encrypted columns, and the number of columns that failed to be encrypted by region, product, and categorization and classification template. This operation returns data for statistics cards and does not follow the filtering by instance, database name, table name, column name, or model in the column list.
//
// To be compatible with historical detection results, if the specified template yields no initial results and is not filtered by sensitivity level or detection model, a backoff to the built-in general detection results may occur. To strictly verify template attribution, use the sensitivity level or model conditions within the template for verification.
//
// Parameter examples are for format illustration only. When you invoke this operation, replace them with the region, resource identity, and configuration values obtained from the current account.
//
// Use the service registration endpoint of the region where the target asset is located and configure the Settings for the common parameter RegionId, such as cn-zhangjiakou. The product encoding and instance identity must match those of the target asset.
//
// @param request - GetDataMaskingColumnCountRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetDataMaskingColumnCountResponse
func (client *Client) GetDataMaskingColumnCountWithOptions(request *GetDataMaskingColumnCountRequest, runtime *dara.RuntimeOptions) (_result *GetDataMaskingColumnCountResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.ProductIds) {
		query["ProductIds"] = request.ProductIds
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetDataMaskingColumnCount"),
		Version:     dara.String("2026-01-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetDataMaskingColumnCountResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the statistics on the number of encrypted columns.
//
// Description:
//
// Queries the total number of columns, the number of sensitive columns, the number of encrypted columns, and the number of columns that failed to be encrypted by region, product, and categorization and classification template. This operation returns data for statistics cards and does not follow the filtering by instance, database name, table name, column name, or model in the column list.
//
// To be compatible with historical detection results, if the specified template yields no initial results and is not filtered by sensitivity level or detection model, a backoff to the built-in general detection results may occur. To strictly verify template attribution, use the sensitivity level or model conditions within the template for verification.
//
// Parameter examples are for format illustration only. When you invoke this operation, replace them with the region, resource identity, and configuration values obtained from the current account.
//
// Use the service registration endpoint of the region where the target asset is located and configure the Settings for the common parameter RegionId, such as cn-zhangjiakou. The product encoding and instance identity must match those of the target asset.
//
// @param request - GetDataMaskingColumnCountRequest
//
// @return GetDataMaskingColumnCountResponse
func (client *Client) GetDataMaskingColumnCount(request *GetDataMaskingColumnCountRequest) (_result *GetDataMaskingColumnCountResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetDataMaskingColumnCountResponse{}
	_body, _err := client.GetDataMaskingColumnCountWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the engine and kernel attributes of an instance.
//
// Description:
//
// Queries the instance engine, current kernel version, maintenance window, and KMS encryption support. After a kernel upgrade, you can read back CurrentKernelVersion to verify the target version. If ErrorCode or ErrorMessage is present, handle the property query exception first.
//
// Parameter examples are for format illustration only. When you call the API, replace them with the region, resource ID, and configuration values obtained from the current account.
//
// Use the endpoint of the region where the target asset is located and set the common parameter RegionId, such as cn-zhangjiakou. The product code and instance ID must match the target asset.
//
// @param request - GetInstanceAttributeRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return GetInstanceAttributeResponse
func (client *Client) GetInstanceAttributeWithOptions(request *GetInstanceAttributeRequest, runtime *dara.RuntimeOptions) (_result *GetInstanceAttributeResponse, _err error) {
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

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.ProductId) {
		query["ProductId"] = request.ProductId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("GetInstanceAttribute"),
		Version:     dara.String("2026-01-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &GetInstanceAttributeResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the engine and kernel attributes of an instance.
//
// Description:
//
// Queries the instance engine, current kernel version, maintenance window, and KMS encryption support. After a kernel upgrade, you can read back CurrentKernelVersion to verify the target version. If ErrorCode or ErrorMessage is present, handle the property query exception first.
//
// Parameter examples are for format illustration only. When you call the API, replace them with the region, resource ID, and configuration values obtained from the current account.
//
// Use the endpoint of the region where the target asset is located and set the common parameter RegionId, such as cn-zhangjiakou. The product code and instance ID must match the target asset.
//
// @param request - GetInstanceAttributeRequest
//
// @return GetInstanceAttributeResponse
func (client *Client) GetInstanceAttribute(request *GetInstanceAttributeRequest) (_result *GetInstanceAttributeResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &GetInstanceAttributeResponse{}
	_body, _err := client.GetInstanceAttributeWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Performs a paging query of audit risk rules and returns rule information, alert statistics, and handling statuses. You can filter results by rule name, rule category, instance, or risk level.
//
// @param request - ListAuditRiskRulesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListAuditRiskRulesResponse
func (client *Client) ListAuditRiskRulesWithOptions(request *ListAuditRiskRulesRequest, runtime *dara.RuntimeOptions) (_result *ListAuditRiskRulesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AlarmSource) {
		query["AlarmSource"] = request.AlarmSource
	}

	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.HandleEndTime) {
		query["HandleEndTime"] = request.HandleEndTime
	}

	if !dara.IsNil(request.HandleStartTime) {
		query["HandleStartTime"] = request.HandleStartTime
	}

	if !dara.IsNil(request.HandleStatus) {
		query["HandleStatus"] = request.HandleStatus
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.RuleCategoryId) {
		query["RuleCategoryId"] = request.RuleCategoryId
	}

	if !dara.IsNil(request.RuleCategoryIds) {
		query["RuleCategoryIds"] = request.RuleCategoryIds
	}

	if !dara.IsNil(request.RuleId) {
		query["RuleId"] = request.RuleId
	}

	if !dara.IsNil(request.RuleName) {
		query["RuleName"] = request.RuleName
	}

	if !dara.IsNil(request.WarnLevel) {
		query["WarnLevel"] = request.WarnLevel
	}

	if !dara.IsNil(request.WarnLevelName) {
		query["WarnLevelName"] = request.WarnLevelName
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListAuditRiskRules"),
		Version:     dara.String("2026-01-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListAuditRiskRulesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Performs a paging query of audit risk rules and returns rule information, alert statistics, and handling statuses. You can filter results by rule name, rule category, instance, or risk level.
//
// @param request - ListAuditRiskRulesRequest
//
// @return ListAuditRiskRulesResponse
func (client *Client) ListAuditRiskRules(request *ListAuditRiskRulesRequest) (_result *ListAuditRiskRulesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListAuditRiskRulesResponse{}
	_body, _err := client.ListAuditRiskRulesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries data table columns and detection results.
//
// Description:
//
// Performs a paging query for the columns in a data table and the detection results. If both DataAssetSourceId and InstanceName are specified, DataAssetSourceId takes precedence. In PostgreSQL and Oracle scenarios, you can use the schema.table format for TableName and pass the corresponding EngineType. To query the execution status of column encryption, call ListDataMaskingColumns.
//
// To be compatible with historical detection results, if the specified template has no first-screen results and is not filtered by sensitivity level or detection model, the results may fall back to the built-in general detection results. If strict template attribution is required, use the level or model conditions within the template for verification.
//
// The parameter examples are for format illustration only. Replace them with the region, resource ID, and configuration values obtained from the current account when you invoke the API.
//
// Use the endpoint of the region where the target asset is located, and set the common parameter RegionId, such as cn-zhangjiakou. The product code and instance ID must match the target asset.
//
// @param request - ListColumnsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListColumnsResponse
func (client *Client) ListColumnsWithOptions(request *ListColumnsRequest, runtime *dara.RuntimeOptions) (_result *ListColumnsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.DataAssetSourceId) {
		query["DataAssetSourceId"] = request.DataAssetSourceId
	}

	if !dara.IsNil(request.DataSourceName) {
		query["DataSourceName"] = request.DataSourceName
	}

	if !dara.IsNil(request.EngineType) {
		query["EngineType"] = request.EngineType
	}

	if !dara.IsNil(request.InstanceName) {
		query["InstanceName"] = request.InstanceName
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
	}

	if !dara.IsNil(request.OnlyColumnName) {
		query["OnlyColumnName"] = request.OnlyColumnName
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.RiskLevelId) {
		query["RiskLevelId"] = request.RiskLevelId
	}

	if !dara.IsNil(request.RuleId) {
		query["RuleId"] = request.RuleId
	}

	if !dara.IsNil(request.TableName) {
		query["TableName"] = request.TableName
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListColumns"),
		Version:     dara.String("2026-01-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListColumnsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries data table columns and detection results.
//
// Description:
//
// Performs a paging query for the columns in a data table and the detection results. If both DataAssetSourceId and InstanceName are specified, DataAssetSourceId takes precedence. In PostgreSQL and Oracle scenarios, you can use the schema.table format for TableName and pass the corresponding EngineType. To query the execution status of column encryption, call ListDataMaskingColumns.
//
// To be compatible with historical detection results, if the specified template has no first-screen results and is not filtered by sensitivity level or detection model, the results may fall back to the built-in general detection results. If strict template attribution is required, use the level or model conditions within the template for verification.
//
// The parameter examples are for format illustration only. Replace them with the region, resource ID, and configuration values obtained from the current account when you invoke the API.
//
// Use the endpoint of the region where the target asset is located, and set the common parameter RegionId, such as cn-zhangjiakou. The product code and instance ID must match the target asset.
//
// @param request - ListColumnsRequest
//
// @return ListColumnsResponse
func (client *Client) ListColumns(request *ListColumnsRequest) (_result *ListColumnsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListColumnsResponse{}
	_body, _err := client.ListColumnsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries database accounts and column encryption permissions.
//
// Description:
//
// Performs a paged query. This paging operation retrieves database accounts and their column encryption access permissions. This operation is used to select plaintext accounts when creating rules, and to verify AuthRole, EncryptionKeyMode, and ExpireTime before and after modifying account access permissions. AccountName filters by the exact database account name. When creating a column encryption rule or modifying account access permissions, set UserList[].AccountId to Items[].AccountName. Items[].Id is only the ID of the Data Security Center (DSC) data asset account record and is not used for account access permissions configuration.
//
// Parameter examples are for format illustration only. Replace them with the region, resource identity, and configuration values obtained from the current account when you invoke the API.
//
// Use the service registration endpoint of the region where the target asset is located and configure the Settings for the common parameter RegionId, such as cn-zhangjiakou. The product encoding and instance identity must match the target asset.
//
// @param request - ListDataAssetAccountsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDataAssetAccountsResponse
func (client *Client) ListDataAssetAccountsWithOptions(request *ListDataAssetAccountsRequest, runtime *dara.RuntimeOptions) (_result *ListDataAssetAccountsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.AccountName) {
		query["AccountName"] = request.AccountName
	}

	if !dara.IsNil(request.AuthDb) {
		query["AuthDb"] = request.AuthDb
	}

	if !dara.IsNil(request.AuthRole) {
		query["AuthRole"] = request.AuthRole
	}

	if !dara.IsNil(request.BizType) {
		query["BizType"] = request.BizType
	}

	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.ProductIds) {
		query["ProductIds"] = request.ProductIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDataAssetAccounts"),
		Version:     dara.String("2026-01-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDataAssetAccountsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries database accounts and column encryption permissions.
//
// Description:
//
// Performs a paged query. This paging operation retrieves database accounts and their column encryption access permissions. This operation is used to select plaintext accounts when creating rules, and to verify AuthRole, EncryptionKeyMode, and ExpireTime before and after modifying account access permissions. AccountName filters by the exact database account name. When creating a column encryption rule or modifying account access permissions, set UserList[].AccountId to Items[].AccountName. Items[].Id is only the ID of the Data Security Center (DSC) data asset account record and is not used for account access permissions configuration.
//
// Parameter examples are for format illustration only. Replace them with the region, resource identity, and configuration values obtained from the current account when you invoke the API.
//
// Use the service registration endpoint of the region where the target asset is located and configure the Settings for the common parameter RegionId, such as cn-zhangjiakou. The product encoding and instance identity must match the target asset.
//
// @param request - ListDataAssetAccountsRequest
//
// @return ListDataAssetAccountsResponse
func (client *Client) ListDataAssetAccounts(request *ListDataAssetAccountsRequest) (_result *ListDataAssetAccountsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListDataAssetAccountsResponse{}
	_body, _err := client.ListDataAssetAccountsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the column encryption status and detection results.
//
// Description:
//
// Performs a paged query on columns and their encryption status, sensitivity levels, and detection models. Supports paging and combined filtering by template, product, instance, database, table, column name, model, and sensitivity level. Use this operation to read back data after the creation or shutdown of a rule. Processing and Deleting are intermediate states, while Failed and DeleteFailed indicate operation failures. The capitalization of the RiskLeveLId parameter name must be preserved exactly as written.
//
// When querying by product, use a single ProductId or the corresponding ProductCode. The current column query cannot rely on ProductIds for multi-product filtering. Query each product separately for multiple products.
//
// To ensure compatibility with historical detection results, if the specified template yields no initial results and is not filtered by sensitivity level or detection model, the results may fall back to the built-in general detection results. To strictly verify template attribution, use the level or model conditions within the template simultaneously.
//
// Parameter examples are for format illustration only. Replace them with the region, resource identifiers, and configuration values obtained from the current account when making a call.
//
// Use the service registration endpoint of the region where the target asset is located and specify the Settings for the common parameter RegionId, such as cn-zhangjiakou. The product encoding and instance identity must match the target asset.
//
// @param request - ListDataMaskingColumnsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDataMaskingColumnsResponse
func (client *Client) ListDataMaskingColumnsWithOptions(request *ListDataMaskingColumnsRequest, runtime *dara.RuntimeOptions) (_result *ListDataMaskingColumnsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ColumnName) {
		query["ColumnName"] = request.ColumnName
	}

	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.DbName) {
		query["DbName"] = request.DbName
	}

	if !dara.IsNil(request.EngineType) {
		query["EngineType"] = request.EngineType
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.MaskingStatus) {
		query["MaskingStatus"] = request.MaskingStatus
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

	if !dara.IsNil(request.ProductIds) {
		query["ProductIds"] = request.ProductIds
	}

	if !dara.IsNil(request.RiskLeveLId) {
		query["RiskLeveLId"] = request.RiskLeveLId
	}

	if !dara.IsNil(request.RiskLevelIds) {
		query["RiskLevelIds"] = request.RiskLevelIds
	}

	if !dara.IsNil(request.TableName) {
		query["TableName"] = request.TableName
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	if !dara.IsNil(request.TemplateRuleIds) {
		query["TemplateRuleIds"] = request.TemplateRuleIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDataMaskingColumns"),
		Version:     dara.String("2026-01-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDataMaskingColumnsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the column encryption status and detection results.
//
// Description:
//
// Performs a paged query on columns and their encryption status, sensitivity levels, and detection models. Supports paging and combined filtering by template, product, instance, database, table, column name, model, and sensitivity level. Use this operation to read back data after the creation or shutdown of a rule. Processing and Deleting are intermediate states, while Failed and DeleteFailed indicate operation failures. The capitalization of the RiskLeveLId parameter name must be preserved exactly as written.
//
// When querying by product, use a single ProductId or the corresponding ProductCode. The current column query cannot rely on ProductIds for multi-product filtering. Query each product separately for multiple products.
//
// To ensure compatibility with historical detection results, if the specified template yields no initial results and is not filtered by sensitivity level or detection model, the results may fall back to the built-in general detection results. To strictly verify template attribution, use the level or model conditions within the template simultaneously.
//
// Parameter examples are for format illustration only. Replace them with the region, resource identifiers, and configuration values obtained from the current account when making a call.
//
// Use the service registration endpoint of the region where the target asset is located and specify the Settings for the common parameter RegionId, such as cn-zhangjiakou. The product encoding and instance identity must match the target asset.
//
// @param request - ListDataMaskingColumnsRequest
//
// @return ListDataMaskingColumnsResponse
func (client *Client) ListDataMaskingColumns(request *ListDataMaskingColumnsRequest) (_result *ListDataMaskingColumnsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListDataMaskingColumnsResponse{}
	_body, _err := client.ListDataMaskingColumnsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the column encryption algorithms supported by an instance.
//
// Description:
//
// Queries the available column encryption algorithms for a specified instance and the reasons for any restrictions on each algorithm. Before selecting an algorithm, check the ErrorCode and ErrorMessage of the corresponding item. Do not assume that all instances support the same set of algorithms.
//
// Parameter examples are for format illustration only. When you invoke the API, replace them with the region, resource identities, and configuration values obtained from the current account.
//
// Use the service registration endpoint of the region where the target asset is located and configure the Settings for the common parameter RegionId, such as cn-zhangjiakou. The product encoding and instance identity must match the target asset.
//
// @param request - ListDataMaskingEncryptionAlgorithmsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDataMaskingEncryptionAlgorithmsResponse
func (client *Client) ListDataMaskingEncryptionAlgorithmsWithOptions(request *ListDataMaskingEncryptionAlgorithmsRequest, runtime *dara.RuntimeOptions) (_result *ListDataMaskingEncryptionAlgorithmsResponse, _err error) {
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

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.ProductId) {
		query["ProductId"] = request.ProductId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDataMaskingEncryptionAlgorithms"),
		Version:     dara.String("2026-01-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDataMaskingEncryptionAlgorithmsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the column encryption algorithms supported by an instance.
//
// Description:
//
// Queries the available column encryption algorithms for a specified instance and the reasons for any restrictions on each algorithm. Before selecting an algorithm, check the ErrorCode and ErrorMessage of the corresponding item. Do not assume that all instances support the same set of algorithms.
//
// Parameter examples are for format illustration only. When you invoke the API, replace them with the region, resource identities, and configuration values obtained from the current account.
//
// Use the service registration endpoint of the region where the target asset is located and configure the Settings for the common parameter RegionId, such as cn-zhangjiakou. The product encoding and instance identity must match the target asset.
//
// @param request - ListDataMaskingEncryptionAlgorithmsRequest
//
// @return ListDataMaskingEncryptionAlgorithmsResponse
func (client *Client) ListDataMaskingEncryptionAlgorithms(request *ListDataMaskingEncryptionAlgorithmsRequest) (_result *ListDataMaskingEncryptionAlgorithmsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListDataMaskingEncryptionAlgorithmsResponse{}
	_body, _err := client.ListDataMaskingEncryptionAlgorithmsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries column-encrypted instances.
//
// Description:
//
// Performs a paged query for column encryption instances and supports conditions such as product, detection template, database, table, and column. The scope of instance-level status filtering differs from that of column-level status filtering. To find all unencrypted sensitive columns, first enumerate the instances of the target product, and then use ListDataMaskingColumns to filter by NotEncrypted to avoid missing partially encrypted instances.
//
// When exact filtering by EngineType is required, you must use paging to read all candidates and filter by the returned values because some query paths do not apply this parameter. The matching semantics of InstanceId vary with query combinations. Verify the complete instance identity returned for exact positioning.
//
// Parameter examples are for format illustration only. Replace them with the region, resource identity, and configuration values obtained from the current account when you invoke the operation.
//
// Use the service registration endpoint of the region where the target asset is located and configure the Settings for the common parameter RegionId, such as cn-zhangjiakou. The product encoding and instance identity must match the target asset.
//
// @param request - ListDataMaskingInstancesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDataMaskingInstancesResponse
func (client *Client) ListDataMaskingInstancesWithOptions(request *ListDataMaskingInstancesRequest, runtime *dara.RuntimeOptions) (_result *ListDataMaskingInstancesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ColumnName) {
		query["ColumnName"] = request.ColumnName
	}

	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.DbName) {
		query["DbName"] = request.DbName
	}

	if !dara.IsNil(request.EngineType) {
		query["EngineType"] = request.EngineType
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.ManagedAccount) {
		query["ManagedAccount"] = request.ManagedAccount
	}

	if !dara.IsNil(request.MaskingStatus) {
		query["MaskingStatus"] = request.MaskingStatus
	}

	if !dara.IsNil(request.ModelTagId) {
		query["ModelTagId"] = request.ModelTagId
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

	if !dara.IsNil(request.ProductIds) {
		query["ProductIds"] = request.ProductIds
	}

	if !dara.IsNil(request.RiskLevelId) {
		query["RiskLevelId"] = request.RiskLevelId
	}

	if !dara.IsNil(request.RiskLevelIds) {
		query["RiskLevelIds"] = request.RiskLevelIds
	}

	if !dara.IsNil(request.TableName) {
		query["TableName"] = request.TableName
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	if !dara.IsNil(request.TemplateRuleIds) {
		query["TemplateRuleIds"] = request.TemplateRuleIds
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDataMaskingInstances"),
		Version:     dara.String("2026-01-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDataMaskingInstancesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries column-encrypted instances.
//
// Description:
//
// Performs a paged query for column encryption instances and supports conditions such as product, detection template, database, table, and column. The scope of instance-level status filtering differs from that of column-level status filtering. To find all unencrypted sensitive columns, first enumerate the instances of the target product, and then use ListDataMaskingColumns to filter by NotEncrypted to avoid missing partially encrypted instances.
//
// When exact filtering by EngineType is required, you must use paging to read all candidates and filter by the returned values because some query paths do not apply this parameter. The matching semantics of InstanceId vary with query combinations. Verify the complete instance identity returned for exact positioning.
//
// Parameter examples are for format illustration only. Replace them with the region, resource identity, and configuration values obtained from the current account when you invoke the operation.
//
// Use the service registration endpoint of the region where the target asset is located and configure the Settings for the common parameter RegionId, such as cn-zhangjiakou. The product encoding and instance identity must match the target asset.
//
// @param request - ListDataMaskingInstancesRequest
//
// @return ListDataMaskingInstancesResponse
func (client *Client) ListDataMaskingInstances(request *ListDataMaskingInstancesRequest) (_result *ListDataMaskingInstancesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListDataMaskingInstancesResponse{}
	_body, _err := client.ListDataMaskingInstancesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the databases of an instance.
//
// Description:
//
// Performs a paged query for paging through managed data sources. In relational database scenarios, locate the instance by using ProductCode and InstanceId, and select a database from Items[].DbName. This operation queries the database inventory and does not filter by data categorization and classification templates.
//
// The parameter examples are for format illustration only. Replace them with the region, resource identity, and configuration values obtained from the current account when you invoke the operation.
//
// Use the endpoint for service registration in the region where the target asset is located, and configure the RegionId common parameter in Settings, such as cn-zhangjiakou. The product encoding and instance identity must match the target asset.
//
// @param request - ListDataSourcesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListDataSourcesResponse
func (client *Client) ListDataSourcesWithOptions(request *ListDataSourcesRequest, runtime *dara.RuntimeOptions) (_result *ListDataSourcesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.ConnectStatus) {
		query["ConnectStatus"] = request.ConnectStatus
	}

	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.DataAssetId) {
		query["DataAssetId"] = request.DataAssetId
	}

	if !dara.IsNil(request.DataSourceId) {
		query["DataSourceId"] = request.DataSourceId
	}

	if !dara.IsNil(request.DbName) {
		query["DbName"] = request.DbName
	}

	if !dara.IsNil(request.EngineType) {
		query["EngineType"] = request.EngineType
	}

	if !dara.IsNil(request.IdentifyStatus) {
		query["IdentifyStatus"] = request.IdentifyStatus
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.MaxResults) {
		query["MaxResults"] = request.MaxResults
	}

	if !dara.IsNil(request.NextToken) {
		query["NextToken"] = request.NextToken
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.Port) {
		query["Port"] = request.Port
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.ProductId) {
		query["ProductId"] = request.ProductId
	}

	if !dara.IsNil(request.SourceIp) {
		query["SourceIp"] = request.SourceIp
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListDataSources"),
		Version:     dara.String("2026-01-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListDataSourcesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the databases of an instance.
//
// Description:
//
// Performs a paged query for paging through managed data sources. In relational database scenarios, locate the instance by using ProductCode and InstanceId, and select a database from Items[].DbName. This operation queries the database inventory and does not filter by data categorization and classification templates.
//
// The parameter examples are for format illustration only. Replace them with the region, resource identity, and configuration values obtained from the current account when you invoke the operation.
//
// Use the endpoint for service registration in the region where the target asset is located, and configure the RegionId common parameter in Settings, such as cn-zhangjiakou. The product encoding and instance identity must match the target asset.
//
// @param request - ListDataSourcesRequest
//
// @return ListDataSourcesResponse
func (client *Client) ListDataSources(request *ListDataSourcesRequest) (_result *ListDataSourcesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListDataSourcesResponse{}
	_body, _err := client.ListDataSourcesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the detection models in a template.
//
// Description:
//
// Queries valid detection models in a specified template and returns a RuleList. If TemplateId is not specified, the currently enabled template is used. The model ID is obtained from RuleList[].Id and can be used to filter TemplateRuleIds. Parameter examples are for format illustration only. When you call this operation, replace them with the region, resource IDs, and configuration values of the current account.
//
// @param request - ListIdentifyModelsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListIdentifyModelsResponse
func (client *Client) ListIdentifyModelsWithOptions(request *ListIdentifyModelsRequest, runtime *dara.RuntimeOptions) (_result *ListIdentifyModelsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FeatureType) {
		query["FeatureType"] = request.FeatureType
	}

	if !dara.IsNil(request.FilterAuditModel) {
		query["FilterAuditModel"] = request.FilterAuditModel
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListIdentifyModels"),
		Version:     dara.String("2026-01-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListIdentifyModelsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the detection models in a template.
//
// Description:
//
// Queries valid detection models in a specified template and returns a RuleList. If TemplateId is not specified, the currently enabled template is used. The model ID is obtained from RuleList[].Id and can be used to filter TemplateRuleIds. Parameter examples are for format illustration only. When you call this operation, replace them with the region, resource IDs, and configuration values of the current account.
//
// @param request - ListIdentifyModelsRequest
//
// @return ListIdentifyModelsResponse
func (client *Client) ListIdentifyModels(request *ListIdentifyModelsRequest) (_result *ListIdentifyModelsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListIdentifyModelsResponse{}
	_body, _err := client.ListIdentifyModelsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the available KMS keys for column encryption.
//
// Description:
//
// Queries the identities and aliases of available KMS keys for the column encryption configuration of a specified instance. Before using a KMS key, verify the key status and usage conditions by invoking the DescribeKey operation of KMS. This operation does not return the plaintext of the key.
//
// The parameter examples are for format illustration only. When you invoke this operation, replace them with the region, resource identities, and configuration values obtained from the current account.
//
// Use the service registration endpoint of the region where the target asset is located and configure the Settings for the common parameter RegionId, such as cn-zhangjiakou. The product encoding and instance identity must match the target asset.
//
// @param request - ListKmsKeysRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListKmsKeysResponse
func (client *Client) ListKmsKeysWithOptions(request *ListKmsKeysRequest, runtime *dara.RuntimeOptions) (_result *ListKmsKeysResponse, _err error) {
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

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.ProductId) {
		query["ProductId"] = request.ProductId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListKmsKeys"),
		Version:     dara.String("2026-01-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListKmsKeysResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the available KMS keys for column encryption.
//
// Description:
//
// Queries the identities and aliases of available KMS keys for the column encryption configuration of a specified instance. Before using a KMS key, verify the key status and usage conditions by invoking the DescribeKey operation of KMS. This operation does not return the plaintext of the key.
//
// The parameter examples are for format illustration only. When you invoke this operation, replace them with the region, resource identities, and configuration values obtained from the current account.
//
// Use the service registration endpoint of the region where the target asset is located and configure the Settings for the common parameter RegionId, such as cn-zhangjiakou. The product encoding and instance identity must match the target asset.
//
// @param request - ListKmsKeysRequest
//
// @return ListKmsKeysResponse
func (client *Client) ListKmsKeys(request *ListKmsKeysRequest) (_result *ListKmsKeysResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListKmsKeysResponse{}
	_body, _err := client.ListKmsKeysWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the kernel versions available for upgrade.
//
// Description:
//
// Queries the available kernel versions for an instance. To upgrade, select the target version from KernelVersions[].KernelVersion. Do not manually construct the version number.
//
// The parameter examples are for format illustration only. When calling this operation, replace them with the region, resource ID, and configuration values obtained for the current account.
//
// Use the endpoint of the region where the target asset is located, and set the common parameter RegionId, such as cn-zhangjiakou. The product code and instance ID must match the target asset.
//
// @param request - ListMiniEngineVersionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListMiniEngineVersionsResponse
func (client *Client) ListMiniEngineVersionsWithOptions(request *ListMiniEngineVersionsRequest, runtime *dara.RuntimeOptions) (_result *ListMiniEngineVersionsResponse, _err error) {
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

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.ProductId) {
		query["ProductId"] = request.ProductId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListMiniEngineVersions"),
		Version:     dara.String("2026-01-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListMiniEngineVersionsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the kernel versions available for upgrade.
//
// Description:
//
// Queries the available kernel versions for an instance. To upgrade, select the target version from KernelVersions[].KernelVersion. Do not manually construct the version number.
//
// The parameter examples are for format illustration only. When calling this operation, replace them with the region, resource ID, and configuration values obtained for the current account.
//
// Use the endpoint of the region where the target asset is located, and set the common parameter RegionId, such as cn-zhangjiakou. The product code and instance ID must match the target asset.
//
// @param request - ListMiniEngineVersionsRequest
//
// @return ListMiniEngineVersionsResponse
func (client *Client) ListMiniEngineVersions(request *ListMiniEngineVersionsRequest) (_result *ListMiniEngineVersionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListMiniEngineVersionsResponse{}
	_body, _err := client.ListMiniEngineVersionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the regions where assets are located.
//
// Description:
//
// Queries the list of regions where the assets owned by the current account are located, which is used to select the RegionId for subsequent region-specific API operations. You can filter the regions based on whether auditing and detection are enabled. The returned region list is not equivalent to the list of all regions supported by cloud services.
//
// The parameter examples are for illustrative purposes only. When you call this operation, replace them with the regions, resource IDs, and configuration values obtained by querying the current account.
//
// @param request - ListRegionsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListRegionsResponse
func (client *Client) ListRegionsWithOptions(request *ListRegionsRequest, runtime *dara.RuntimeOptions) (_result *ListRegionsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Audited) {
		query["Audited"] = request.Audited
	}

	if !dara.IsNil(request.Identified) {
		query["Identified"] = request.Identified
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.LoadAll) {
		query["LoadAll"] = request.LoadAll
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListRegions"),
		Version:     dara.String("2026-01-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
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
// Queries the regions where assets are located.
//
// Description:
//
// Queries the list of regions where the assets owned by the current account are located, which is used to select the RegionId for subsequent region-specific API operations. You can filter the regions based on whether auditing and detection are enabled. The returned region list is not equivalent to the list of all regions supported by cloud services.
//
// The parameter examples are for illustrative purposes only. When you call this operation, replace them with the regions, resource IDs, and configuration values obtained by querying the current account.
//
// @param request - ListRegionsRequest
//
// @return ListRegionsResponse
func (client *Client) ListRegions(request *ListRegionsRequest) (_result *ListRegionsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListRegionsResponse{}
	_body, _err := client.ListRegionsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the sensitivity levels of a template.
//
// Description:
//
// Queries the sensitivity levels in a data classification template. Pass the level ID in subsequent queries. Do not use level names such as S1 or S2 directly as the RiskLevelId. Parameter examples are for format illustration only. Replace them with the region, resource identifiers, and configuration values obtained from the current account when making the call.
//
// @param request - ListRiskLevelsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListRiskLevelsResponse
func (client *Client) ListRiskLevelsWithOptions(request *ListRiskLevelsRequest, runtime *dara.RuntimeOptions) (_result *ListRiskLevelsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.FeatureType) {
		query["FeatureType"] = request.FeatureType
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListRiskLevels"),
		Version:     dara.String("2026-01-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListRiskLevelsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the sensitivity levels of a template.
//
// Description:
//
// Queries the sensitivity levels in a data classification template. Pass the level ID in subsequent queries. Do not use level names such as S1 or S2 directly as the RiskLevelId. Parameter examples are for format illustration only. Replace them with the region, resource identifiers, and configuration values obtained from the current account when making the call.
//
// @param request - ListRiskLevelsRequest
//
// @return ListRiskLevelsResponse
func (client *Client) ListRiskLevels(request *ListRiskLevelsRequest) (_result *ListRiskLevelsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListRiskLevelsResponse{}
	_body, _err := client.ListRiskLevelsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries database tables.
//
// Description:
//
// Queries database tables and detection results in a database by using paging. For relational databases, pass DataAssetSourceId=instance identity and DataSourceName=database name. Table names in PostgreSQL and Oracle may contain a schema prefix. Pass the table name as is for subsequent column queries.
//
// To be compatible with historical detection results, if the specified template has no initial results and is not filtered by sensitivity level or detection model, the results may fall back to the built-in general detection results. To strictly verify the template attribution, use the level or model conditions within the template for verification.
//
// The parameter examples are for format illustration only. Replace them with the region, resource identities, and configuration values obtained from the current account when you invoke the API.
//
// Use the endpoint of the region where the target asset is located, and set the common parameter RegionId, such as cn-zhangjiakou. The product code and instance identity must match the target asset.
//
// @param request - ListTablesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListTablesResponse
func (client *Client) ListTablesWithOptions(request *ListTablesRequest, runtime *dara.RuntimeOptions) (_result *ListTablesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.DataAssetSourceId) {
		query["DataAssetSourceId"] = request.DataAssetSourceId
	}

	if !dara.IsNil(request.DataSourceName) {
		query["DataSourceName"] = request.DataSourceName
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.Marker) {
		query["Marker"] = request.Marker
	}

	if !dara.IsNil(request.Name) {
		query["Name"] = request.Name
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

	if !dara.IsNil(request.RiskLevelId) {
		query["RiskLevelId"] = request.RiskLevelId
	}

	if !dara.IsNil(request.RuleId) {
		query["RuleId"] = request.RuleId
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListTables"),
		Version:     dara.String("2026-01-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListTablesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries database tables.
//
// Description:
//
// Queries database tables and detection results in a database by using paging. For relational databases, pass DataAssetSourceId=instance identity and DataSourceName=database name. Table names in PostgreSQL and Oracle may contain a schema prefix. Pass the table name as is for subsequent column queries.
//
// To be compatible with historical detection results, if the specified template has no initial results and is not filtered by sensitivity level or detection model, the results may fall back to the built-in general detection results. To strictly verify the template attribution, use the level or model conditions within the template for verification.
//
// The parameter examples are for format illustration only. Replace them with the region, resource identities, and configuration values obtained from the current account when you invoke the API.
//
// Use the endpoint of the region where the target asset is located, and set the common parameter RegionId, such as cn-zhangjiakou. The product code and instance identity must match the target asset.
//
// @param request - ListTablesRequest
//
// @return ListTablesResponse
func (client *Client) ListTables(request *ListTablesRequest) (_result *ListTablesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListTablesResponse{}
	_body, _err := client.ListTablesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries classification and grading templates.
//
// Description:
//
// Queries the classification and grading templates available for the current account. Use Items[].Id as the TemplateId for subsequent API operations. The detection model and sensitivity level must be from the same template. Parameter examples are for format illustration only. Replace them with the region, resource identifiers, and configuration values obtained from the current account when making the call.
//
// @param request - ListTemplatesRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListTemplatesResponse
func (client *Client) ListTemplatesWithOptions(request *ListTemplatesRequest, runtime *dara.RuntimeOptions) (_result *ListTemplatesResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CurrentPage) {
		query["CurrentPage"] = request.CurrentPage
	}

	if !dara.IsNil(request.FeatureType) {
		query["FeatureType"] = request.FeatureType
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.PageSize) {
		query["PageSize"] = request.PageSize
	}

	if !dara.IsNil(request.UsageScenario) {
		query["UsageScenario"] = request.UsageScenario
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListTemplates"),
		Version:     dara.String("2026-01-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListTemplatesResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries classification and grading templates.
//
// Description:
//
// Queries the classification and grading templates available for the current account. Use Items[].Id as the TemplateId for subsequent API operations. The detection model and sensitivity level must be from the same template. Parameter examples are for format illustration only. Replace them with the region, resource identifiers, and configuration values obtained from the current account when making the call.
//
// @param request - ListTemplatesRequest
//
// @return ListTemplatesResponse
func (client *Client) ListTemplates(request *ListTemplatesRequest) (_result *ListTemplatesResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListTemplatesResponse{}
	_body, _err := client.ListTemplatesWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Queries the summary of sensitive data.
//
// Description:
//
// Queries sensitive data statistics summarized by overview, data catalog, or region. If CountType is set to 41, overview statistics are returned. If CountType is set to 42, data catalog statistics for a specified product are returned. If CountType is set to 43, data aggregated by region and template is returned. The column encryption console uses CountType=43 and ProductCodeList to obtain region and template candidates. The statistics may be derived from generated summary results and do not indicate that a recently initiated synchronization or encryption operation has been completed.
//
// Parameter examples are for format illustration only. When calling the API, replace them with the regions, resource identifiers, and configuration values obtained from the current account.
//
// @param request - ListTotalSensitiveInfoRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return ListTotalSensitiveInfoResponse
func (client *Client) ListTotalSensitiveInfoWithOptions(request *ListTotalSensitiveInfoRequest, runtime *dara.RuntimeOptions) (_result *ListTotalSensitiveInfoResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.CountType) {
		query["CountType"] = request.CountType
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.ProductCodeList) {
		query["ProductCodeList"] = request.ProductCodeList
	}

	if !dara.IsNil(request.TemplateId) {
		query["TemplateId"] = request.TemplateId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("ListTotalSensitiveInfo"),
		Version:     dara.String("2026-01-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &ListTotalSensitiveInfoResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Queries the summary of sensitive data.
//
// Description:
//
// Queries sensitive data statistics summarized by overview, data catalog, or region. If CountType is set to 41, overview statistics are returned. If CountType is set to 42, data catalog statistics for a specified product are returned. If CountType is set to 43, data aggregated by region and template is returned. The column encryption console uses CountType=43 and ProductCodeList to obtain region and template candidates. The statistics may be derived from generated summary results and do not indicate that a recently initiated synchronization or encryption operation has been completed.
//
// Parameter examples are for format illustration only. When calling the API, replace them with the regions, resource identifiers, and configuration values obtained from the current account.
//
// @param request - ListTotalSensitiveInfoRequest
//
// @return ListTotalSensitiveInfoResponse
func (client *Client) ListTotalSensitiveInfo(request *ListTotalSensitiveInfoRequest) (_result *ListTotalSensitiveInfoResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &ListTotalSensitiveInfoResponse{}
	_body, _err := client.ListTotalSensitiveInfoWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Synchronizes the assets of a specified product in a region.
//
// Description:
//
// Triggers asset synchronization for a specified product in the current region. The scope applies to the product and region, and is not limited to a specific instance. A successful request only indicates that the request is accepted. You can then verify asset changes by checking the lists of instances, databases, tables, and columns. This operation does not return a public node identity for polling.
//
// Parameter examples are provided for format illustration only. Replace them with the region, resource identity, and configuration values obtained from the current account when you invoke this operation.
//
// Use the service registration endpoint of the region where the target assets reside and the Settings for the common parameter RegionId, such as cn-zhangjiakou. The product encoding and instance identity must match those of the target assets.
//
// This operation returns only the RequestId. Acceptance of the request does not mean that the operation is complete. You should query the status as described in the operation description.
//
// @param request - SyncDataAssetsRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return SyncDataAssetsResponse
func (client *Client) SyncDataAssetsWithOptions(request *SyncDataAssetsRequest, runtime *dara.RuntimeOptions) (_result *SyncDataAssetsResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("SyncDataAssets"),
		Version:     dara.String("2026-01-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &SyncDataAssetsResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Synchronizes the assets of a specified product in a region.
//
// Description:
//
// Triggers asset synchronization for a specified product in the current region. The scope applies to the product and region, and is not limited to a specific instance. A successful request only indicates that the request is accepted. You can then verify asset changes by checking the lists of instances, databases, tables, and columns. This operation does not return a public node identity for polling.
//
// Parameter examples are provided for format illustration only. Replace them with the region, resource identity, and configuration values obtained from the current account when you invoke this operation.
//
// Use the service registration endpoint of the region where the target assets reside and the Settings for the common parameter RegionId, such as cn-zhangjiakou. The product encoding and instance identity must match those of the target assets.
//
// This operation returns only the RequestId. Acceptance of the request does not mean that the operation is complete. You should query the status as described in the operation description.
//
// @param request - SyncDataAssetsRequest
//
// @return SyncDataAssetsResponse
func (client *Client) SyncDataAssets(request *SyncDataAssetsRequest) (_result *SyncDataAssetsResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &SyncDataAssetsResponse{}
	_body, _err := client.SyncDataAssetsWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Modifies the column encryption algorithm and key for an instance.
//
// Description:
//
// Modifies the instance-level column encryption algorithm and key configuration, which affects the column encryption configuration of the instance. The current implementation supports ApsaraDB RDS for MySQL and PolarDB-X 2.0. Query the algorithms and keys supported by the instance first. This operation does not have the EncryptionKeyMode parameter. Configure it according to the usage conditions of EncryptionKeyId. After a successful request, read back the instance encryption configuration and column status. Do not determine completion solely based on the RequestId.
//
// The parameter examples are for format illustration only. Replace them with the region, resource identity, and configuration values obtained from the current account when you invoke the operation.
//
// Use the service registration endpoint of the region where the target asset is located, and configure the Settings for the common parameter RegionId, such as cn-zhangjiakou. The product encoding and instance identity must match the target asset.
//
// This operation returns only the RequestId. Request acceptance does not mean the business operation is complete. Read back the status as described in the operation description.
//
// @param request - UpdateDataMaskingEncryptionAlgorithmRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDataMaskingEncryptionAlgorithmResponse
func (client *Client) UpdateDataMaskingEncryptionAlgorithmWithOptions(request *UpdateDataMaskingEncryptionAlgorithmRequest, runtime *dara.RuntimeOptions) (_result *UpdateDataMaskingEncryptionAlgorithmResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = request.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	query := map[string]interface{}{}
	if !dara.IsNil(request.EncryptionAlgorithm) {
		query["EncryptionAlgorithm"] = request.EncryptionAlgorithm
	}

	if !dara.IsNil(request.EncryptionKeyId) {
		query["EncryptionKeyId"] = request.EncryptionKeyId
	}

	if !dara.IsNil(request.InstanceId) {
		query["InstanceId"] = request.InstanceId
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.ProductId) {
		query["ProductId"] = request.ProductId
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDataMaskingEncryptionAlgorithm"),
		Version:     dara.String("2026-01-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDataMaskingEncryptionAlgorithmResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Modifies the column encryption algorithm and key for an instance.
//
// Description:
//
// Modifies the instance-level column encryption algorithm and key configuration, which affects the column encryption configuration of the instance. The current implementation supports ApsaraDB RDS for MySQL and PolarDB-X 2.0. Query the algorithms and keys supported by the instance first. This operation does not have the EncryptionKeyMode parameter. Configure it according to the usage conditions of EncryptionKeyId. After a successful request, read back the instance encryption configuration and column status. Do not determine completion solely based on the RequestId.
//
// The parameter examples are for format illustration only. Replace them with the region, resource identity, and configuration values obtained from the current account when you invoke the operation.
//
// Use the service registration endpoint of the region where the target asset is located, and configure the Settings for the common parameter RegionId, such as cn-zhangjiakou. The product encoding and instance identity must match the target asset.
//
// This operation returns only the RequestId. Request acceptance does not mean the business operation is complete. Read back the status as described in the operation description.
//
// @param request - UpdateDataMaskingEncryptionAlgorithmRequest
//
// @return UpdateDataMaskingEncryptionAlgorithmResponse
func (client *Client) UpdateDataMaskingEncryptionAlgorithm(request *UpdateDataMaskingEncryptionAlgorithmRequest) (_result *UpdateDataMaskingEncryptionAlgorithmResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateDataMaskingEncryptionAlgorithmResponse{}
	_body, _err := client.UpdateDataMaskingEncryptionAlgorithmWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Configures column encryption permissions for multiple database accounts.
//
// Description:
//
// Configures the same column encryption access permissions for a batch of database accounts. UserList can include accounts from different instances of the same product in the same region. Each item must include InstanceId and AccountId. fullAccess allows plaintext access, restrictedAccess allows restricted access, and noneAccess prohibits decryption and is supported only by specific DPI engines and key patterns. Only fullAccess supports an expiration time. After a successful request, invoke ListDataAssetAccounts to verify the configuration.
//
// The parameter examples are for format illustration only. When you invoke this operation, replace them with the region, resource identities, and configuration values of the current account.
//
// Use the service registration endpoint of the region where the target asset is located and configure the Settings for the common parameter RegionId, such as cn-zhangjiakou. The product encoding and instance identity must match those of the target asset.
//
// This operation returns only RequestId. A successful request does not indicate that the operation is completed. You must verify the status as described in the operation description.
//
// @param tmpReq - UpdateDataMaskingUsersRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpdateDataMaskingUsersResponse
func (client *Client) UpdateDataMaskingUsersWithOptions(tmpReq *UpdateDataMaskingUsersRequest, runtime *dara.RuntimeOptions) (_result *UpdateDataMaskingUsersResponse, _err error) {
	if dara.BoolValue(client.EnableValidate) == true {
		_err = tmpReq.Validate()
		if _err != nil {
			return _result, _err
		}
	}
	request := &UpdateDataMaskingUsersShrinkRequest{}
	openapiutil.Convert(tmpReq, request)
	if !dara.IsNil(tmpReq.UserList) {
		request.UserListShrink = openapiutil.ArrayToStringWithSpecifiedStyle(tmpReq.UserList, dara.String("UserList"), dara.String("json"))
	}

	query := map[string]interface{}{}
	if !dara.IsNil(request.AuthRole) {
		query["AuthRole"] = request.AuthRole
	}

	if !dara.IsNil(request.ExpireTime) {
		query["ExpireTime"] = request.ExpireTime
	}

	if !dara.IsNil(request.ExpireTimeOperation) {
		query["ExpireTimeOperation"] = request.ExpireTimeOperation
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.ProductId) {
		query["ProductId"] = request.ProductId
	}

	if !dara.IsNil(request.UserListShrink) {
		query["UserList"] = request.UserListShrink
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpdateDataMaskingUsers"),
		Version:     dara.String("2026-01-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpdateDataMaskingUsersResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Configures column encryption permissions for multiple database accounts.
//
// Description:
//
// Configures the same column encryption access permissions for a batch of database accounts. UserList can include accounts from different instances of the same product in the same region. Each item must include InstanceId and AccountId. fullAccess allows plaintext access, restrictedAccess allows restricted access, and noneAccess prohibits decryption and is supported only by specific DPI engines and key patterns. Only fullAccess supports an expiration time. After a successful request, invoke ListDataAssetAccounts to verify the configuration.
//
// The parameter examples are for format illustration only. When you invoke this operation, replace them with the region, resource identities, and configuration values of the current account.
//
// Use the service registration endpoint of the region where the target asset is located and configure the Settings for the common parameter RegionId, such as cn-zhangjiakou. The product encoding and instance identity must match those of the target asset.
//
// This operation returns only RequestId. A successful request does not indicate that the operation is completed. You must verify the status as described in the operation description.
//
// @param request - UpdateDataMaskingUsersRequest
//
// @return UpdateDataMaskingUsersResponse
func (client *Client) UpdateDataMaskingUsers(request *UpdateDataMaskingUsersRequest) (_result *UpdateDataMaskingUsersResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpdateDataMaskingUsersResponse{}
	_body, _err := client.UpdateDataMaskingUsersWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}

// Summary:
//
// Upgrades the database kernel of an instance.
//
// Description:
//
// Upgrades the database kernel of a specified instance at a selected time. Invoke ListMiniEngineVersions to select a version, and check the current status and maintenance window of the instance. If you set UpgradeTime to SpecifyTime, you must provide a future SwitchTime. PolarDB-X 2.0 does not support the SpecifyTime options. The upgrade is an asynchronous operation. Invoke GetInstanceAttribute to check the CurrentKernelVersion and verify the result.
//
// Parameter examples are provided for format illustration only. When you invoke this operation, replace them with the region, resource identity, and configuration values of your current account.
//
// Use the service registration endpoint of the region where the target asset is located and configure the Settings for the common parameter RegionId, such as cn-zhangjiakou. The product encoding and instance identity must match the target asset.
//
// This operation returns only RequestId. Request acceptance does not indicate that the operation is complete. Check the status as described in the operation description.
//
// @param request - UpgradeKernelVersionRequest
//
// @param runtime - runtime options for this request RuntimeOptions
//
// @return UpgradeKernelVersionResponse
func (client *Client) UpgradeKernelVersionWithOptions(request *UpgradeKernelVersionRequest, runtime *dara.RuntimeOptions) (_result *UpgradeKernelVersionResponse, _err error) {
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

	if !dara.IsNil(request.KernelVersion) {
		query["KernelVersion"] = request.KernelVersion
	}

	if !dara.IsNil(request.Lang) {
		query["Lang"] = request.Lang
	}

	if !dara.IsNil(request.ProductCode) {
		query["ProductCode"] = request.ProductCode
	}

	if !dara.IsNil(request.ProductId) {
		query["ProductId"] = request.ProductId
	}

	if !dara.IsNil(request.SwitchTime) {
		query["SwitchTime"] = request.SwitchTime
	}

	if !dara.IsNil(request.UpgradeTime) {
		query["UpgradeTime"] = request.UpgradeTime
	}

	req := &openapiutil.OpenApiRequest{
		Query: openapiutil.Query(query),
	}
	params := &openapiutil.Params{
		Action:      dara.String("UpgradeKernelVersion"),
		Version:     dara.String("2026-01-20"),
		Protocol:    dara.String("HTTPS"),
		Pathname:    dara.String("/"),
		Method:      dara.String("POST"),
		AuthType:    dara.String("AK"),
		Style:       dara.String("RPC"),
		ReqBodyType: dara.String("formData"),
		BodyType:    dara.String("json"),
	}
	_result = &UpgradeKernelVersionResponse{}
	_body, _err := client.CallApi(params, req, runtime)
	if _err != nil {
		return _result, _err
	}
	_err = dara.Convert(_body, &_result)
	return _result, _err
}

// Summary:
//
// Upgrades the database kernel of an instance.
//
// Description:
//
// Upgrades the database kernel of a specified instance at a selected time. Invoke ListMiniEngineVersions to select a version, and check the current status and maintenance window of the instance. If you set UpgradeTime to SpecifyTime, you must provide a future SwitchTime. PolarDB-X 2.0 does not support the SpecifyTime options. The upgrade is an asynchronous operation. Invoke GetInstanceAttribute to check the CurrentKernelVersion and verify the result.
//
// Parameter examples are provided for format illustration only. When you invoke this operation, replace them with the region, resource identity, and configuration values of your current account.
//
// Use the service registration endpoint of the region where the target asset is located and configure the Settings for the common parameter RegionId, such as cn-zhangjiakou. The product encoding and instance identity must match the target asset.
//
// This operation returns only RequestId. Request acceptance does not indicate that the operation is complete. Check the status as described in the operation description.
//
// @param request - UpgradeKernelVersionRequest
//
// @return UpgradeKernelVersionResponse
func (client *Client) UpgradeKernelVersion(request *UpgradeKernelVersionRequest) (_result *UpgradeKernelVersionResponse, _err error) {
	runtime := &dara.RuntimeOptions{}
	_result = &UpgradeKernelVersionResponse{}
	_body, _err := client.UpgradeKernelVersionWithOptions(request, runtime)
	if _err != nil {
		return _result, _err
	}
	_result = _body
	return _result, _err
}
