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
	// The list of MCP server addresses.
	Addresses []*string `json:"addresses,omitempty" xml:"addresses,omitempty" type:"Repeated"`
	// The applied revision number.
	//
	// example:
	//
	// 1
	AppliedRevision *int64 `json:"appliedRevision,omitempty" xml:"appliedRevision,omitempty"`
	// The applied source and tool selection.
	AppliedVirtualConfig *ListMcpsResponseBodyItemsAppliedVirtualConfig `json:"appliedVirtualConfig,omitempty" xml:"appliedVirtualConfig,omitempty" type:"Struct"`
	// The backend authentication configuration. The enabled field specifies whether it is enabled. directProxy is the custom authentication header for the direct proxy. httpToMcp is the list of OpenAPI credentials for HTTP_TO_MCP.
	Auth *ListMcpsResponseBodyItemsAuth `json:"auth,omitempty" xml:"auth,omitempty" type:"Struct"`
	// The backend MCP protocol strategy.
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
	// The deployment configuration for the code-deployed MCP.
	DeploymentConfig *ListMcpsResponseBodyItemsDeploymentConfig `json:"deploymentConfig,omitempty" xml:"deploymentConfig,omitempty" type:"Struct"`
	// The description.
	//
	// example:
	//
	// Sample description to illustrate the purpose of the resource
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The MCP endpoint that can be called by users or agents. This field is empty before the deployment is complete.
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
	// The header passthrough configuration for a direct MCP.
	HeaderPassthrough *ListMcpsResponseBodyItemsHeaderPassthrough `json:"headerPassthrough,omitempty" xml:"headerPassthrough,omitempty" type:"Struct"`
	// The ID of the last tool validation.
	//
	// example:
	//
	// val-1234567890
	LastValidationId *string `json:"lastValidationId,omitempty" xml:"lastValidationId,omitempty"`
	// The status of the last tool validation.
	//
	// example:
	//
	// COMPLETED
	LastValidationStatus *string `json:"lastValidationStatus,omitempty" xml:"lastValidationStatus,omitempty"`
	// The MCP source marketplace template.
	MarketSource *ListMcpsResponseBodyItemsMarketSource `json:"marketSource,omitempty" xml:"marketSource,omitempty" type:"Struct"`
	// The MCP server ID.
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
	// The official usage tag managed by the server.
	//
	// example:
	//
	// KNOWLEDGE_BASE
	OfficialTag *string `json:"officialTag,omitempty" xml:"officialTag,omitempty"`
	// The progress of the publish operation.
	Operation *ListMcpsResponseBodyItemsOperation `json:"operation,omitempty" xml:"operation,omitempty" type:"Struct"`
	// The ID of the publishing task.
	//
	// example:
	//
	// task-1234567890
	OperationTaskId *string `json:"operationTaskId,omitempty" xml:"operationTaskId,omitempty"`
	// The origin probe summary.
	OriginProbe *ListMcpsResponseBodyItemsOriginProbe `json:"originProbe,omitempty" xml:"originProbe,omitempty" type:"Struct"`
	// The date version of the origin MCP protocol.
	//
	// example:
	//
	// 2025-03-26
	OriginProtocolVersion *string `json:"originProtocolVersion,omitempty" xml:"originProtocolVersion,omitempty"`
	// The access permission mode. PUBLIC indicates public access, and CONTROLLED indicates that access is controlled based on permission rules.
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
	// The immutable address of the current active image.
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
	// Resource processing completed
	StatusReason *string `json:"statusReason,omitempty" xml:"statusReason,omitempty"`
	// The reason code for the publishing failure.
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
	// The target source and tool selection.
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

