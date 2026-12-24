// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMcpsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *ListMcpsResponseBody
	GetCode() *string
	SetHttpStatusCode(v int32) *ListMcpsResponseBody
	GetHttpStatusCode() *int32
	SetItems(v []*ListMcpsResponseBodyItems) *ListMcpsResponseBody
	GetItems() []*ListMcpsResponseBodyItems
	SetMaxResults(v int32) *ListMcpsResponseBody
	GetMaxResults() *int32
	SetMessage(v string) *ListMcpsResponseBody
	GetMessage() *string
	SetNextToken(v string) *ListMcpsResponseBody
	GetNextToken() *string
	SetRequestId(v string) *ListMcpsResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *ListMcpsResponseBody
	GetSuccess() *bool
	SetTotalCount(v int64) *ListMcpsResponseBody
	GetTotalCount() *int64
}

type ListMcpsResponseBody struct {
	// The business status code.
	//
	// example:
	//
	// Success
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The list data.
	Items []*ListMcpsResponseBodyItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// The maximum number of entries to return per page.
	//
	// example:
	//
	// 20
	MaxResults *int32 `json:"maxResults,omitempty" xml:"maxResults,omitempty"`
	// The response message.
	//
	// example:
	//
	// Request processed successfully
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The pagination token for the next page.
	//
	// example:
	//
	// next-page-token
	NextToken *string `json:"nextToken,omitempty" xml:"nextToken,omitempty"`
	// The request ID.
	//
	// example:
	//
	// A1B2C3D4-E5F6-47A8-90AB-CDEF12345678
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request is successful.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
	// The total number of records.
	//
	// example:
	//
	// 100
	TotalCount *int64 `json:"totalCount,omitempty" xml:"totalCount,omitempty"`
}

func (s ListMcpsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBody) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBody) GetCode() *string {
	return s.Code
}

func (s *ListMcpsResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *ListMcpsResponseBody) GetItems() []*ListMcpsResponseBodyItems {
	return s.Items
}

func (s *ListMcpsResponseBody) GetMaxResults() *int32 {
	return s.MaxResults
}

func (s *ListMcpsResponseBody) GetMessage() *string {
	return s.Message
}

func (s *ListMcpsResponseBody) GetNextToken() *string {
	return s.NextToken
}

func (s *ListMcpsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListMcpsResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *ListMcpsResponseBody) GetTotalCount() *int64 {
	return s.TotalCount
}

func (s *ListMcpsResponseBody) SetCode(v string) *ListMcpsResponseBody {
	s.Code = &v
	return s
}

func (s *ListMcpsResponseBody) SetHttpStatusCode(v int32) *ListMcpsResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *ListMcpsResponseBody) SetItems(v []*ListMcpsResponseBodyItems) *ListMcpsResponseBody {
	s.Items = v
	return s
}

func (s *ListMcpsResponseBody) SetMaxResults(v int32) *ListMcpsResponseBody {
	s.MaxResults = &v
	return s
}

func (s *ListMcpsResponseBody) SetMessage(v string) *ListMcpsResponseBody {
	s.Message = &v
	return s
}

func (s *ListMcpsResponseBody) SetNextToken(v string) *ListMcpsResponseBody {
	s.NextToken = &v
	return s
}

func (s *ListMcpsResponseBody) SetRequestId(v string) *ListMcpsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListMcpsResponseBody) SetSuccess(v bool) *ListMcpsResponseBody {
	s.Success = &v
	return s
}

func (s *ListMcpsResponseBody) SetTotalCount(v int64) *ListMcpsResponseBody {
	s.TotalCount = &v
	return s
}

func (s *ListMcpsResponseBody) Validate() error {
	if s.Items != nil {
		for _, item := range s.Items {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListMcpsResponseBodyItems struct {
	// The list of MCP service addresses.
	Addresses []*string `json:"addresses,omitempty" xml:"addresses,omitempty" type:"Repeated"`
	// The applied revision number.
	//
	// example:
	//
	// 1
	AppliedRevision *int64 `json:"appliedRevision,omitempty" xml:"appliedRevision,omitempty"`
	// The applied sources and tool selection. This field is returned only when includeVirtualConfig is set to true.
	AppliedVirtualConfig *ListMcpsResponseBodyItemsAppliedVirtualConfig `json:"appliedVirtualConfig,omitempty" xml:"appliedVirtualConfig,omitempty" type:"Struct"`
	// The backend authentication configuration. The enabled field specifies whether the configuration is enabled. The directProxy field specifies custom authentication headers for the direct proxy. The httpToMcp field specifies the list of OpenAPI credentials for HTTP_TO_MCP.
	Auth *ListMcpsResponseBodyItemsAuth `json:"auth,omitempty" xml:"auth,omitempty" type:"Struct"`
	// The saved legacy or modern backend policy, which is separate from the transport indicated by protocol and does not indicate verification. This field is not saved for newly created CODE_PACKAGE. For historical CODE_PACKAGE, the existing value does not control Function Compute session affinity or gateway protocol. For the actual protocol, refer to OriginProbe.LastResult.ActualConfiguration.BackendMcpProtocol. Returns null for historically unspecified values and HTTP_TO_MCP.
	//
	// example:
	//
	// modern
	BackendMcpProtocol *string `json:"backendMcpProtocol,omitempty" xml:"backendMcpProtocol,omitempty"`
	// The time when the MCP was created, in ISO 8601 UTC format.
	//
	// example:
	//
	// 2026-08-23T00:00:00Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// The custom tags. Multiple tags are supported.
	CustomTags []*string `json:"customTags,omitempty" xml:"customTags,omitempty" type:"Repeated"`
	// The deployment configuration for code-deployed MCP.
	DeploymentConfig *ListMcpsResponseBodyItemsDeploymentConfig `json:"deploymentConfig,omitempty" xml:"deploymentConfig,omitempty" type:"Struct"`
	// The description.
	//
	// example:
	//
	// A sample description that illustrates the purpose of the resource
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The MCP endpoint that can be invoked by users or agents. This field is empty before the deployment is completed.
	//
	// example:
	//
	// https://example.com/mcp
	Endpoint *string `json:"endpoint,omitempty" xml:"endpoint,omitempty"`
	// The name of the Function Compute function corresponding to the CODE_PACKAGE MCP. This field is empty before deployment is complete or for other MCP types.
	//
	// example:
	//
	// agentcore-mcp-example
	FunctionName *string `json:"functionName,omitempty" xml:"functionName,omitempty"`
	// The ID of the most recent tool validation for the current target assembly.
	//
	// example:
	//
	// val-1234567890
	LastValidationId *string `json:"lastValidationId,omitempty" xml:"lastValidationId,omitempty"`
	// The validation status of the current target assembly. Valid values: PENDING, RUNNING, PAUSED, COMPLETED, PARTIAL_FAILED, FAILED, and CANCELED. After a batch task is completed, the status is determined as COMPLETED or PARTIAL_FAILED based on the result of the current MCP. To view details, call the GetMcp operation.
	//
	// example:
	//
	// COMPLETED
	LastValidationStatus *string `json:"lastValidationStatus,omitempty" xml:"lastValidationStatus,omitempty"`
	// The MCP source marketplace template.
	MarketSource *ListMcpsResponseBodyItemsMarketSource `json:"marketSource,omitempty" xml:"marketSource,omitempty" type:"Struct"`
	// The MCP service ID.
	//
	// example:
	//
	// mcp-1234567890abcdef
	McpServerId *string `json:"mcpServerId,omitempty" xml:"mcpServerId,omitempty"`
	// The name.
	//
	// example:
	//
	// mcp-example
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The official usage tag, which is managed by the server.
	//
	// example:
	//
	// KNOWLEDGE_BASE
	OfficialTag *string `json:"officialTag,omitempty" xml:"officialTag,omitempty"`
	// Reuses the read-only progress of existing release tasks. It does not change the primary status of the resource and is empty when there is no historical operation information.
	Operation *ListMcpsResponseBodyItemsOperation `json:"operation,omitempty" xml:"operation,omitempty" type:"Struct"`
	// The ID of the most recent virtual MCP publish task. You can use this ID to query and locate asynchronous publish results.
	//
	// example:
	//
	// task-1234567890
	OperationTaskId *string `json:"operationTaskId,omitempty" xml:"operationTaskId,omitempty"`
	// Returns the minimal origin verification summary of the most recent task only for code deployment. It is empty for direct proxy and HTTP-to-MCP. Queries do not trigger probing.
	OriginProbe *ListMcpsResponseBodyItemsOriginProbe `json:"originProbe,omitempty" xml:"originProbe,omitempty" type:"Struct"`
	// The optional saved origin MCP protocol date display metadata in YYYY-MM-DD format. It can be specified during creation and modified during updates. If omitted during an update, the current value is retained. It is only used for saving and displaying information. It is not a software version, does not restrict the external gateway protocol, does not control backend requests, and does not indicate that real-time verification has passed. Returns null if omitted during creation and not updated, historically missing, or HTTP_TO_MCP. No default value.
	//
	// example:
	//
	// 2025-03-26
	OriginProtocolVersion *string `json:"originProtocolVersion,omitempty" xml:"originProtocolVersion,omitempty"`
	// The access permission mode. PUBLIC indicates public access. CONTROLLED indicates access controlled by permission rules.
	//
	// example:
	//
	// CONTROLLED
	PermissionMode *string `json:"permissionMode,omitempty" xml:"permissionMode,omitempty"`
	// The MCP protocol.
	//
	// example:
	//
	// SSE
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
	// Read-only. Records the image address and digest read from Function Compute (FC) for the current active deployment. The deployment still uses the tag in deploymentConfig.containerConfiguration.image. This field is not used as a deployment input parameter. This field is empty when the deployment is not yet active or the image digest is not obtained.
	//
	// example:
	//
	// registry.example.com/mcp@sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
	ResolvedImageUri *string `json:"resolvedImageUri,omitempty" xml:"resolvedImageUri,omitempty"`
	// The target revision number.
	//
	// example:
	//
	// 2
	Revision *int64 `json:"revision,omitempty" xml:"revision,omitempty"`
	// The number of selected sources.
	//
	// example:
	//
	// 2
	SourceCount *int32 `json:"sourceCount,omitempty" xml:"sourceCount,omitempty"`
	// The status.
	//
	// example:
	//
	// CREATING
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The reason for the status.
	//
	// example:
	//
	// Resource processing is complete
	StatusReason *string `json:"statusReason,omitempty" xml:"statusReason,omitempty"`
	// The security reason code for the virtual MCP publish failure.
	//
	// example:
	//
	// PublishFailed
	StatusReasonCode *string `json:"statusReasonCode,omitempty" xml:"statusReasonCode,omitempty"`
	// The Swagger configuration.
	//
	// example:
	//
	// {"type":"object"}
	SwaggerConfig *string `json:"swaggerConfig,omitempty" xml:"swaggerConfig,omitempty"`
	// The number of selected tools.
	//
	// example:
	//
	// 5
	ToolCount *int32 `json:"toolCount,omitempty" xml:"toolCount,omitempty"`
	// The type.
	//
	// example:
	//
	// file
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The time when the MCP was last updated, in ISO 8601 UTC format.
	//
	// example:
	//
	// 2026-08-23T01:00:00Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
	// Indicates whether the MCP is still subject to the usage constraints of the official template.
	UsageActive *bool `json:"usageActive,omitempty" xml:"usageActive,omitempty"`
	// The target sources and tool selection. This field is returned only when includeVirtualConfig is set to true.
	VirtualConfig *ListMcpsResponseBodyItemsVirtualConfig `json:"virtualConfig,omitempty" xml:"virtualConfig,omitempty" type:"Struct"`
}

func (s ListMcpsResponseBodyItems) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItems) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItems) GetAddresses() []*string {
	return s.Addresses
}

func (s *ListMcpsResponseBodyItems) GetAppliedRevision() *int64 {
	return s.AppliedRevision
}

func (s *ListMcpsResponseBodyItems) GetAppliedVirtualConfig() *ListMcpsResponseBodyItemsAppliedVirtualConfig {
	return s.AppliedVirtualConfig
}

func (s *ListMcpsResponseBodyItems) GetAuth() *ListMcpsResponseBodyItemsAuth {
	return s.Auth
}

func (s *ListMcpsResponseBodyItems) GetBackendMcpProtocol() *string {
	return s.BackendMcpProtocol
}

func (s *ListMcpsResponseBodyItems) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *ListMcpsResponseBodyItems) GetCustomTags() []*string {
	return s.CustomTags
}

func (s *ListMcpsResponseBodyItems) GetDeploymentConfig() *ListMcpsResponseBodyItemsDeploymentConfig {
	return s.DeploymentConfig
}

func (s *ListMcpsResponseBodyItems) GetDescription() *string {
	return s.Description
}

func (s *ListMcpsResponseBodyItems) GetEndpoint() *string {
	return s.Endpoint
}

func (s *ListMcpsResponseBodyItems) GetFunctionName() *string {
	return s.FunctionName
}

func (s *ListMcpsResponseBodyItems) GetLastValidationId() *string {
	return s.LastValidationId
}