func (s *ListMcpsResponseBodyItems) GetHeaderPassthrough() *ListMcpsResponseBodyItemsHeaderPassthrough {
	return s.HeaderPassthrough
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

func (s *ListMcpsResponseBodyItems) SetHeaderPassthrough(v *ListMcpsResponseBodyItemsHeaderPassthrough) *ListMcpsResponseBodyItems {
	s.HeaderPassthrough = v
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
	if s.HeaderPassthrough != nil {
		if err := s.HeaderPassthrough.Validate(); err != nil {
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
	// The source MCPs selected by the virtual MCP.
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
	// The source MCP ID in the current workspace. This parameter is required for a virtual MCP.
	//
	// example:
	//
	// mcp-server-source-1
	McpServerId *string `json:"mcpServerId,omitempty" xml:"mcpServerId,omitempty"`
	// The manually selected tools. This parameter is required for a virtual MCP. You must select at least one tool per source, and the total number of tools across all sources cannot exceed 100.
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
	// The expected SHA-256 definition digest returned by the ListMcpTools operation or the validation result. This parameter is required for a virtual MCP.
	//
	// example:
	//
	// e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855
	ExpectedDigest *string `json:"expectedDigest,omitempty" xml:"expectedDigest,omitempty"`
	// The name of the source tool. This parameter is required for a virtual MCP.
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
	// The direct authentication method.
	//
	// example:
	//
	// OAUTH2
	AuthenticationType *string `json:"authenticationType,omitempty" xml:"authenticationType,omitempty"`
	// The caller API key authentication configuration for code-deployed MCP.
	CodePackage *ListMcpsResponseBodyItemsAuthCodePackage `json:"codePackage,omitempty" xml:"codePackage,omitempty" type:"Struct"`
	// The authentication configuration for the direct proxy.
	DirectProxy *ListMcpsResponseBodyItemsAuthDirectProxy `json:"directProxy,omitempty" xml:"directProxy,omitempty" type:"Struct"`
	// Specifies whether the configuration is enabled.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The list of HTTP_TO_MCP authentication configurations.
	HttpToMcp []*ListMcpsResponseBodyItemsAuthHttpToMcp `json:"httpToMcp,omitempty" xml:"httpToMcp,omitempty" type:"Repeated"`
	// The OAuth2 credential ID.
	//
	// example:
	//
	// cred-123456789d3c4efbbc7db5677856744a
	Oauth2CredentialId *string `json:"oauth2CredentialId,omitempty" xml:"oauth2CredentialId,omitempty"`
}

func (s ListMcpsResponseBodyItemsAuth) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsAuth) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsAuth) GetAuthenticationType() *string {
	return s.AuthenticationType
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

func (s *ListMcpsResponseBodyItemsAuth) GetOauth2CredentialId() *string {
	return s.Oauth2CredentialId
}

func (s *ListMcpsResponseBodyItemsAuth) SetAuthenticationType(v string) *ListMcpsResponseBodyItemsAuth {
	s.AuthenticationType = &v
	return s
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

func (s *ListMcpsResponseBodyItemsAuth) SetOauth2CredentialId(v string) *ListMcpsResponseBodyItemsAuth {
	s.Oauth2CredentialId = &v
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
	// The API key used to verify the MCP caller.
	//
	// example:
	//
	// example-api-key
	ApiKey *string `json:"apiKey,omitempty" xml:"apiKey,omitempty"`
	// The name of the request header that carries the API key.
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
	// The MCP ingress access control.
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
	// References an AgentCore credential when the mode is set to CREDENTIAL.
	//
	// example:
	//
	// credential-id
	CredentialId *string `json:"credentialId,omitempty" xml:"credentialId,omitempty"`
	// Deprecated
	//
	// Specifies whether to enable ingress access control.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// Deprecated
	//
	// ANONYMOUS indicates anonymous access. CREDENTIAL indicates that AgentCore access credentials are used.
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
	// Specifies whether to enable authorization.
	AuthorizationEnabled *bool `json:"authorizationEnabled,omitempty" xml:"authorizationEnabled,omitempty"`
	// The credential provider ARN.
	//
	// example:
	//
	// acs:agentidentity:cn-hangzhou:1234567890123456:provider/example
	CredentialProviderArn *string `json:"credentialProviderArn,omitempty" xml:"credentialProviderArn,omitempty"`
	// The type of the credential provider.
	//
	// example:
	//
	// oauth2
	CredentialProviderType *string `json:"credentialProviderType,omitempty" xml:"credentialProviderType,omitempty"`
	// Specifies whether to enable Agent Identity.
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
	// The temporary code package token returned by GetMcpCodePackageUploadUrl. It is used to create or update a code deployment after the presigned upload is complete.
	//
	// example:
	//
	// upload-token
	CodePackageToken *string `json:"codePackageToken,omitempty" xml:"codePackageToken,omitempty"`
	// The complete startup command, passed sequentially by parameter boundaries. For example, when using supergateway to start a stdio MCP, pass supergateway, --stdio, the complete subcommand, and the remaining parameters.
	Command []*string `json:"command,omitempty" xml:"command,omitempty" type:"Repeated"`
	// The code package runtime, such as python3.13, nodejs22, or java17.
	//
	// example:
	//
	// python3.13
	Language *string `json:"language,omitempty" xml:"language,omitempty"`
	// The name of the customer\"s OSS bucket.
	//
	// example:
	//
	// agentcore-my-bucket-hz
	OssBucketName *string `json:"ossBucketName,omitempty" xml:"ossBucketName,omitempty"`
	// The object key of the code package in the customer\"s OSS bucket.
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
	// The ID of the ACR instance.
	//
	// example:
	//
	// cri-example
	AcrInstanceId *string `json:"acrInstanceId,omitempty" xml:"acrInstanceId,omitempty"`
	// The startup command.
	Command []*string `json:"command,omitempty" xml:"command,omitempty" type:"Repeated"`
	// The container entrypoint parameters.
	Entrypoint []*string `json:"entrypoint,omitempty" xml:"entrypoint,omitempty" type:"Repeated"`
	// The address of the container image.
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
	// The MCP runtime mode. Custom containers must currently expose the standard MCP themselves. The value is SELF_HOSTED.
	//
	// example:
	//
	// SELF_HOSTED
	McpRuntimeMode *string `json:"mcpRuntimeMode,omitempty" xml:"mcpRuntimeMode,omitempty"`
	// The custom image registry configuration.
	RegistryConfig *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfig `json:"registryConfig,omitempty" xml:"registryConfig,omitempty" type:"Struct"`
	// The container source type. Currently, this is fixed to CONTAINER_IMAGE.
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
	// The authentication configuration for the image registry.
	AuthConfig *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigAuthConfig `json:"authConfig,omitempty" xml:"authConfig,omitempty" type:"Struct"`
	// The certificate configuration for the image registry.
	CertConfig *ListMcpsResponseBodyItemsDeploymentConfigContainerConfigurationRegistryConfigCertConfig `json:"certConfig,omitempty" xml:"certConfig,omitempty" type:"Struct"`
	// The network configuration for pulling images.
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
	// The password for the image registry.
	//
	// example:
	//
	// example-password
	Password *string `json:"password,omitempty" xml:"password,omitempty"`
	// The username for the image registry.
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
	// Specifies whether to skip certificate verification.
	//
	// example:
	//
	// false
	Insecure *bool `json:"insecure,omitempty" xml:"insecure,omitempty"`
	// The root certificate.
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
	// The security group ID.
	//
	// example:
	//
	// sg-example
	SecurityGroupId *string `json:"securityGroupId,omitempty" xml:"securityGroupId,omitempty"`
	// The vSwitch ID.
	//
	// example:
	//
	// vsw-example
	VSwitchId *string `json:"vSwitchId,omitempty" xml:"vSwitchId,omitempty"`
	// VPC ID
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
	// Executes the PRE_LIST_TOOLS, PRE_CALL_TOOL, POST_LIST_TOOLS, and POST_CALL_TOOL hooks in the order of the array.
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
	// The API version of the hook.
	//
	// example:
	//
	// 1.0
	ApiVersion *string `json:"apiVersion,omitempty" xml:"apiVersion,omitempty"`
	// The description of the hook.
	//
	// example:
	//
	// Record MCP tool invocation
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// Specifies whether to enable the hook.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The hook event.
	//
	// example:
	//
	// PRE_CALL_TOOL
	Event *string `json:"event,omitempty" xml:"event,omitempty"`
	// The request headers of the hook.
	Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
	// The timeout period in milliseconds.
	//
	// example:
	//
	// 3000
	Timeout *int32 `json:"timeout,omitempty" xml:"timeout,omitempty"`
	// The callback URL of the hook.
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
	// The start rule for splitting FC logs.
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
	// The maximum number of concurrent sessions per instance. Currently, this value is fixed to 1.
	//
	// example:
	//
	// 1
	SessionConcurrencyPerInstance *int32 `json:"sessionConcurrencyPerInstance,omitempty" xml:"sessionConcurrencyPerInstance,omitempty"`
	// The session idle timeout, in seconds. Default value: 1800.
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
	// The session mode.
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
	// The ID of the user group that runs the process.
	//
	// example:
	//
	// 1000
	GroupId *int32 `json:"groupId,omitempty" xml:"groupId,omitempty"`
	// The list of NAS mount points.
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
	// The address of the NAS service.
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
	// The security group ID.
	//
	// example:
	//
	// sg-example
	SecurityGroupId *string `json:"securityGroupId,omitempty" xml:"securityGroupId,omitempty"`
	// The vSwitch IDs.
	VSwitchIds []*string `json:"vSwitchIds,omitempty" xml:"vSwitchIds,omitempty" type:"Repeated"`
	// The VPC ID.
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
	// The list of OSS mount points.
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
	// The name of the OSS bucket.
	//
	// example:
	//
	// example-bucket
	BucketName *string `json:"bucketName,omitempty" xml:"bucketName,omitempty"`
	// The path in the OSS bucket.
	//
	// example:
	//
	// /data
	BucketPath *string `json:"bucketPath,omitempty" xml:"bucketPath,omitempty"`
	// The endpoint used to access the OSS service.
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
	// Specifies whether to enable parameter transformation and result enhancement.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The reserved reference for the parameter transformation and result enhancement rule set.
	//
	// example:
	//
	// rules-1
	RuleSetId *string `json:"ruleSetId,omitempty" xml:"ruleSetId,omitempty"`
	// The version of the transformation rule.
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
	// Specifies whether to enable the MCP proxy.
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
	// The ephemeral disk size, in MB. Valid values: 512 and 10240.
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
	// The maximum number of concurrent requests per instance. Default value: 200.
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
	// The service port. Default value: 9000.
	//
	// example:
	//
	// 9000
	Port *int32 `json:"port,omitempty" xml:"port,omitempty"`
	// The function timeout period, in seconds. Default value: 300.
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

type ListMcpsResponseBodyItemsHeaderPassthrough struct {
	// Specifies whether to enable request header passthrough for a direct MCP. A value of true indicates that the request headers specified in headerNames are passed through. A value of false indicates that passthrough is disabled. This switch is independent of the backend authentication switch.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The names of the headers to be passed through.
	HeaderNames []*string `json:"headerNames,omitempty" xml:"headerNames,omitempty" type:"Repeated"`
}

func (s ListMcpsResponseBodyItemsHeaderPassthrough) String() string {
	return dara.Prettify(s)
}

func (s ListMcpsResponseBodyItemsHeaderPassthrough) GoString() string {
	return s.String()
}

func (s *ListMcpsResponseBodyItemsHeaderPassthrough) GetEnabled() *bool {
	return s.Enabled
}

func (s *ListMcpsResponseBodyItemsHeaderPassthrough) GetHeaderNames() []*string {
	return s.HeaderNames
}

func (s *ListMcpsResponseBodyItemsHeaderPassthrough) SetEnabled(v bool) *ListMcpsResponseBodyItemsHeaderPassthrough {
	s.Enabled = &v
	return s
}

func (s *ListMcpsResponseBodyItemsHeaderPassthrough) SetHeaderNames(v []*string) *ListMcpsResponseBodyItemsHeaderPassthrough {
	s.HeaderNames = v
	return s
}

func (s *ListMcpsResponseBodyItemsHeaderPassthrough) Validate() error {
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
	// The publish error.
	Error *ListMcpsResponseBodyItemsOperationError `json:"error,omitempty" xml:"error,omitempty" type:"Struct"`
	// The publish operation ID.
	//
	// example:
	//
	// 3541f1af-87cc-45d1-a28e-94ec5633b931
	OperationId *string `json:"operationId,omitempty" xml:"operationId,omitempty"`
	// The publish stage.
	//
	// example:
	//
	// VALIDATE_ORIGIN
	Stage *string `json:"stage,omitempty" xml:"stage,omitempty"`
	// The operation status.
	//
	// example:
	//
	// RUNNING
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The operation type.
	//
	// example:
	//
	// PUBLISH
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The operation update time.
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
	// The diagnostic error code.
	//
	// example:
	//
	// PROBE_TIMEOUT
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The diagnostic message.
	//
	// example:
	//
	// The probe deadline was exceeded.
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// Specifies whether the operation is retryable.
	Retryable *bool `json:"retryable,omitempty" xml:"retryable,omitempty"`
	// The source of the error.
	//
	// example:
	//
	// UNKNOWN
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
	// The stage of the error.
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
	// The latest origin probe summary.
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
	// The actual protocol combination.
	ActualConfiguration *ListMcpsResponseBodyItemsOriginProbeLastResultActualConfiguration `json:"actualConfiguration,omitempty" xml:"actualConfiguration,omitempty" type:"Struct"`
	// The probe error.
	Error *ListMcpsResponseBodyItemsOriginProbeLastResultError `json:"error,omitempty" xml:"error,omitempty" type:"Struct"`
	// The time of the probe.
	//
	// example:
	//
	// 2026-11-19T08:30:00Z
	ProbedAt *string `json:"probedAt,omitempty" xml:"probedAt,omitempty"`
	// The stage of the probe.
	//
	// example:
	//
	// COMPLETE
	Stage *string `json:"stage,omitempty" xml:"stage,omitempty"`
	// The result of the probe.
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
	// The actual backend MCP protocol strategy.
	//
	// example:
	//
	// modern
	BackendMcpProtocol *string `json:"backendMcpProtocol,omitempty" xml:"backendMcpProtocol,omitempty"`
	// The actual MCP transport.
	//
	// example:
	//
	// StreamableHTTP
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
	// The actual MCP protocol version.
	//
	// example:
	//
	// 2025-03-26
	ProtocolVersion *string `json:"protocolVersion,omitempty" xml:"protocolVersion,omitempty"`
	// The actual session mode.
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
	// The diagnostic error code.
	//
	// example:
	//
	// PROBE_TIMEOUT
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The diagnostic message.
	//
	// example:
	//
	// The probe deadline was exceeded.
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// Specifies whether the operation is retryable.
	Retryable *bool `json:"retryable,omitempty" xml:"retryable,omitempty"`
	// The source of the error.
	//
	// example:
	//
	// UNKNOWN
	Source *string `json:"source,omitempty" xml:"source,omitempty"`
	// The stage of the error.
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
	// The source MCPs selected by the virtual MCP.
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
	// The source MCP ID in the current workspace. This parameter is required for a virtual MCP.
	//
	// example:
	//
	// mcp-server-source-1
	McpServerId *string `json:"mcpServerId,omitempty" xml:"mcpServerId,omitempty"`
	// The manually selected tools. This parameter is required for a virtual MCP. You must select at least one tool per source, and the total number of tools across all sources cannot exceed 100.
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
	// The expected SHA-256 definition digest returned by the ListMcpTools operation or the validation result. This parameter is required for a virtual MCP.
	//
	// example:
	//
	// e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855
	ExpectedDigest *string `json:"expectedDigest,omitempty" xml:"expectedDigest,omitempty"`
	// The name of the source tool. This parameter is required for a virtual MCP.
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