func (s *ListMcpsResponseBodyItems) GetLastValidationStatus() *string {
	return s.LastValidationStatus
}

func (s *ListMcpsResponseBodyItems) GetMarketSource() *ListMcpsResponseBodyItemsMarketSource {
	return s.MarketSource
}

func (s *ListMcpsResponseBodyItems) GetMcpServerId() *string {
	return s.McpServerId
}

func (s *ListMcpsResponseBodyItems) GetName() *string {
	return s.Name
}

func (s *ListMcpsResponseBodyItems) GetOfficialTag() *string {
	return s.OfficialTag
}

func (s *ListMcpsResponseBodyItems) GetOperation() *ListMcpsResponseBodyItemsOperation {
	return s.Operation
}

func (s *ListMcpsResponseBodyItems) GetOperationTaskId() *string {
	return s.OperationTaskId
}

func (s *ListMcpsResponseBodyItems) GetOriginProbe() *ListMcpsResponseBodyItemsOriginProbe {
	return s.OriginProbe
}

func (s *ListMcpsResponseBodyItems) GetOriginProtocolVersion() *string {
	return s.OriginProtocolVersion
}

func (s *ListMcpsResponseBodyItems) GetPermissionMode() *string {
	return s.PermissionMode
}

func (s *ListMcpsResponseBodyItems) GetProtocol() *string {
	return s.Protocol
}

func (s *ListMcpsResponseBodyItems) GetResolvedImageUri() *string {
	return s.ResolvedImageUri
}

func (s *ListMcpsResponseBodyItems) GetRevision() *int64 {
	return s.Revision
}

func (s *ListMcpsResponseBodyItems) GetSourceCount() *int32 {
	return s.SourceCount
}

func (s *ListMcpsResponseBodyItems) GetStatus() *string {
	return s.Status
}

func (s *ListMcpsResponseBodyItems) GetStatusReason() *string {
	return s.StatusReason
}

func (s *ListMcpsResponseBodyItems) GetStatusReasonCode() *string {
	return s.StatusReasonCode
}

func (s *ListMcpsResponseBodyItems) GetSwaggerConfig() *string {
	return s.SwaggerConfig
}

func (s *ListMcpsResponseBodyItems) GetToolCount() *int32 {
	return s.ToolCount
}

func (s *ListMcpsResponseBodyItems) GetType() *string {
	return s.Type
}

func (s *ListMcpsResponseBodyItems) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *ListMcpsResponseBodyItems) GetUsageActive() *bool {
	return s.UsageActive
}

func (s *ListMcpsResponseBodyItems) GetVirtualConfig() *ListMcpsResponseBodyItemsVirtualConfig {
	return s.VirtualConfig
}

func (s *ListMcpsResponseBodyItems) SetAddresses(v []*string) *ListMcpsResponseBodyItems {
	s.Addresses = v
	return s
}

func (s *ListMcpsResponseBodyItems) SetAppliedRevision(v int64) *ListMcpsResponseBodyItems {
	s.AppliedRevision = &v
	return s
}

func (s *ListMcpsResponseBodyItems) SetAppliedVirtualConfig(v *ListMcpsResponseBodyItemsAppliedVirtualConfig) *ListMcpsResponseBodyItems {
	s.AppliedVirtualConfig = v
	return s
}

func (s *ListMcpsResponseBodyItems) SetAuth(v *ListMcpsResponseBodyItemsAuth) *ListMcpsResponseBodyItems {
	s.Auth = v
	return s
}

func (s *ListMcpsResponseBodyItems) SetBackendMcpProtocol(v string) *ListMcpsResponseBodyItems {
	s.BackendMcpProtocol = &v
	return s
}

func (s *ListMcpsResponseBodyItems) SetCreatedAt(v string) *ListMcpsResponseBodyItems {
	s.CreatedAt = &v
	return s
}

func (s *ListMcpsResponseBodyItems) SetCustomTags(v []*string) *ListMcpsResponseBodyItems {
	s.CustomTags = v
	return s
}

func (s *ListMcpsResponseBodyItems) SetDeploymentConfig(v *ListMcpsResponseBodyItemsDeploymentConfig) *ListMcpsResponseBodyItems {
	s.DeploymentConfig = v
	return s
}

func (s *ListMcpsResponseBodyItems) SetDescription(v string) *ListMcpsResponseBodyItems {
	s.Description = &v
	return s
}

func (s *ListMcpsResponseBodyItems) SetEndpoint(v string) *ListMcpsResponseBodyItems {
	s.Endpoint = &v
	return s
}

func (s *ListMcpsResponseBodyItems) SetFunctionName(v string) *ListMcpsResponseBodyItems {
	s.FunctionName = &v
	return s
}

func (s *ListMcpsResponseBodyItems) SetLastValidationId(v string) *ListMcpsResponseBodyItems {
	s.LastValidationId = &v
	return s
}

func (s *ListMcpsResponseBodyItems) SetLastValidationStatus(v string) *ListMcpsResponseBodyItems {
	s.LastValidationStatus = &v
	return s
}

func (s *ListMcpsResponseBodyItems) SetMarketSource(v *ListMcpsResponseBodyItemsMarketSource) *ListMcpsResponseBodyItems {
	s.MarketSource = v
	return s
}

func (s *ListMcpsResponseBodyItems) SetMcpServerId(v string) *ListMcpsResponseBodyItems {
	s.McpServerId = &v
	return s
}

func (s *ListMcpsResponseBodyItems) SetName(v string) *ListMcpsResponseBodyItems {
	s.Name = &v
	return s
}

func (s *ListMcpsResponseBodyItems) SetOfficialTag(v string) *ListMcpsResponseBodyItems {
	s.OfficialTag = &v
	return s
}

func (s *ListMcpsResponseBodyItems) SetOperation(v *ListMcpsResponseBodyItemsOperation) *ListMcpsResponseBodyItems {
	s.Operation = v
	return s
}

func (s *ListMcpsResponseBodyItems) SetOperationTaskId(v string) *ListMcpsResponseBodyItems {
	s.OperationTaskId = &v
	return s
}

func (s *ListMcpsResponseBodyItems) SetOriginProbe(v *ListMcpsResponseBodyItemsOriginProbe) *ListMcpsResponseBodyItems {
	s.OriginProbe = v
	return s
}

func (s *ListMcpsResponseBodyItems) SetOriginProtocolVersion(v string) *ListMcpsResponseBodyItems {
	s.OriginProtocolVersion = &v
	return s
}

func (s *ListMcpsResponseBodyItems) SetPermissionMode(v string) *ListMcpsResponseBodyItems {
	s.PermissionMode = &v
	return s
}

func (s *ListMcpsResponseBodyItems) SetProtocol(v string) *ListMcpsResponseBodyItems {
	s.Protocol = &v
	return s
}

func (s *ListMcpsResponseBodyItems) SetResolvedImageUri(v string) *ListMcpsResponseBodyItems {
	s.ResolvedImageUri = &v
	return s
}

func (s *ListMcpsResponseBodyItems) SetRevision(v int64) *ListMcpsResponseBodyItems {
	s.Revision = &v
	return s
}

func (s *ListMcpsResponseBodyItems) SetSourceCount(v int32) *ListMcpsResponseBodyItems {
	s.SourceCount = &v
	return s
}

func (s *ListMcpsResponseBodyItems) SetStatus(v string) *ListMcpsResponseBodyItems {
	s.Status = &v
	return s
}

func (s *ListMcpsResponseBodyItems) SetStatusReason(v string) *ListMcpsResponseBodyItems {
	s.StatusReason = &v
	return s
}

func (s *ListMcpsResponseBodyItems) SetStatusReasonCode(v string) *ListMcpsResponseBodyItems {
	s.StatusReasonCode = &v
	return s
}

func (s *ListMcpsResponseBodyItems) SetSwaggerConfig(v string) *ListMcpsResponseBodyItems {
	s.SwaggerConfig = &v
	return s
}

func (s *ListMcpsResponseBodyItems) SetToolCount(v int32) *ListMcpsResponseBodyItems {
	s.ToolCount = &v
	return s
}

func (s *ListMcpsResponseBodyItems) SetType(v string) *ListMcpsResponseBodyItems {
	s.Type = &v
	return s
}

func (s *ListMcpsResponseBodyItems) SetUpdatedAt(v string) *ListMcpsResponseBodyItems {
	s.UpdatedAt = &v
	return s
}

func (s *ListMcpsResponseBodyItems) SetUsageActive(v bool) *ListMcpsResponseBodyItems {
	s.UsageActive = &v
	return s
}

func (s *ListMcpsResponseBodyItems) SetVirtualConfig(v *ListMcpsResponseBodyItemsVirtualConfig) *ListMcpsResponseBodyItems {
	s.VirtualConfig = v
	return s
}

func (s *ListMcpsResponseBodyItems) Validate() error {
	if s.AppliedVirtualConfig != nil {
		if err := s.AppliedVirtualConfig.Validate(); err != nil {
			return err
		}
	}
	if s.Auth != nil {
		if err := s.Auth.Validate(); err != nil {
			return err
		}
	}
	if s.DeploymentConfig != nil {
		if err := s.DeploymentConfig.Validate(); err != nil {
			return err
		}
	}
	if s.MarketSource != nil {
		if err := s.MarketSource.Validate(); err != nil {
			return err
		}
	}
	if s.Operation != nil {
		if err := s.Operation.Validate(); err != nil {
			return err
		}
	}
	if s.OriginProbe != nil {
		if err := s.OriginProbe.Validate(); err != nil {
			return err
		}
	}
	if s.VirtualConfig != nil {
		if err := s.VirtualConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListMcpsResponseBodyItemsAppliedVirtualConfig struct {
	// The source MCPs selected for the virtual MCP. This field is required for virtual MCPs. Specify 1 to 10 different source MCPs.
	Sources []*ListMcpsResponseBodyItemsAppliedVirtualConfigSources `json:"sources,omitempty" xml:"sources,omitempty" type:"Repeated"`
}

func (s ListMcpsResponseBodyItemsAppliedVirtualConfig) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsAppliedVirtualConfig) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsAppliedVirtualConfig) GetSources() []*ListMcpsResponseBodyItemsAppliedVirtualConfigSources {
	return s.Sources
}

func (s *ListMcpsResponseBodyItemsAppliedVirtualConfig) SetSources(v []*ListMcpsResponseBodyItemsAppliedVirtualConfigSources) *ListMcpsResponseBodyItemsAppliedVirtualConfig {
	s.Sources = v
	return s
}

func (s *ListMcpsResponseBodyItemsAppliedVirtualConfig) Validate() error {
	if s.Sources != nil {
		for _, item := range s.Sources {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListMcpsResponseBodyItemsAppliedVirtualConfigSources struct {
	// The source MCP ID in the current workspace. This field is required for virtual MCPs.
	//
	// example:
	//
	// mcp-server-source-1
	McpServerId *string `json:"mcpServerId,omitempty" xml:"mcpServerId,omitempty"`
	// The manually selected tools. This field is required for virtual MCPs. Specify at least one tool per source and up to 100 tools across all sources.
	Tools []*ListMcpsResponseBodyItemsAppliedVirtualConfigSourcesTools `json:"tools,omitempty" xml:"tools,omitempty" type:"Repeated"`
}

func (s ListMcpsResponseBodyItemsAppliedVirtualConfigSources) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsAppliedVirtualConfigSources) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsAppliedVirtualConfigSources) GetMcpServerId() *string {
	return s.McpServerId
}

func (s *ListMcpsResponseBodyItemsAppliedVirtualConfigSources) GetTools() []*ListMcpsResponseBodyItemsAppliedVirtualConfigSourcesTools {
	return s.Tools
}

func (s *ListMcpsResponseBodyItemsAppliedVirtualConfigSources) SetMcpServerId(v string) *ListMcpsResponseBodyItemsAppliedVirtualConfigSources {
	s.McpServerId = &v
	return s
}

func (s *ListMcpsResponseBodyItemsAppliedVirtualConfigSources) SetTools(v []*ListMcpsResponseBodyItemsAppliedVirtualConfigSourcesTools) *ListMcpsResponseBodyItemsAppliedVirtualConfigSources {
	s.Tools = v
	return s
}

func (s *ListMcpsResponseBodyItemsAppliedVirtualConfigSources) Validate() error {
	if s.Tools != nil {
		for _, item := range s.Tools {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListMcpsResponseBodyItemsAppliedVirtualConfigSourcesTools struct {
	// The definition digest obtained from the ListMcpTools operation or validation results of the source MCP. This field is required for virtual MCPs. The client must pass this value back as is without calculating it. It is used only to manually update the validation baseline and does not freeze the runtime schema.
	//
	// example:
	//
	// e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855
	ExpectedDigest *string `json:"expectedDigest,omitempty" xml:"expectedDigest,omitempty"`
	// The name of the source tool. This field is required for virtual MCPs.
	//
	// example:
	//
	// get-current-time
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s ListMcpsResponseBodyItemsAppliedVirtualConfigSourcesTools) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsAppliedVirtualConfigSourcesTools) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsAppliedVirtualConfigSourcesTools) GetExpectedDigest() *string {
	return s.ExpectedDigest
}

func (s *ListMcpsResponseBodyItemsAppliedVirtualConfigSourcesTools) GetName() *string {
	return s.Name
}

func (s *ListMcpsResponseBodyItemsAppliedVirtualConfigSourcesTools) SetExpectedDigest(v string) *ListMcpsResponseBodyItemsAppliedVirtualConfigSourcesTools {
	s.ExpectedDigest = &v
	return s
}

func (s *ListMcpsResponseBodyItemsAppliedVirtualConfigSourcesTools) SetName(v string) *ListMcpsResponseBodyItemsAppliedVirtualConfigSourcesTools {
	s.Name = &v
	return s
}

func (s *ListMcpsResponseBodyItemsAppliedVirtualConfigSourcesTools) Validate() error {
	return dara.Validate(s)
}

type ListMcpsResponseBodyItemsAuth struct {
	// The API Key authentication configuration for callers of code-deployed MCP.
	CodePackage *ListMcpsResponseBodyItemsAuthCodePackage `json:"codePackage,omitempty" xml:"codePackage,omitempty" type:"Struct"`
	// The direct proxy authentication configuration.
	DirectProxy *ListMcpsResponseBodyItemsAuthDirectProxy `json:"directProxy,omitempty" xml:"directProxy,omitempty" type:"Struct"`
	// Specifies whether the configuration is enabled.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The list of HTTP_TO_MCP authentication configurations.
	HttpToMcp []*ListMcpsResponseBodyItemsAuthHttpToMcp `json:"httpToMcp,omitempty" xml:"httpToMcp,omitempty" type:"Repeated"`
}

func (s ListMcpsResponseBodyItemsAuth) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsAuth) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsAuth) GetCodePackage() *ListMcpsResponseBodyItemsAuthCodePackage {
	return s.CodePackage
}

func (s *ListMcpsResponseBodyItemsAuth) GetDirectProxy() *ListMcpsResponseBodyItemsAuthDirectProxy {
	return s.DirectProxy
}

func (s *ListMcpsResponseBodyItemsAuth) GetEnabled() *bool {
	return s.Enabled
}

func (s *ListMcpsResponseBodyItemsAuth) GetHttpToMcp() []*ListMcpsResponseBodyItemsAuthHttpToMcp {
	return s.HttpToMcp
}

func (s *ListMcpsResponseBodyItemsAuth) SetCodePackage(v *ListMcpsResponseBodyItemsAuthCodePackage) *ListMcpsResponseBodyItemsAuth {
	s.CodePackage = v
	return s
}

func (s *ListMcpsResponseBodyItemsAuth) SetDirectProxy(v *ListMcpsResponseBodyItemsAuthDirectProxy) *ListMcpsResponseBodyItemsAuth {
	s.DirectProxy = v
	return s
}

func (s *ListMcpsResponseBodyItemsAuth) SetEnabled(v bool) *ListMcpsResponseBodyItemsAuth {
	s.Enabled = &v
	return s
}

func (s *ListMcpsResponseBodyItemsAuth) SetHttpToMcp(v []*ListMcpsResponseBodyItemsAuthHttpToMcp) *ListMcpsResponseBodyItemsAuth {
	s.HttpToMcp = v
	return s
}

func (s *ListMcpsResponseBodyItemsAuth) Validate() error {
	if s.CodePackage != nil {
		if err := s.CodePackage.Validate(); err != nil {
			return err
		}
	}
	if s.DirectProxy != nil {
		if err := s.DirectProxy.Validate(); err != nil {
			return err
		}
	}
	if s.HttpToMcp != nil {
		for _, item := range s.HttpToMcp {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListMcpsResponseBodyItemsAuthCodePackage struct {
	// The API Key used to verify MCP callers.
	//
	// example:
	//
	// example-api-key
	ApiKey *string `json:"apiKey,omitempty" xml:"apiKey,omitempty"`
	// The name of the request header that carries the API Key.
	//
	// example:
	//
	// X-API-Key
	HeaderName *string `json:"headerName,omitempty" xml:"headerName,omitempty"`
}

func (s ListMcpsResponseBodyItemsAuthCodePackage) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsAuthCodePackage) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsAuthCodePackage) GetApiKey() *string {
	return s.ApiKey
}

func (s *ListMcpsResponseBodyItemsAuthCodePackage) GetHeaderName() *string {
	return s.HeaderName
}

func (s *ListMcpsResponseBodyItemsAuthCodePackage) SetApiKey(v string) *ListMcpsResponseBodyItemsAuthCodePackage {
	s.ApiKey = &v
	return s
}

func (s *ListMcpsResponseBodyItemsAuthCodePackage) SetHeaderName(v string) *ListMcpsResponseBodyItemsAuthCodePackage {
	s.HeaderName = &v
	return s
}

func (s *ListMcpsResponseBodyItemsAuthCodePackage) Validate() error {
	return dara.Validate(s)
}

type ListMcpsResponseBodyItemsAuthDirectProxy struct {
	// The name.
	//
	// example:
	//
	// mcp-example
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The value of the authentication parameter.
	//
	// example:
	//
	// example-credential
	Value *string `json:"value,omitempty" xml:"value,omitempty"`
}

func (s ListMcpsResponseBodyItemsAuthDirectProxy) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsAuthDirectProxy) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsAuthDirectProxy) GetName() *string {
	return s.Name
}

func (s *ListMcpsResponseBodyItemsAuthDirectProxy) GetValue() *string {
	return s.Value
}

func (s *ListMcpsResponseBodyItemsAuthDirectProxy) SetName(v string) *ListMcpsResponseBodyItemsAuthDirectProxy {
	s.Name = &v
	return s
}

func (s *ListMcpsResponseBodyItemsAuthDirectProxy) SetValue(v string) *ListMcpsResponseBodyItemsAuthDirectProxy {
	s.Value = &v
	return s
}

func (s *ListMcpsResponseBodyItemsAuthDirectProxy) Validate() error {
	return dara.Validate(s)
}

type ListMcpsResponseBodyItemsAuthHttpToMcp struct {
	// The authentication credential.
	//
	// example:
	//
	// example-credential
	Credential *string `json:"credential,omitempty" xml:"credential,omitempty"`
	// The ID of the authentication scheme.
	//
	// example:
	//
	// mcp-1234567890abcdef
	Id *string `json:"id,omitempty" xml:"id,omitempty"`
	// The name.
	//
	// example:
	//
	// mcp-example
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The location of the credential.
	//
	// example:
	//
	// header
	Position *string `json:"position,omitempty" xml:"position,omitempty"`
	// The type.
	//
	// example:
	//
	// basic
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListMcpsResponseBodyItemsAuthHttpToMcp) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsAuthHttpToMcp) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsAuthHttpToMcp) GetCredential() *string {
	return s.Credential
}

func (s *ListMcpsResponseBodyItemsAuthHttpToMcp) GetId() *string {
	return s.Id
}

func (s *ListMcpsResponseBodyItemsAuthHttpToMcp) GetName() *string {
	return s.Name
}

func (s *ListMcpsResponseBodyItemsAuthHttpToMcp) GetPosition() *string {
	return s.Position
}

func (s *ListMcpsResponseBodyItemsAuthHttpToMcp) GetType() *string {
	return s.Type
}

func (s *ListMcpsResponseBodyItemsAuthHttpToMcp) SetCredential(v string) *ListMcpsResponseBodyItemsAuthHttpToMcp {
	s.Credential = &v
	return s
}

func (s *ListMcpsResponseBodyItemsAuthHttpToMcp) SetId(v string) *ListMcpsResponseBodyItemsAuthHttpToMcp {
	s.Id = &v
	return s
}

func (s *ListMcpsResponseBodyItemsAuthHttpToMcp) SetName(v string) *ListMcpsResponseBodyItemsAuthHttpToMcp {
	s.Name = &v
	return s
}

func (s *ListMcpsResponseBodyItemsAuthHttpToMcp) SetPosition(v string) *ListMcpsResponseBodyItemsAuthHttpToMcp {
	s.Position = &v
	return s
}

func (s *ListMcpsResponseBodyItemsAuthHttpToMcp) SetType(v string) *ListMcpsResponseBodyItemsAuthHttpToMcp {
	s.Type = &v
	return s
}

func (s *ListMcpsResponseBodyItemsAuthHttpToMcp) Validate() error {
	return dara.Validate(s)
}

type ListMcpsResponseBodyItemsDeploymentConfig struct {
	// Deprecated
	//
	// The MCP entry access control.
	AccessControl *ListMcpsResponseBodyItemsDeploymentConfigAccessControl `json:"accessControl,omitempty" xml:"accessControl,omitempty" type:"Struct"`
	// The Agent Identity configuration.
	AgentIdentityConfiguration *ListMcpsResponseBodyItemsDeploymentConfigAgentIdentityConfiguration `json:"agentIdentityConfiguration,omitempty" xml:"agentIdentityConfiguration,omitempty" type:"Struct"`
	// The artifact type. Code indicates a ZIP code package, and Container indicates a custom container.
	//
	// example:
	//
	// Code
	ArtifactType *string `json:"artifactType,omitempty" xml:"artifactType,omitempty"`
	// The code package configuration.
	CodeConfiguration *ListMcpsResponseBodyItemsDeploymentConfigCodeConfiguration `json:"codeConfiguration,omitempty" xml:"codeConfiguration,omitempty" type:"Struct"`
	// The custom container configuration.
	ContainerConfiguration *ListMcpsResponseBodyItemsDeploymentConfigContainerConfiguration `json:"containerConfiguration,omitempty" xml:"containerConfiguration,omitempty" type:"Struct"`
	// The hook configuration.
	HookConfiguration *ListMcpsResponseBodyItemsDeploymentConfigHookConfiguration `json:"hookConfiguration,omitempty" xml:"hookConfiguration,omitempty" type:"Struct"`
	// The log configuration.
	LogConfiguration *ListMcpsResponseBodyItemsDeploymentConfigLogConfiguration `json:"logConfiguration,omitempty" xml:"logConfiguration,omitempty" type:"Struct"`
	// The MCP session configuration.
	McpConfiguration *ListMcpsResponseBodyItemsDeploymentConfigMcpConfiguration `json:"mcpConfiguration,omitempty" xml:"mcpConfiguration,omitempty" type:"Struct"`
	// The NAS storage configuration.
	NasConfiguration *ListMcpsResponseBodyItemsDeploymentConfigNasConfiguration `json:"nasConfiguration,omitempty" xml:"nasConfiguration,omitempty" type:"Struct"`
	// The network configuration.
	NetworkConfiguration *ListMcpsResponseBodyItemsDeploymentConfigNetworkConfiguration `json:"networkConfiguration,omitempty" xml:"networkConfiguration,omitempty" type:"Struct"`
	// The OSS mount configuration.
	OssMountConfiguration *ListMcpsResponseBodyItemsDeploymentConfigOssMountConfiguration `json:"ossMountConfiguration,omitempty" xml:"ossMountConfiguration,omitempty" type:"Struct"`
	// The parameter transformation and result enhancement configuration.
	ParameterTransformConfiguration *ListMcpsResponseBodyItemsDeploymentConfigParameterTransformConfiguration `json:"parameterTransformConfiguration,omitempty" xml:"parameterTransformConfiguration,omitempty" type:"Struct"`
	// The MCP proxy configuration.
	ProxyConfiguration *ListMcpsResponseBodyItemsDeploymentConfigProxyConfiguration `json:"proxyConfiguration,omitempty" xml:"proxyConfiguration,omitempty" type:"Struct"`
	// The runtime and resource configuration.
	RuntimeConfiguration *ListMcpsResponseBodyItemsDeploymentConfigRuntimeConfiguration `json:"runtimeConfiguration,omitempty" xml:"runtimeConfiguration,omitempty" type:"Struct"`
}

func (s ListMcpsResponseBodyItemsDeploymentConfig) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsDeploymentConfig) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsDeploymentConfig) GetAccessControl() *ListMcpsResponseBodyItemsDeploymentConfigAccessControl {
	return s.AccessControl
}

func (s *ListMcpsResponseBodyItemsDeploymentConfig) GetAgentIdentityConfiguration() *ListMcpsResponseBodyItemsDeploymentConfigAgentIdentityConfiguration {
	return s.AgentIdentityConfiguration
}

func (s *ListMcpsResponseBodyItemsDeploymentConfig) GetArtifactType() *string {
	return s.ArtifactType
}

func (s *ListMcpsResponseBodyItemsDeploymentConfig) GetCodeConfiguration() *ListMcpsResponseBodyItemsDeploymentConfigCodeConfiguration {
	return s.CodeConfiguration
}

func (s *ListMcpsResponseBodyItemsDeploymentConfig) GetContainerConfiguration() *ListMcpsResponseBodyItemsDeploymentConfigContainerConfiguration {
	return s.ContainerConfiguration
}

func (s *ListMcpsResponseBodyItemsDeploymentConfig) GetHookConfiguration() *ListMcpsResponseBodyItemsDeploymentConfigHookConfiguration {
	return s.HookConfiguration
}

func (s *ListMcpsResponseBodyItemsDeploymentConfig) GetLogConfiguration() *ListMcpsResponseBodyItemsDeploymentConfigLogConfiguration {
	return s.LogConfiguration
}

func (s *ListMcpsResponseBodyItemsDeploymentConfig) GetMcpConfiguration() *ListMcpsResponseBodyItemsDeploymentConfigMcpConfiguration {
	return s.McpConfiguration
}

func (s *ListMcpsResponseBodyItemsDeploymentConfig) GetNasConfiguration() *ListMcpsResponseBodyItemsDeploymentConfigNasConfiguration {
	return s.NasConfiguration
}

func (s *ListMcpsResponseBodyItemsDeploymentConfig) GetNetworkConfiguration() *ListMcpsResponseBodyItemsDeploymentConfigNetworkConfiguration {
	return s.NetworkConfiguration
}

func (s *ListMcpsResponseBodyItemsDeploymentConfig) GetOssMountConfiguration() *ListMcpsResponseBodyItemsDeploymentConfigOssMountConfiguration {
	return s.OssMountConfiguration
}

func (s *ListMcpsResponseBodyItemsDeploymentConfig) GetParameterTransformConfiguration() *ListMcpsResponseBodyItemsDeploymentConfigParameterTransformConfiguration {
	return s.ParameterTransformConfiguration
}

func (s *ListMcpsResponseBodyItemsDeploymentConfig) GetProxyConfiguration() *ListMcpsResponseBodyItemsDeploymentConfigProxyConfiguration {
	return s.ProxyConfiguration
}

func (s *ListMcpsResponseBodyItemsDeploymentConfig) GetRuntimeConfiguration() *ListMcpsResponseBodyItemsDeploymentConfigRuntimeConfiguration {
	return s.RuntimeConfiguration
}

func (s *ListMcpsResponseBodyItemsDeploymentConfig) SetAccessControl(v *ListMcpsResponseBodyItemsDeploymentConfigAccessControl) *ListMcpsResponseBodyItemsDeploymentConfig {
	s.AccessControl = v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfig) SetAgentIdentityConfiguration(v *ListMcpsResponseBodyItemsDeploymentConfigAgentIdentityConfiguration) *ListMcpsResponseBodyItemsDeploymentConfig {
	s.AgentIdentityConfiguration = v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfig) SetArtifactType(v string) *ListMcpsResponseBodyItemsDeploymentConfig {
	s.ArtifactType = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfig) SetCodeConfiguration(v *ListMcpsResponseBodyItemsDeploymentConfigCodeConfiguration) *ListMcpsResponseBodyItemsDeploymentConfig {
	s.CodeConfiguration = v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfig) SetContainerConfiguration(v *ListMcpsResponseBodyItemsDeploymentConfigContainerConfiguration) *ListMcpsResponseBodyItemsDeploymentConfig {
	s.ContainerConfiguration = v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfig) SetHookConfiguration(v *ListMcpsResponseBodyItemsDeploymentConfigHookConfiguration) *ListMcpsResponseBodyItemsDeploymentConfig {
	s.HookConfiguration = v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfig) SetLogConfiguration(v *ListMcpsResponseBodyItemsDeploymentConfigLogConfiguration) *ListMcpsResponseBodyItemsDeploymentConfig {
	s.LogConfiguration = v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfig) SetMcpConfiguration(v *ListMcpsResponseBodyItemsDeploymentConfigMcpConfiguration) *ListMcpsResponseBodyItemsDeploymentConfig {
	s.McpConfiguration = v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfig) SetNasConfiguration(v *ListMcpsResponseBodyItemsDeploymentConfigNasConfiguration) *ListMcpsResponseBodyItemsDeploymentConfig {
	s.NasConfiguration = v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfig) SetNetworkConfiguration(v *ListMcpsResponseBodyItemsDeploymentConfigNetworkConfiguration) *ListMcpsResponseBodyItemsDeploymentConfig {
	s.NetworkConfiguration = v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfig) SetOssMountConfiguration(v *ListMcpsResponseBodyItemsDeploymentConfigOssMountConfiguration) *ListMcpsResponseBodyItemsDeploymentConfig {
	s.OssMountConfiguration = v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfig) SetParameterTransformConfiguration(v *ListMcpsResponseBodyItemsDeploymentConfigParameterTransformConfiguration) *ListMcpsResponseBodyItemsDeploymentConfig {
	s.ParameterTransformConfiguration = v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfig) SetProxyConfiguration(v *ListMcpsResponseBodyItemsDeploymentConfigProxyConfiguration) *ListMcpsResponseBodyItemsDeploymentConfig {
	s.ProxyConfiguration = v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfig) SetRuntimeConfiguration(v *ListMcpsResponseBodyItemsDeploymentConfigRuntimeConfiguration) *ListMcpsResponseBodyItemsDeploymentConfig {
	s.RuntimeConfiguration = v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfig) Validate() error {
	if s.AccessControl != nil {
		if err := s.AccessControl.Validate(); err != nil {
			return err
		}
	}
	if s.AgentIdentityConfiguration != nil {
		if err := s.AgentIdentityConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.CodeConfiguration != nil {
		if err := s.CodeConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.ContainerConfiguration != nil {
		if err := s.ContainerConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.HookConfiguration != nil {
		if err := s.HookConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.LogConfiguration != nil {
		if err := s.LogConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.McpConfiguration != nil {
		if err := s.McpConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.NasConfiguration != nil {
		if err := s.NasConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.NetworkConfiguration != nil {
		if err := s.NetworkConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.OssMountConfiguration != nil {
		if err := s.OssMountConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.ParameterTransformConfiguration != nil {
		if err := s.ParameterTransformConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.ProxyConfiguration != nil {
		if err := s.ProxyConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.RuntimeConfiguration != nil {
		if err := s.RuntimeConfiguration.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListMcpsResponseBodyItemsDeploymentConfigAccessControl struct {
	// Deprecated
	//
	// The ID of the AgentCore credential that is referenced when mode is set to CREDENTIAL.
	//
	// example:
	//
	// credential-id
	CredentialId *string `json:"credentialId,omitempty" xml:"credentialId,omitempty"`
	// Deprecated
	//
	// Specifies whether to enable entry access control.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// Deprecated
	//
	// The access control mode. ANONYMOUS indicates anonymous access, and CREDENTIAL indicates the use of AgentCore access credentials.
	//
	// example:
	//
	// CREDENTIAL
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
}

func (s ListMcpsResponseBodyItemsDeploymentConfigAccessControl) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsDeploymentConfigAccessControl) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigAccessControl) GetCredentialId() *string {
	return s.CredentialId
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigAccessControl) GetEnabled() *bool {
	return s.Enabled
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigAccessControl) GetMode() *string {
	return s.Mode
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigAccessControl) SetCredentialId(v string) *ListMcpsResponseBodyItemsDeploymentConfigAccessControl {
	s.CredentialId = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigAccessControl) SetEnabled(v bool) *ListMcpsResponseBodyItemsDeploymentConfigAccessControl {
	s.Enabled = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigAccessControl) SetMode(v string) *ListMcpsResponseBodyItemsDeploymentConfigAccessControl {
	s.Mode = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigAccessControl) Validate() error {
	return dara.Validate(s)
}

type ListMcpsResponseBodyItemsDeploymentConfigAgentIdentityConfiguration struct {
	// Specifies whether authorization is enabled.
	AuthorizationEnabled *bool `json:"authorizationEnabled,omitempty" xml:"authorizationEnabled,omitempty"`
	// The credential provider ARN.
	//
	// example:
	//
	// acs:agentidentity:cn-hangzhou:1234567890123456:provider/example
	CredentialProviderArn *string `json:"credentialProviderArn,omitempty" xml:"credentialProviderArn,omitempty"`
	// The credential provider type.
	//
	// example:
	//
	// oauth2
	CredentialProviderType *string `json:"credentialProviderType,omitempty" xml:"credentialProviderType,omitempty"`
	// Specifies whether Agent Identity is enabled.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s ListMcpsResponseBodyItemsDeploymentConfigAgentIdentityConfiguration) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsDeploymentConfigAgentIdentityConfiguration) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigAgentIdentityConfiguration) GetAuthorizationEnabled() *bool {
	return s.AuthorizationEnabled
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigAgentIdentityConfiguration) GetCredentialProviderArn() *string {
	return s.CredentialProviderArn
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigAgentIdentityConfiguration) GetCredentialProviderType() *string {
	return s.CredentialProviderType
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigAgentIdentityConfiguration) GetEnabled() *bool {
	return s.Enabled
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigAgentIdentityConfiguration) SetAuthorizationEnabled(v bool) *ListMcpsResponseBodyItemsDeploymentConfigAgentIdentityConfiguration {
	s.AuthorizationEnabled = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigAgentIdentityConfiguration) SetCredentialProviderArn(v string) *ListMcpsResponseBodyItemsDeploymentConfigAgentIdentityConfiguration {
	s.CredentialProviderArn = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigAgentIdentityConfiguration) SetCredentialProviderType(v string) *ListMcpsResponseBodyItemsDeploymentConfigAgentIdentityConfiguration {
	s.CredentialProviderType = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigAgentIdentityConfiguration) SetEnabled(v bool) *ListMcpsResponseBodyItemsDeploymentConfigAgentIdentityConfiguration {
	s.Enabled = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigAgentIdentityConfiguration) Validate() error {
	return dara.Validate(s)
}

type ListMcpsResponseBodyItemsDeploymentConfigCodeConfiguration struct {
	// The temporary code package token returned by GetMcpCodePackageUploadUrl. It is used to create or update a code deployment after a presigned upload is completed.
	//
	// example:
	//
	// upload-token
	CodePackageToken *string `json:"codePackageToken,omitempty" xml:"codePackageToken,omitempty"`
	// The complete startup command, passed sequentially by parameter boundaries. For example, when using supergateway to start a stdio MCP, pass supergateway, --stdio, the complete subcommand, and the remaining parameters.
	Command []*string `json:"command,omitempty" xml:"command,omitempty" type:"Repeated"`
	// The code package runtime. Valid values: python3.13, nodejs22, and java17.
	//
	// example:
	//
	// python3.13
	Language *string `json:"language,omitempty" xml:"language,omitempty"`
	// The name of the OSS bucket that belongs to the current Alibaba Cloud account, resides in the same region as the workspace, and starts with agentcore-. This prefix matches the default oss:GetObject authorization scope of AliyunServiceRoleForAgentCore. You must provide this parameter together with ossObjectName. This parameter is mutually exclusive with codePackageToken. Explicitly specifying this parameter during an update triggers a new deployment generation. The original value is returned as-is in queries, and the platform does not retain a copy.
	//
	// example:
	//
	// agentcore-my-bucket-hz
	OssBucketName *string `json:"ossBucketName,omitempty" xml:"ossBucketName,omitempty"`
	// The relative object key of the ZIP code package in the customer-owned OSS bucket in the same region. The key must end with .zip and cannot start with a forward slash (/) or a backslash (\). You must provide this parameter together with ossBucketName. Explicitly specifying this parameter during an update triggers a new deployment generation. The original value is returned as-is in queries.
	//
	// example:
	//
	// mcp/releases/server-v1.zip
	OssObjectName *string `json:"ossObjectName,omitempty" xml:"ossObjectName,omitempty"`
}

func (s ListMcpsResponseBodyItemsDeploymentConfigCodeConfiguration) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsDeploymentConfigCodeConfiguration) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigCodeConfiguration) GetCodePackageToken() *string {
	return s.CodePackageToken
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigCodeConfiguration) GetCommand() []*string {
	return s.Command
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigCodeConfiguration) GetLanguage() *string {
	return s.Language
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigCodeConfiguration) GetOssBucketName() *string {
	return s.OssBucketName
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigCodeConfiguration) GetOssObjectName() *string {
	return s.OssObjectName
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigCodeConfiguration) SetCodePackageToken(v string) *ListMcpsResponseBodyItemsDeploymentConfigCodeConfiguration {
	s.CodePackageToken = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigCodeConfiguration) SetCommand(v []*string) *ListMcpsResponseBodyItemsDeploymentConfigCodeConfiguration {
	s.Command = v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigCodeConfiguration) SetLanguage(v string) *ListMcpsResponseBodyItemsDeploymentConfigCodeConfiguration {
	s.Language = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigCodeConfiguration) SetOssBucketName(v string) *ListMcpsResponseBodyItemsDeploymentConfigCodeConfiguration {
	s.OssBucketName = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigCodeConfiguration) SetOssObjectName(v string) *ListMcpsResponseBodyItemsDeploymentConfigCodeConfiguration {
	s.OssObjectName = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigCodeConfiguration) Validate() error {
	return dara.Validate(s)
}

type ListMcpsResponseBodyItemsDeploymentConfigContainerConfiguration struct {
	// The ACR instance ID.
	//
	// example:
	//
	// cri-example
	AcrInstanceId *string `json:"acrInstanceId,omitempty" xml:"acrInstanceId,omitempty"`
	// The startup command.
	Command []*string `json:"command,omitempty" xml:"command,omitempty" type:"Repeated"`
	// The container entrypoint parameters.
	Entrypoint []*string `json:"entrypoint,omitempty" xml:"entrypoint,omitempty" type:"Repeated"`
	// The container image address.
	//
	// example:
	//
	// registry.cn-hangzhou.aliyuncs.com/example/mcp:1.0.0
	Image *string `json:"image,omitempty" xml:"image,omitempty"`
	// The image registry type.
	//
	// example:
	//
	// ACR
	ImageRegistryType *string `json:"imageRegistryType,omitempty" xml:"imageRegistryType,omitempty"`
	// The MCP runtime mode. Custom containers currently need to expose the standard MCP themselves. The value is SELF_HOSTED.
	//
	// example:
	//
	// SELF_HOSTED
	McpRuntimeMode *string `json:"mcpRuntimeMode,omitempty" xml:"mcpRuntimeMode,omitempty"`
	// The custom image registry configuration. This configuration takes effect only when ImageRegistryType is set to CUSTOM. It is used to configure image pull authentication, TLS certificate verification, and private network pull settings.
	RegistryConfig *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfig `json:"registryConfig,omitempty" xml:"registryConfig,omitempty" type:"Struct"`
	// The container source type. Currently fixed to CONTAINER_IMAGE.
	//
	// example:
	//
	// CONTAINER_IMAGE
	SourceType *string `json:"sourceType,omitempty" xml:"sourceType,omitempty"`
}

func (s ListMcpsResponseBodyItemsDeploymentConfigContainerConfiguration) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsDeploymentConfigContainerConfiguration) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfiguration) GetAcrInstanceId() *string {
	return s.AcrInstanceId
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfiguration) GetCommand() []*string {
	return s.Command
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfiguration) GetEntrypoint() []*string {
	return s.Entrypoint
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfiguration) GetImage() *string {
	return s.Image
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfiguration) GetImageRegistryType() *string {
	return s.ImageRegistryType
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfiguration) GetMcpRuntimeMode() *string {
	return s.McpRuntimeMode
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfiguration) GetRegistryConfig() *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfig {
	return s.RegistryConfig
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfiguration) GetSourceType() *string {
	return s.SourceType
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfiguration) SetAcrInstanceId(v string) *ListMcpsResponseBodyItemsDeploymentConfigContainerConfiguration {
	s.AcrInstanceId = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfiguration) SetCommand(v []*string) *ListMcpsResponseBodyItemsDeploymentConfigContainerConfiguration {
	s.Command = v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfiguration) SetEntrypoint(v []*string) *ListMcpsResponseBodyItemsDeploymentConfigContainerConfiguration {
	s.Entrypoint = v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfiguration) SetImage(v string) *ListMcpsResponseBodyItemsDeploymentConfigContainerConfiguration {
	s.Image = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfiguration) SetImageRegistryType(v string) *ListMcpsResponseBodyItemsDeploymentConfigContainerConfiguration {
	s.ImageRegistryType = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfiguration) SetMcpRuntimeMode(v string) *ListMcpsResponseBodyItemsDeploymentConfigContainerConfiguration {
	s.McpRuntimeMode = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfiguration) SetRegistryConfig(v *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfig) *ListMcpsResponseBodyItemsDeploymentConfigContainerConfiguration {
	s.RegistryConfig = v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfiguration) SetSourceType(v string) *ListMcpsResponseBodyItemsDeploymentConfigContainerConfiguration {
	s.SourceType = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfiguration) Validate() error {
	if s.RegistryConfig != nil {
		if err := s.RegistryConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfig struct {
	// The image registry authentication configuration. Specify this field when the image registry requires username and password authentication.
	AuthConfig *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigAuthConfig `json:"authConfig,omitempty" xml:"authConfig,omitempty" type:"Struct"`
	// The TLS certificate verification configuration for the image registry.
	CertConfig *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigCertConfig `json:"certConfig,omitempty" xml:"certConfig,omitempty" type:"Struct"`
	// The network configuration for pulling images. Specify this field only when the image registry is accessible only within a VPC. Function Compute (FC) pulls images through this network.
	NetworkConfig *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig `json:"networkConfig,omitempty" xml:"networkConfig,omitempty" type:"Struct"`
}

func (s ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfig) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfig) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfig) GetAuthConfig() *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigAuthConfig {
	return s.AuthConfig
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfig) GetCertConfig() *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigCertConfig {
	return s.CertConfig
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfig) GetNetworkConfig() *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig {
	return s.NetworkConfig
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfig) SetAuthConfig(v *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigAuthConfig) *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfig {
	s.AuthConfig = v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfig) SetCertConfig(v *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigCertConfig) *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfig {
	s.CertConfig = v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfig) SetNetworkConfig(v *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig) *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfig {
	s.NetworkConfig = v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfig) Validate() error {
	if s.AuthConfig != nil {
		if err := s.AuthConfig.Validate(); err != nil {
			return err
		}
	}
	if s.CertConfig != nil {
		if err := s.CertConfig.Validate(); err != nil {
			return err
		}
	}
	if s.NetworkConfig != nil {
		if err := s.NetworkConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigAuthConfig struct {
	// The image registry password. The password is encrypted and stored on the server, and is not returned during queries. Omit this field during updates to retain the existing password.
	//
	// example:
	//
	// example-password
	Password *string `json:"password,omitempty" xml:"password,omitempty"`
	// The image registry username.
	//
	// example:
	//
	// puller
	UserName *string `json:"userName,omitempty" xml:"userName,omitempty"`
}

func (s ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigAuthConfig) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigAuthConfig) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigAuthConfig) GetPassword() *string {
	return s.Password
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigAuthConfig) GetUserName() *string {
	return s.UserName
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigAuthConfig) SetPassword(v string) *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigAuthConfig {
	s.Password = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigAuthConfig) SetUserName(v string) *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigAuthConfig {
	s.UserName = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigAuthConfig) Validate() error {
	return dara.Validate(s)
}

type ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigCertConfig struct {
	// Specifies whether to skip the verification of the image registry TLS certificate. A value of true indicates that the verification is skipped. Default value: false.
	//
	// example:
	//
	// false
	Insecure *bool `json:"insecure,omitempty" xml:"insecure,omitempty"`
	// The Base64-encoded root CA certificate of the image registry, used to verify self-signed certificates.
	//
	// example:
	//
	// LS0tLS1CRUdJTi...
	RootCaCertBase64 *string `json:"rootCaCertBase64,omitempty" xml:"rootCaCertBase64,omitempty"`
}

func (s ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigCertConfig) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigCertConfig) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigCertConfig) GetInsecure() *bool {
	return s.Insecure
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigCertConfig) GetRootCaCertBase64() *string {
	return s.RootCaCertBase64
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigCertConfig) SetInsecure(v bool) *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigCertConfig {
	s.Insecure = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigCertConfig) SetRootCaCertBase64(v string) *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigCertConfig {
	s.RootCaCertBase64 = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigCertConfig) Validate() error {
	return dara.Validate(s)
}

type ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig struct {
	// The ID of the security group used to pull images.
	//
	// example:
	//
	// sg-example
	SecurityGroupId *string `json:"securityGroupId,omitempty" xml:"securityGroupId,omitempty"`
	// The ID of the vSwitch used to pull images.
	//
	// example:
	//
	// vsw-example
	VSwitchId *string `json:"vSwitchId,omitempty" xml:"vSwitchId,omitempty"`
	// The ID of the VPC where the image repository resides.
	//
	// example:
	//
	// vpc-example
	VpcId *string `json:"vpcId,omitempty" xml:"vpcId,omitempty"`
}

func (s ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig) GetVpcId() *string {
	return s.VpcId
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig) SetSecurityGroupId(v string) *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig {
	s.SecurityGroupId = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig) SetVSwitchId(v string) *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig {
	s.VSwitchId = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig) SetVpcId(v string) *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig {
	s.VpcId = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig) Validate() error {
	return dara.Validate(s)
}

type ListMcpsResponseBodyItemsDeploymentConfigHookConfiguration struct {
	// The ordered hook list. Executes PRE_LIST_TOOLS, PRE_CALL_TOOL, POST_LIST_TOOLS, and POST_CALL_TOOL hooks in the array order.
	Hooks []*ListMcpsResponseBodyItemsDeploymentConfigHookConfigurationHooks `json:"hooks,omitempty" xml:"hooks,omitempty" type:"Repeated"`
}

func (s ListMcpsResponseBodyItemsDeploymentConfigHookConfiguration) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsDeploymentConfigHookConfiguration) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigHookConfiguration) GetHooks() []*ListMcpsResponseBodyItemsDeploymentConfigHookConfigurationHooks {
	return s.Hooks
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigHookConfiguration) SetHooks(v []*ListMcpsResponseBodyItemsDeploymentConfigHookConfigurationHooks) *ListMcpsResponseBodyItemsDeploymentConfigHookConfiguration {
	s.Hooks = v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigHookConfiguration) Validate() error {
	if s.Hooks != nil {
		for _, item := range s.Hooks {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListMcpsResponseBodyItemsDeploymentConfigHookConfigurationHooks struct {
	// The hook API version.
	//
	// example:
	//
	// 1.0
	ApiVersion *string `json:"apiVersion,omitempty" xml:"apiVersion,omitempty"`
	// The hook description.
	//
	// example:
	//
	// Record MCP tool invocation
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// Specifies whether the hook is enabled.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The hook event.
	//
	// example:
	//
	// PRE_CALL_TOOL
	Event *string `json:"event,omitempty" xml:"event,omitempty"`
	// The hook request headers.
	Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
	// The hook timeout. The unit is milliseconds.
	//
	// example:
	//
	// 3000
	Timeout *int32 `json:"timeout,omitempty" xml:"timeout,omitempty"`
	// The hook callback URL.
	//
	// example:
	//
	// https://example.com/mcp-hook
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
}

func (s ListMcpsResponseBodyItemsDeploymentConfigHookConfigurationHooks) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsDeploymentConfigHookConfigurationHooks) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigHookConfigurationHooks) GetApiVersion() *string {
	return s.ApiVersion
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigHookConfigurationHooks) GetDescription() *string {
	return s.Description
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigHookConfigurationHooks) GetEnabled() *bool {
	return s.Enabled
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigHookConfigurationHooks) GetEvent() *string {
	return s.Event
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigHookConfigurationHooks) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigHookConfigurationHooks) GetTimeout() *int32 {
	return s.Timeout
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigHookConfigurationHooks) GetUrl() *string {
	return s.Url
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigHookConfigurationHooks) SetApiVersion(v string) *ListMcpsResponseBodyItemsDeploymentConfigHookConfigurationHooks {
	s.ApiVersion = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigHookConfigurationHooks) SetDescription(v string) *ListMcpsResponseBodyItemsDeploymentConfigHookConfigurationHooks {
	s.Description = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigHookConfigurationHooks) SetEnabled(v bool) *ListMcpsResponseBodyItemsDeploymentConfigHookConfigurationHooks {
	s.Enabled = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigHookConfigurationHooks) SetEvent(v string) *ListMcpsResponseBodyItemsDeploymentConfigHookConfigurationHooks {
	s.Event = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigHookConfigurationHooks) SetHeaders(v map[string]*string) *ListMcpsResponseBodyItemsDeploymentConfigHookConfigurationHooks {
	s.Headers = v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigHookConfigurationHooks) SetTimeout(v int32) *ListMcpsResponseBodyItemsDeploymentConfigHookConfigurationHooks {
	s.Timeout = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigHookConfigurationHooks) SetUrl(v string) *ListMcpsResponseBodyItemsDeploymentConfigHookConfigurationHooks {
	s.Url = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigHookConfigurationHooks) Validate() error {
	return dara.Validate(s)
}

type ListMcpsResponseBodyItemsDeploymentConfigLogConfiguration struct {
	// Specifies whether to collect instance metrics.
	EnableInstanceMetrics *bool `json:"enableInstanceMetrics,omitempty" xml:"enableInstanceMetrics,omitempty"`
	// Specifies whether to collect request metrics.
	EnableRequestMetrics *bool `json:"enableRequestMetrics,omitempty" xml:"enableRequestMetrics,omitempty"`
	// The start rule for splitting Function Compute logs.
	//
	// example:
	//
	// DefaultRegex
	LogBeginRule *string `json:"logBeginRule,omitempty" xml:"logBeginRule,omitempty"`
	// The name of the Logstore.
	//
	// example:
	//
	// mcp-logs
	Logstore *string `json:"logstore,omitempty" xml:"logstore,omitempty"`
	// The name of the Simple Log Service project.
	//
	// example:
	//
	// agentcore-mcp-logs
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
}

func (s ListMcpsResponseBodyItemsDeploymentConfigLogConfiguration) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsDeploymentConfigLogConfiguration) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigLogConfiguration) GetEnableInstanceMetrics() *bool {
	return s.EnableInstanceMetrics
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigLogConfiguration) GetEnableRequestMetrics() *bool {
	return s.EnableRequestMetrics
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigLogConfiguration) GetLogBeginRule() *string {
	return s.LogBeginRule
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigLogConfiguration) GetLogstore() *string {
	return s.Logstore
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigLogConfiguration) GetProject() *string {
	return s.Project
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigLogConfiguration) SetEnableInstanceMetrics(v bool) *ListMcpsResponseBodyItemsDeploymentConfigLogConfiguration {
	s.EnableInstanceMetrics = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigLogConfiguration) SetEnableRequestMetrics(v bool) *ListMcpsResponseBodyItemsDeploymentConfigLogConfiguration {
	s.EnableRequestMetrics = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigLogConfiguration) SetLogBeginRule(v string) *ListMcpsResponseBodyItemsDeploymentConfigLogConfiguration {
	s.LogBeginRule = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigLogConfiguration) SetLogstore(v string) *ListMcpsResponseBodyItemsDeploymentConfigLogConfiguration {
	s.Logstore = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigLogConfiguration) SetProject(v string) *ListMcpsResponseBodyItemsDeploymentConfigLogConfiguration {
	s.Project = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigLogConfiguration) Validate() error {
	return dara.Validate(s)
}

type ListMcpsResponseBodyItemsDeploymentConfigMcpConfiguration struct {
	// The MCP endpoint path, such as /mcp or /sse.
	//
	// example:
	//
	// /mcp
	EndpointPath *string `json:"endpointPath,omitempty" xml:"endpointPath,omitempty"`
	// Currently fixed at 1.
	//
	// example:
	//
	// 1
	SessionConcurrencyPerInstance *int32 `json:"sessionConcurrencyPerInstance,omitempty" xml:"sessionConcurrencyPerInstance,omitempty"`
	// The session idle timeout period, in seconds. Default value: 1800.
	//
	// example:
	//
	// 1800
	SessionIdleTimeoutSeconds *int32 `json:"sessionIdleTimeoutSeconds,omitempty" xml:"sessionIdleTimeoutSeconds,omitempty"`
	// The maximum session lifetime, in seconds. Default value: 21600.
	//
	// example:
	//
	// 21600
	SessionMaxLifetimeSeconds *int32 `json:"sessionMaxLifetimeSeconds,omitempty" xml:"sessionMaxLifetimeSeconds,omitempty"`
	// Applicable only to StreamableHTTP. Default value for creation: STATEFUL. If omitted during an update, the original value is retained. STATELESS disables Function Compute session affinity, and the stdio gateway does not enable stateful mode. Native HTTP services must support stateless MCP.
	//
	// example:
	//
	// STATEFUL
	SessionMode *string `json:"sessionMode,omitempty" xml:"sessionMode,omitempty"`
}

func (s ListMcpsResponseBodyItemsDeploymentConfigMcpConfiguration) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsDeploymentConfigMcpConfiguration) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigMcpConfiguration) GetEndpointPath() *string {
	return s.EndpointPath
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigMcpConfiguration) GetSessionConcurrencyPerInstance() *int32 {
	return s.SessionConcurrencyPerInstance
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigMcpConfiguration) GetSessionIdleTimeoutSeconds() *int32 {
	return s.SessionIdleTimeoutSeconds
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigMcpConfiguration) GetSessionMaxLifetimeSeconds() *int32 {
	return s.SessionMaxLifetimeSeconds
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigMcpConfiguration) GetSessionMode() *string {
	return s.SessionMode
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigMcpConfiguration) SetEndpointPath(v string) *ListMcpsResponseBodyItemsDeploymentConfigMcpConfiguration {
	s.EndpointPath = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigMcpConfiguration) SetSessionConcurrencyPerInstance(v int32) *ListMcpsResponseBodyItemsDeploymentConfigMcpConfiguration {
	s.SessionConcurrencyPerInstance = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigMcpConfiguration) SetSessionIdleTimeoutSeconds(v int32) *ListMcpsResponseBodyItemsDeploymentConfigMcpConfiguration {
	s.SessionIdleTimeoutSeconds = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigMcpConfiguration) SetSessionMaxLifetimeSeconds(v int32) *ListMcpsResponseBodyItemsDeploymentConfigMcpConfiguration {
	s.SessionMaxLifetimeSeconds = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigMcpConfiguration) SetSessionMode(v string) *ListMcpsResponseBodyItemsDeploymentConfigMcpConfiguration {
	s.SessionMode = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigMcpConfiguration) Validate() error {
	return dara.Validate(s)
}

type ListMcpsResponseBodyItemsDeploymentConfigNasConfiguration struct {
	// The user group ID.
	//
	// example:
	//
	// 1000
	GroupId *int32 `json:"groupId,omitempty" xml:"groupId,omitempty"`
	// The list of NAS mount targets.
	MountPoints []*ListMcpsResponseBodyItemsDeploymentConfigNasConfigurationMountPoints `json:"mountPoints,omitempty" xml:"mountPoints,omitempty" type:"Repeated"`
	// The user ID.
	//
	// example:
	//
	// 1000
	UserId *int32 `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s ListMcpsResponseBodyItemsDeploymentConfigNasConfiguration) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsDeploymentConfigNasConfiguration) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigNasConfiguration) GetGroupId() *int32 {
	return s.GroupId
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigNasConfiguration) GetMountPoints() []*ListMcpsResponseBodyItemsDeploymentConfigNasConfigurationMountPoints {
	return s.MountPoints
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigNasConfiguration) GetUserId() *int32 {
	return s.UserId
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigNasConfiguration) SetGroupId(v int32) *ListMcpsResponseBodyItemsDeploymentConfigNasConfiguration {
	s.GroupId = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigNasConfiguration) SetMountPoints(v []*ListMcpsResponseBodyItemsDeploymentConfigNasConfigurationMountPoints) *ListMcpsResponseBodyItemsDeploymentConfigNasConfiguration {
	s.MountPoints = v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigNasConfiguration) SetUserId(v int32) *ListMcpsResponseBodyItemsDeploymentConfigNasConfiguration {
	s.UserId = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigNasConfiguration) Validate() error {
	if s.MountPoints != nil {
		for _, item := range s.MountPoints {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListMcpsResponseBodyItemsDeploymentConfigNasConfigurationMountPoints struct {
	// Specifies whether to enable TLS.
	EnableTls *bool `json:"enableTls,omitempty" xml:"enableTls,omitempty"`
	// The local mount directory.
	//
	// example:
	//
	// /mnt/data
	MountDir *string `json:"mountDir,omitempty" xml:"mountDir,omitempty"`
	// The NAS server address.
	//
	// example:
	//
	// example.cn-hangzhou.nas.aliyuncs.com
	ServerAddr *string `json:"serverAddr,omitempty" xml:"serverAddr,omitempty"`
}

func (s ListMcpsResponseBodyItemsDeploymentConfigNasConfigurationMountPoints) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsDeploymentConfigNasConfigurationMountPoints) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigNasConfigurationMountPoints) GetEnableTls() *bool {
	return s.EnableTls
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigNasConfigurationMountPoints) GetMountDir() *string {
	return s.MountDir
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigNasConfigurationMountPoints) GetServerAddr() *string {
	return s.ServerAddr
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigNasConfigurationMountPoints) SetEnableTls(v bool) *ListMcpsResponseBodyItemsDeploymentConfigNasConfigurationMountPoints {
	s.EnableTls = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigNasConfigurationMountPoints) SetMountDir(v string) *ListMcpsResponseBodyItemsDeploymentConfigNasConfigurationMountPoints {
	s.MountDir = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigNasConfigurationMountPoints) SetServerAddr(v string) *ListMcpsResponseBodyItemsDeploymentConfigNasConfigurationMountPoints {
	s.ServerAddr = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigNasConfigurationMountPoints) Validate() error {
	return dara.Validate(s)
}

type ListMcpsResponseBodyItemsDeploymentConfigNetworkConfiguration struct {
	// The network mode.
	//
	// example:
	//
	// PUBLIC
	NetworkMode *string `json:"networkMode,omitempty" xml:"networkMode,omitempty"`
	// The ID of the security group.
	//
	// example:
	//
	// sg-example
	SecurityGroupId *string `json:"securityGroupId,omitempty" xml:"securityGroupId,omitempty"`
	// The list of vSwitch IDs.
	VSwitchIds []*string `json:"vSwitchIds,omitempty" xml:"vSwitchIds,omitempty" type:"Repeated"`
	// The ID of the VPC.
	//
	// example:
	//
	// vpc-example
	VpcId *string `json:"vpcId,omitempty" xml:"vpcId,omitempty"`
}

func (s ListMcpsResponseBodyItemsDeploymentConfigNetworkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsDeploymentConfigNetworkConfiguration) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigNetworkConfiguration) GetNetworkMode() *string {
	return s.NetworkMode
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigNetworkConfiguration) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigNetworkConfiguration) GetVSwitchIds() []*string {
	return s.VSwitchIds
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigNetworkConfiguration) GetVpcId() *string {
	return s.VpcId
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigNetworkConfiguration) SetNetworkMode(v string) *ListMcpsResponseBodyItemsDeploymentConfigNetworkConfiguration {
	s.NetworkMode = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigNetworkConfiguration) SetSecurityGroupId(v string) *ListMcpsResponseBodyItemsDeploymentConfigNetworkConfiguration {
	s.SecurityGroupId = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigNetworkConfiguration) SetVSwitchIds(v []*string) *ListMcpsResponseBodyItemsDeploymentConfigNetworkConfiguration {
	s.VSwitchIds = v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigNetworkConfiguration) SetVpcId(v string) *ListMcpsResponseBodyItemsDeploymentConfigNetworkConfiguration {
	s.VpcId = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigNetworkConfiguration) Validate() error {
	return dara.Validate(s)
}

type ListMcpsResponseBodyItemsDeploymentConfigOssMountConfiguration struct {
	// The OSS mount points list.
	MountPoints []*ListMcpsResponseBodyItemsDeploymentConfigOssMountConfigurationMountPoints `json:"mountPoints,omitempty" xml:"mountPoints,omitempty" type:"Repeated"`
}

func (s ListMcpsResponseBodyItemsDeploymentConfigOssMountConfiguration) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsDeploymentConfigOssMountConfiguration) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigOssMountConfiguration) GetMountPoints() []*ListMcpsResponseBodyItemsDeploymentConfigOssMountConfigurationMountPoints {
	return s.MountPoints
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigOssMountConfiguration) SetMountPoints(v []*ListMcpsResponseBodyItemsDeploymentConfigOssMountConfigurationMountPoints) *ListMcpsResponseBodyItemsDeploymentConfigOssMountConfiguration {
	s.MountPoints = v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigOssMountConfiguration) Validate() error {
	if s.MountPoints != nil {
		for _, item := range s.MountPoints {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListMcpsResponseBodyItemsDeploymentConfigOssMountConfigurationMountPoints struct {
	// The OSS bucket name.
	//
	// example:
	//
	// example-bucket
	BucketName *string `json:"bucketName,omitempty" xml:"bucketName,omitempty"`
	// The OSS bucket path.
	//
	// example:
	//
	// /data
	BucketPath *string `json:"bucketPath,omitempty" xml:"bucketPath,omitempty"`
	// The OSS service access endpoint.
	//
	// example:
	//
	// https://oss-cn-hangzhou.aliyuncs.com
	Endpoint *string `json:"endpoint,omitempty" xml:"endpoint,omitempty"`
	// The local mount directory.
	//
	// example:
	//
	// /mnt/data
	MountDir *string `json:"mountDir,omitempty" xml:"mountDir,omitempty"`
	// Specifies whether the mount point is read-only.
	ReadOnly *bool `json:"readOnly,omitempty" xml:"readOnly,omitempty"`
}

func (s ListMcpsResponseBodyItemsDeploymentConfigOssMountConfigurationMountPoints) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsDeploymentConfigOssMountConfigurationMountPoints) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigOssMountConfigurationMountPoints) GetBucketName() *string {
	return s.BucketName
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigOssMountConfigurationMountPoints) GetBucketPath() *string {
	return s.BucketPath
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigOssMountConfigurationMountPoints) GetEndpoint() *string {
	return s.Endpoint
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigOssMountConfigurationMountPoints) GetMountDir() *string {
	return s.MountDir
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigOssMountConfigurationMountPoints) GetReadOnly() *bool {
	return s.ReadOnly
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigOssMountConfigurationMountPoints) SetBucketName(v string) *ListMcpsResponseBodyItemsDeploymentConfigOssMountConfigurationMountPoints {
	s.BucketName = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigOssMountConfigurationMountPoints) SetBucketPath(v string) *ListMcpsResponseBodyItemsDeploymentConfigOssMountConfigurationMountPoints {
	s.BucketPath = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigOssMountConfigurationMountPoints) SetEndpoint(v string) *ListMcpsResponseBodyItemsDeploymentConfigOssMountConfigurationMountPoints {
	s.Endpoint = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigOssMountConfigurationMountPoints) SetMountDir(v string) *ListMcpsResponseBodyItemsDeploymentConfigOssMountConfigurationMountPoints {
	s.MountDir = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigOssMountConfigurationMountPoints) SetReadOnly(v bool) *ListMcpsResponseBodyItemsDeploymentConfigOssMountConfigurationMountPoints {
	s.ReadOnly = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigOssMountConfigurationMountPoints) Validate() error {
	return dara.Validate(s)
}

type ListMcpsResponseBodyItemsDeploymentConfigParameterTransformConfiguration struct {
	// Specifies whether parameter transformation and result enhancement are enabled.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The reserved reference for the parameter transformation and result enhancement rule set.
	//
	// example:
	//
	// rules-1
	RuleSetId *string `json:"ruleSetId,omitempty" xml:"ruleSetId,omitempty"`
	// The transformation rule version.
	//
	// example:
	//
	// 1.0
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
}

func (s ListMcpsResponseBodyItemsDeploymentConfigParameterTransformConfiguration) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsDeploymentConfigParameterTransformConfiguration) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigParameterTransformConfiguration) GetEnabled() *bool {
	return s.Enabled
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigParameterTransformConfiguration) GetRuleSetId() *string {
	return s.RuleSetId
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigParameterTransformConfiguration) GetVersion() *string {
	return s.Version
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigParameterTransformConfiguration) SetEnabled(v bool) *ListMcpsResponseBodyItemsDeploymentConfigParameterTransformConfiguration {
	s.Enabled = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigParameterTransformConfiguration) SetRuleSetId(v string) *ListMcpsResponseBodyItemsDeploymentConfigParameterTransformConfiguration {
	s.RuleSetId = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigParameterTransformConfiguration) SetVersion(v string) *ListMcpsResponseBodyItemsDeploymentConfigParameterTransformConfiguration {
	s.Version = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigParameterTransformConfiguration) Validate() error {
	return dara.Validate(s)
}

type ListMcpsResponseBodyItemsDeploymentConfigProxyConfiguration struct {
	// Specifies whether the MCP proxy is enabled.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s ListMcpsResponseBodyItemsDeploymentConfigProxyConfiguration) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsDeploymentConfigProxyConfiguration) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigProxyConfiguration) GetEnabled() *bool {
	return s.Enabled
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigProxyConfiguration) SetEnabled(v bool) *ListMcpsResponseBodyItemsDeploymentConfigProxyConfiguration {
	s.Enabled = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigProxyConfiguration) Validate() error {
	return dara.Validate(s)
}

type ListMcpsResponseBodyItemsDeploymentConfigRuntimeConfiguration struct {
	// The CPU size, in cores. Default value: 0.25.
	//
	// example:
	//
	// 0.25
	Cpu *float64 `json:"cpu,omitempty" xml:"cpu,omitempty"`
	// The size of the ephemeral disk, in MB. Valid values: 512 and 10240.
	//
	// example:
	//
	// 512
	DiskSize *int32 `json:"diskSize,omitempty" xml:"diskSize,omitempty"`
	// The environment variables.
	EnvironmentVariables map[string]*string `json:"environmentVariables,omitempty" xml:"environmentVariables,omitempty"`
	// The ARN of the RAM role used by user code to access downstream Alibaba Cloud resources.
	//
	// example:
	//
	// acs:ram::1234567890123456:role/agentcore-mcp-execution
	ExecutionRoleArn *string `json:"executionRoleArn,omitempty" xml:"executionRoleArn,omitempty"`
	// Default value: 200.
	//
	// example:
	//
	// 200
	InstanceConcurrency *int32 `json:"instanceConcurrency,omitempty" xml:"instanceConcurrency,omitempty"`
	// The memory size, in MB. Default value: 512.
	//
	// example:
	//
	// 512
	Memory *int32 `json:"memory,omitempty" xml:"memory,omitempty"`
	// Default value: 9000.
	//
	// example:
	//
	// 9000
	Port *int32 `json:"port,omitempty" xml:"port,omitempty"`
	// The timeout period, in seconds. Default value: 300.
	//
	// example:
	//
	// 300
	Timeout *int32 `json:"timeout,omitempty" xml:"timeout,omitempty"`
}

func (s ListMcpsResponseBodyItemsDeploymentConfigRuntimeConfiguration) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsDeploymentConfigRuntimeConfiguration) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigRuntimeConfiguration) GetCpu() *float64 {
	return s.Cpu
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigRuntimeConfiguration) GetDiskSize() *int32 {
	return s.DiskSize
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigRuntimeConfiguration) GetEnvironmentVariables() map[string]*string {
	return s.EnvironmentVariables
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigRuntimeConfiguration) GetExecutionRoleArn() *string {
	return s.ExecutionRoleArn
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigRuntimeConfiguration) GetInstanceConcurrency() *int32 {
	return s.InstanceConcurrency
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigRuntimeConfiguration) GetMemory() *int32 {
	return s.Memory
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigRuntimeConfiguration) GetPort() *int32 {
	return s.Port
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigRuntimeConfiguration) GetTimeout() *int32 {
	return s.Timeout
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigRuntimeConfiguration) SetCpu(v float64) *ListMcpsResponseBodyItemsDeploymentConfigRuntimeConfiguration {
	s.Cpu = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigRuntimeConfiguration) SetDiskSize(v int32) *ListMcpsResponseBodyItemsDeploymentConfigRuntimeConfiguration {
	s.DiskSize = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigRuntimeConfiguration) SetEnvironmentVariables(v map[string]*string) *ListMcpsResponseBodyItemsDeploymentConfigRuntimeConfiguration {
	s.EnvironmentVariables = v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigRuntimeConfiguration) SetExecutionRoleArn(v string) *ListMcpsResponseBodyItemsDeploymentConfigRuntimeConfiguration {
	s.ExecutionRoleArn = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigRuntimeConfiguration) SetInstanceConcurrency(v int32) *ListMcpsResponseBodyItemsDeploymentConfigRuntimeConfiguration {
	s.InstanceConcurrency = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigRuntimeConfiguration) SetMemory(v int32) *ListMcpsResponseBodyItemsDeploymentConfigRuntimeConfiguration {
	s.Memory = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigRuntimeConfiguration) SetPort(v int32) *ListMcpsResponseBodyItemsDeploymentConfigRuntimeConfiguration {
	s.Port = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigRuntimeConfiguration) SetTimeout(v int32) *ListMcpsResponseBodyItemsDeploymentConfigRuntimeConfiguration {
	s.Timeout = &v
	return s
}

func (s *ListMcpsResponseBodyItemsDeploymentConfigRuntimeConfiguration) Validate() error {
	return dara.Validate(s)
}

type ListMcpsResponseBodyItemsMarketSource struct {
	// The MCP marketplace template ID.
	//
	// example:
	//
	// market-1
	MarketItemId *string `json:"marketItemId,omitempty" xml:"marketItemId,omitempty"`
}

func (s ListMcpsResponseBodyItemsMarketSource) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsMarketSource) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsMarketSource) GetMarketItemId() *string {
	return s.MarketItemId
}

func (s *ListMcpsResponseBodyItemsMarketSource) SetMarketItemId(v string) *ListMcpsResponseBodyItemsMarketSource {
	s.MarketItemId = &v
	return s
}

func (s *ListMcpsResponseBodyItemsMarketSource) Validate() error {
	return dara.Validate(s)
}

type ListMcpsResponseBodyItemsOperation struct {
	// The desensitized error of the current publish operation. This field indicates gateway or production link failures that occur after the origin server validation passes.
	Error *ListMcpsResponseBodyItemsOperationError `json:"error,omitempty" xml:"error,omitempty" type:"Struct"`
	// The identifier of the current or most recent release operation.
	//
	// example:
	//
	// 3541f1af-87cc-45d1-a28e-94ec5633b931
	OperationId *string `json:"operationId,omitempty" xml:"operationId,omitempty"`
	// Compute deployment, origin verification, summary saving, gateway release, ingress credential synchronization, formal link verification, or deployment submission. Old tasks retain their original stage semantics.
	//
	// example:
	//
	// VALIDATE_ORIGIN
	Stage *string `json:"stage,omitempty" xml:"stage,omitempty"`
	// PENDING, RUNNING, SUCCEEDED, or FAILED.
	//
	// example:
	//
	// RUNNING
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// Currently PUBLISH.
	//
	// example:
	//
	// PUBLISH
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The time in ISO 8601 UTC format.
	//
	// example:
	//
	// 2026-11-19T08:30:00Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
}

func (s ListMcpsResponseBodyItemsOperation) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsOperation) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsOperation) GetError() *ListMcpsResponseBodyItemsOperationError {
	return s.Error
}

func (s *ListMcpsResponseBodyItemsOperation) GetOperationId() *string {
	return s.OperationId
}

func (s *ListMcpsResponseBodyItemsOperation) GetStage() *string {
	return s.Stage
}

func (s *ListMcpsResponseBodyItemsOperation) GetStatus() *string {
	return s.Status
}

func (s *ListMcpsResponseBodyItemsOperation) GetType() *string {
	return s.Type
}

func (s *ListMcpsResponseBodyItemsOperation) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *ListMcpsResponseBodyItemsOperation) SetError(v *ListMcpsResponseBodyItemsOperationError) *ListMcpsResponseBodyItemsOperation {
	s.Error = v
	return s
}

func (s *ListMcpsResponseBodyItemsOperation) SetOperationId(v string) *ListMcpsResponseBodyItemsOperation {
	s.OperationId = &v
	return s
}

func (s *ListMcpsResponseBodyItemsOperation) SetStage(v string) *ListMcpsResponseBodyItemsOperation {
	s.Stage = &v
	return s
}

func (s *ListMcpsResponseBodyItemsOperation) SetStatus(v string) *ListMcpsResponseBodyItemsOperation {
	s.Status = &v
	return s
}

func (s *ListMcpsResponseBodyItemsOperation) SetType(v string) *ListMcpsResponseBodyItemsOperation {
	s.Type = &v
	return s
}

func (s *ListMcpsResponseBodyItemsOperation) SetUpdatedAt(v string) *ListMcpsResponseBodyItemsOperation {
	s.UpdatedAt = &v
	return s
}

func (s *ListMcpsResponseBodyItemsOperation) Validate() error {
	if s.Error != nil {
		if err := s.Error.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListMcpsResponseBodyItemsOperationError struct {
	// Returns only bounded diagnostic codes and does not return the original error body from the origin.
	//
	// example:
	//
	// PROBE_TIMEOUT
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The necessary diagnostics that are trimmed and desensitized, excluding credentials or original responses.
	//
	// example:
	//
	// The probe deadline was exceeded.
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// Indicates whether it is suitable to retry according to a restricted policy. It does not trigger automatic retries.
	Retryable *bool `json:"retryable,omitempty" xml:"retryable,omitempty"`
	// MAGIC, ROUTER, NETWORK, ORIGIN, or UNKNOWN. It is determined only based on actual evidence.
	//
	// example:
	//
	// UNKNOWN
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
	// The detection or release stage where the error occurred.
	//
	// example:
	//
	// INITIALIZE
	Stage *string `json:"stage,omitempty" xml:"stage,omitempty"`
}

func (s ListMcpsResponseBodyItemsOperationError) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsOperationError) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsOperationError) GetCode() *string {
	return s.Code
}

func (s *ListMcpsResponseBodyItemsOperationError) GetMessage() *string {
	return s.Message
}

func (s *ListMcpsResponseBodyItemsOperationError) GetRetryable() *bool {
	return s.Retryable
}

func (s *ListMcpsResponseBodyItemsOperationError) GetSource() *string {
	return s.Source
}

func (s *ListMcpsResponseBodyItemsOperationError) GetStage() *string {
	return s.Stage
}

func (s *ListMcpsResponseBodyItemsOperationError) SetCode(v string) *ListMcpsResponseBodyItemsOperationError {
	s.Code = &v
	return s
}

func (s *ListMcpsResponseBodyItemsOperationError) SetMessage(v string) *ListMcpsResponseBodyItemsOperationError {
	s.Message = &v
	return s
}

func (s *ListMcpsResponseBodyItemsOperationError) SetRetryable(v bool) *ListMcpsResponseBodyItemsOperationError {
	s.Retryable = &v
	return s
}

func (s *ListMcpsResponseBodyItemsOperationError) SetSource(v string) *ListMcpsResponseBodyItemsOperationError {
	s.Source = &v
	return s
}

func (s *ListMcpsResponseBodyItemsOperationError) SetStage(v string) *ListMcpsResponseBodyItemsOperationError {
	s.Stage = &v
	return s
}

func (s *ListMcpsResponseBodyItemsOperationError) Validate() error {
	return dara.Validate(s)
}

type ListMcpsResponseBodyItemsOriginProbe struct {
	// Returned only for CODE_PACKAGE. It is cleared when a new task starts and is empty if no verification has been performed or if the old task did not perform verification. If a subsequent release fails, this summary is retained, which does not indicate real-time health or the active version status.
	LastResult *ListMcpsResponseBodyItemsOriginProbeLastResult `json:"lastResult,omitempty" xml:"lastResult,omitempty" type:"Struct"`
}

func (s ListMcpsResponseBodyItemsOriginProbe) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsOriginProbe) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsOriginProbe) GetLastResult() *ListMcpsResponseBodyItemsOriginProbeLastResult {
	return s.LastResult
}

func (s *ListMcpsResponseBodyItemsOriginProbe) SetLastResult(v *ListMcpsResponseBodyItemsOriginProbeLastResult) *ListMcpsResponseBodyItemsOriginProbe {
	s.LastResult = v
	return s
}

func (s *ListMcpsResponseBodyItemsOriginProbe) Validate() error {
	if s.LastResult != nil {
		if err := s.LastResult.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListMcpsResponseBodyItemsOriginProbeLastResult struct {
	// The actual configuration confirmed by evidence in this verification. It is empty when no confirmed information is available and is not inferred from the expected configuration.
	ActualConfiguration *ListMcpsResponseBodyItemsOriginProbeLastResultActualConfiguration `json:"actualConfiguration,omitempty" xml:"actualConfiguration,omitempty" type:"Struct"`
	// Empty upon success. It only saves the desensitized diagnostics required for this verification.
	Error *ListMcpsResponseBodyItemsOriginProbeLastResultError `json:"error,omitempty" xml:"error,omitempty" type:"Struct"`
	// The time of this origin verification in ISO 8601 UTC format.
	//
	// example:
	//
	// 2026-11-19T08:30:00Z
	ProbedAt *string `json:"probedAt,omitempty" xml:"probedAt,omitempty"`
	// CONNECT, DISCOVER, INITIALIZE, SESSION_CHECK, CLEANUP, or COMPLETE.
	//
	// example:
	//
	// COMPLETE
	Stage *string `json:"stage,omitempty" xml:"stage,omitempty"`
	// SUCCESS or FAILED. It is SUCCESS if the protocol and applicable session checks pass. Not declaring any capabilities does not affect the pass status.
	//
	// example:
	//
	// SUCCESS
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s ListMcpsResponseBodyItemsOriginProbeLastResult) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsOriginProbeLastResult) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsOriginProbeLastResult) GetActualConfiguration() *ListMcpsResponseBodyItemsOriginProbeLastResultActualConfiguration {
	return s.ActualConfiguration
}

func (s *ListMcpsResponseBodyItemsOriginProbeLastResult) GetError() *ListMcpsResponseBodyItemsOriginProbeLastResultError {
	return s.Error
}

func (s *ListMcpsResponseBodyItemsOriginProbeLastResult) GetProbedAt() *string {
	return s.ProbedAt
}

func (s *ListMcpsResponseBodyItemsOriginProbeLastResult) GetStage() *string {
	return s.Stage
}

func (s *ListMcpsResponseBodyItemsOriginProbeLastResult) GetStatus() *string {
	return s.Status
}

func (s *ListMcpsResponseBodyItemsOriginProbeLastResult) SetActualConfiguration(v *ListMcpsResponseBodyItemsOriginProbeLastResultActualConfiguration) *ListMcpsResponseBodyItemsOriginProbeLastResult {
	s.ActualConfiguration = v
	return s
}

func (s *ListMcpsResponseBodyItemsOriginProbeLastResult) SetError(v *ListMcpsResponseBodyItemsOriginProbeLastResultError) *ListMcpsResponseBodyItemsOriginProbeLastResult {
	s.Error = v
	return s
}

func (s *ListMcpsResponseBodyItemsOriginProbeLastResult) SetProbedAt(v string) *ListMcpsResponseBodyItemsOriginProbeLastResult {
	s.ProbedAt = &v
	return s
}

func (s *ListMcpsResponseBodyItemsOriginProbeLastResult) SetStage(v string) *ListMcpsResponseBodyItemsOriginProbeLastResult {
	s.Stage = &v
	return s
}

func (s *ListMcpsResponseBodyItemsOriginProbeLastResult) SetStatus(v string) *ListMcpsResponseBodyItemsOriginProbeLastResult {
	s.Status = &v
	return s
}

func (s *ListMcpsResponseBodyItemsOriginProbeLastResult) Validate() error {
	if s.ActualConfiguration != nil {
		if err := s.ActualConfiguration.Validate(); err != nil {
			return err
		}
	}
	if s.Error != nil {
		if err := s.Error.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListMcpsResponseBodyItemsOriginProbeLastResultActualConfiguration struct {
	// The verified legacy or modern policy. It is empty when not confirmed.
	//
	// example:
	//
	// modern
	BackendMcpProtocol *string `json:"backendMcpProtocol,omitempty" xml:"backendMcpProtocol,omitempty"`
	// The verified SSE or StreamableHTTP. It is empty when not confirmed.
	//
	// example:
	//
	// StreamableHTTP
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
	// The actual negotiated or selected and verified date version. It is empty when not confirmed.
	//
	// example:
	//
	// 2025-03-26
	ProtocolVersion *string `json:"protocolVersion,omitempty" xml:"protocolVersion,omitempty"`
	// STATEFUL, STATELESS, or NOT_APPLICABLE. It is empty when not confirmed.
	//
	// example:
	//
	// STATELESS
	SessionMode *string `json:"sessionMode,omitempty" xml:"sessionMode,omitempty"`
}

func (s ListMcpsResponseBodyItemsOriginProbeLastResultActualConfiguration) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsOriginProbeLastResultActualConfiguration) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsOriginProbeLastResultActualConfiguration) GetBackendMcpProtocol() *string {
	return s.BackendMcpProtocol
}

func (s *ListMcpsResponseBodyItemsOriginProbeLastResultActualConfiguration) GetProtocol() *string {
	return s.Protocol
}

func (s *ListMcpsResponseBodyItemsOriginProbeLastResultActualConfiguration) GetProtocolVersion() *string {
	return s.ProtocolVersion
}

func (s *ListMcpsResponseBodyItemsOriginProbeLastResultActualConfiguration) GetSessionMode() *string {
	return s.SessionMode
}

func (s *ListMcpsResponseBodyItemsOriginProbeLastResultActualConfiguration) SetBackendMcpProtocol(v string) *ListMcpsResponseBodyItemsOriginProbeLastResultActualConfiguration {
	s.BackendMcpProtocol = &v
	return s
}

func (s *ListMcpsResponseBodyItemsOriginProbeLastResultActualConfiguration) SetProtocol(v string) *ListMcpsResponseBodyItemsOriginProbeLastResultActualConfiguration {
	s.Protocol = &v
	return s
}

func (s *ListMcpsResponseBodyItemsOriginProbeLastResultActualConfiguration) SetProtocolVersion(v string) *ListMcpsResponseBodyItemsOriginProbeLastResultActualConfiguration {
	s.ProtocolVersion = &v
	return s
}

func (s *ListMcpsResponseBodyItemsOriginProbeLastResultActualConfiguration) SetSessionMode(v string) *ListMcpsResponseBodyItemsOriginProbeLastResultActualConfiguration {
	s.SessionMode = &v
	return s
}

func (s *ListMcpsResponseBodyItemsOriginProbeLastResultActualConfiguration) Validate() error {
	return dara.Validate(s)
}

type ListMcpsResponseBodyItemsOriginProbeLastResultError struct {
	// Returns only bounded diagnostic codes and does not return the original error body from the origin.
	//
	// example:
	//
	// PROBE_TIMEOUT
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The necessary diagnostics that are trimmed and desensitized, excluding credentials or original responses.
	//
	// example:
	//
	// The probe deadline was exceeded.
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// Indicates whether it is suitable to retry according to a restricted policy. It does not trigger automatic retries.
	Retryable *bool `json:"retryable,omitempty" xml:"retryable,omitempty"`
	// MAGIC, ROUTER, NETWORK, ORIGIN, or UNKNOWN. It is determined only based on actual evidence.
	//
	// example:
	//
	// UNKNOWN
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
	// The detection or release stage where the error occurred.
	//
	// example:
	//
	// INITIALIZE
	Stage *string `json:"stage,omitempty" xml:"stage,omitempty"`
}

func (s ListMcpsResponseBodyItemsOriginProbeLastResultError) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsOriginProbeLastResultError) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsOriginProbeLastResultError) GetCode() *string {
	return s.Code
}

func (s *ListMcpsResponseBodyItemsOriginProbeLastResultError) GetMessage() *string {
	return s.Message
}

func (s *ListMcpsResponseBodyItemsOriginProbeLastResultError) GetRetryable() *bool {
	return s.Retryable
}

func (s *ListMcpsResponseBodyItemsOriginProbeLastResultError) GetSource() *string {
	return s.Source
}

func (s *ListMcpsResponseBodyItemsOriginProbeLastResultError) GetStage() *string {
	return s.Stage
}

func (s *ListMcpsResponseBodyItemsOriginProbeLastResultError) SetCode(v string) *ListMcpsResponseBodyItemsOriginProbeLastResultError {
	s.Code = &v
	return s
}

func (s *ListMcpsResponseBodyItemsOriginProbeLastResultError) SetMessage(v string) *ListMcpsResponseBodyItemsOriginProbeLastResultError {
	s.Message = &v
	return s
}

func (s *ListMcpsResponseBodyItemsOriginProbeLastResultError) SetRetryable(v bool) *ListMcpsResponseBodyItemsOriginProbeLastResultError {
	s.Retryable = &v
	return s
}

func (s *ListMcpsResponseBodyItemsOriginProbeLastResultError) SetSource(v string) *ListMcpsResponseBodyItemsOriginProbeLastResultError {
	s.Source = &v
	return s
}

func (s *ListMcpsResponseBodyItemsOriginProbeLastResultError) SetStage(v string) *ListMcpsResponseBodyItemsOriginProbeLastResultError {
	s.Stage = &v
	return s
}

func (s *ListMcpsResponseBodyItemsOriginProbeLastResultError) Validate() error {
	return dara.Validate(s)
}

type ListMcpsResponseBodyItemsVirtualConfig struct {
	// The source MCPs selected for the virtual MCP. This field is required for virtual MCPs. Specify 1 to 10 different source MCPs.
	Sources []*ListMcpsResponseBodyItemsVirtualConfigSources `json:"sources,omitempty" xml:"sources,omitempty" type:"Repeated"`
}

func (s ListMcpsResponseBodyItemsVirtualConfig) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsVirtualConfig) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsVirtualConfig) GetSources() []*ListMcpsResponseBodyItemsVirtualConfigSources {
	return s.Sources
}

func (s *ListMcpsResponseBodyItemsVirtualConfig) SetSources(v []*ListMcpsResponseBodyItemsVirtualConfigSources) *ListMcpsResponseBodyItemsVirtualConfig {
	s.Sources = v
	return s
}

func (s *ListMcpsResponseBodyItemsVirtualConfig) Validate() error {
	if s.Sources != nil {
		for _, item := range s.Sources {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListMcpsResponseBodyItemsVirtualConfigSources struct {
	// The source MCP ID in the current workspace. This field is required for virtual MCPs.
	//
	// example:
	//
	// mcp-server-source-1
	McpServerId *string `json:"mcpServerId,omitempty" xml:"mcpServerId,omitempty"`
	// The manually selected tools. This field is required for virtual MCPs. Specify at least one tool per source and up to 100 tools across all sources.
	Tools []*ListMcpsResponseBodyItemsVirtualConfigSourcesTools `json:"tools,omitempty" xml:"tools,omitempty" type:"Repeated"`
}

func (s ListMcpsResponseBodyItemsVirtualConfigSources) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsVirtualConfigSources) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsVirtualConfigSources) GetMcpServerId() *string {
	return s.McpServerId
}

func (s *ListMcpsResponseBodyItemsVirtualConfigSources) GetTools() []*ListMcpsResponseBodyItemsVirtualConfigSourcesTools {
	return s.Tools
}

func (s *ListMcpsResponseBodyItemsVirtualConfigSources) SetMcpServerId(v string) *ListMcpsResponseBodyItemsVirtualConfigSources {
	s.McpServerId = &v
	return s
}

func (s *ListMcpsResponseBodyItemsVirtualConfigSources) SetTools(v []*ListMcpsResponseBodyItemsVirtualConfigSourcesTools) *ListMcpsResponseBodyItemsVirtualConfigSources {
	s.Tools = v
	return s
}

func (s *ListMcpsResponseBodyItemsVirtualConfigSources) Validate() error {
	if s.Tools != nil {
		for _, item := range s.Tools {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListMcpsResponseBodyItemsVirtualConfigSourcesTools struct {
	// The definition digest obtained from the ListMcpTools operation or validation results of the source MCP. This field is required for virtual MCPs. The client must pass this value back as is without calculating it. It is used only to manually update the validation baseline and does not freeze the runtime schema.
	//
	// example:
	//
	// e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855
	ExpectedDigest *string `json:"expectedDigest,omitempty" xml:"expectedDigest,omitempty"`
	// The name of the source tool. This field is required for virtual MCPs.
	//
	// example:
	//
	// get-current-time
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s ListMcpsResponseBodyItemsVirtualConfigSourcesTools) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsVirtualConfigSourcesTools) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsVirtualConfigSourcesTools) GetExpectedDigest() *string {
	return s.ExpectedDigest
}

func (s *ListMcpsResponseBodyItemsVirtualConfigSourcesTools) GetName() *string {
	return s.Name
}

func (s *ListMcpsResponseBodyItemsVirtualConfigSourcesTools) SetExpectedDigest(v string) *ListMcpsResponseBodyItemsVirtualConfigSourcesTools {
	s.ExpectedDigest = &v
	return s
}

func (s *ListMcpsResponseBodyItemsVirtualConfigSourcesTools) SetName(v string) *ListMcpsResponseBodyItemsVirtualConfigSourcesTools {
	s.Name = &v
	return s
}

func (s *ListMcpsResponseBodyItemsVirtualConfigSourcesTools) Validate() error {
	return dara.Validate(s)
}
