// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetMcpResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetCode(v string) *GetMcpResponseBody
	GetCode() *string
	SetData(v *GetMcpResponseBodyData) *GetMcpResponseBody
	GetData() *GetMcpResponseBodyData
	SetHttpStatusCode(v int32) *GetMcpResponseBody
	GetHttpStatusCode() *int32
	SetMessage(v string) *GetMcpResponseBody
	GetMessage() *string
	SetRequestId(v string) *GetMcpResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *GetMcpResponseBody
	GetSuccess() *bool
}

type GetMcpResponseBody struct {
	// The business status code.
	//
	// example:
	//
	// Success
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The returned data.
	Data *GetMcpResponseBodyData `json:"data,omitempty" xml:"data,omitempty" type:"Struct"`
	// The HTTP status code.
	//
	// example:
	//
	// 200
	HttpStatusCode *int32 `json:"httpStatusCode,omitempty" xml:"httpStatusCode,omitempty"`
	// The response message.
	//
	// example:
	//
	// Request processed successfully
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// The request ID.
	//
	// example:
	//
	// A1B2C3D4-E5F6-47A8-90AB-CDEF12345678
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the request was successful.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
}

func (s GetMcpResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBody) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBody) GetCode() *string {
	return s.Code
}

func (s *GetMcpResponseBody) GetData() *GetMcpResponseBodyData {
	return s.Data
}

func (s *GetMcpResponseBody) GetHttpStatusCode() *int32 {
	return s.HttpStatusCode
}

func (s *GetMcpResponseBody) GetMessage() *string {
	return s.Message
}

func (s *GetMcpResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetMcpResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *GetMcpResponseBody) SetCode(v string) *GetMcpResponseBody {
	s.Code = &v
	return s
}

func (s *GetMcpResponseBody) SetData(v *GetMcpResponseBodyData) *GetMcpResponseBody {
	s.Data = v
	return s
}

func (s *GetMcpResponseBody) SetHttpStatusCode(v int32) *GetMcpResponseBody {
	s.HttpStatusCode = &v
	return s
}

func (s *GetMcpResponseBody) SetMessage(v string) *GetMcpResponseBody {
	s.Message = &v
	return s
}

func (s *GetMcpResponseBody) SetRequestId(v string) *GetMcpResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetMcpResponseBody) SetSuccess(v bool) *GetMcpResponseBody {
	s.Success = &v
	return s
}

func (s *GetMcpResponseBody) Validate() error {
	if s.Data != nil {
		if err := s.Data.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetMcpResponseBodyData struct {
	// The list of MCP service addresses.
	Addresses []*string `json:"addresses,omitempty" xml:"addresses,omitempty" type:"Repeated"`
	// The applied revision number.
	//
	// example:
	//
	// 1
	AppliedRevision *int64 `json:"appliedRevision,omitempty" xml:"appliedRevision,omitempty"`
	// The applied sources and tool selection.
	AppliedVirtualConfig *GetMcpResponseBodyDataAppliedVirtualConfig `json:"appliedVirtualConfig,omitempty" xml:"appliedVirtualConfig,omitempty" type:"Struct"`
	// The backend authentication configuration. enabled specifies whether the configuration is enabled. directProxy specifies the custom authentication header for the direct proxy. httpToMcp specifies the list of OpenAPI credentials for HTTP_TO_MCP.
	Auth *GetMcpResponseBodyDataAuth `json:"auth,omitempty" xml:"auth,omitempty" type:"Struct"`
	// The saved legacy or modern backend policy, which is separate from the transport indicated by the protocol and does not indicate verification. This field is not saved for newly created CODE_PACKAGE. For historical CODE_PACKAGE, the existing value does not control Function Compute session affinity or gateway protocol. For the actual protocol, refer to OriginProbe.LastResult.ActualConfiguration.BackendMcpProtocol. This field returns null for historically unspecified values and HTTP_TO_MCP.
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
	DeploymentConfig *GetMcpResponseBodyDataDeploymentConfig `json:"deploymentConfig,omitempty" xml:"deploymentConfig,omitempty" type:"Struct"`
	// The description.
	//
	// example:
	//
	// A sample description used to illustrate the purpose of the resource
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The MCP endpoint that can be called by users or agents. It is empty before deployment is completed.
	//
	// example:
	//
	// https://example.com/mcp
	Endpoint *string `json:"endpoint,omitempty" xml:"endpoint,omitempty"`
	// The name of the Function Compute function corresponding to the CODE_PACKAGE MCP. This field is empty before the deployment is complete, and is also empty for other types.
	//
	// example:
	//
	// agentcore-mcp-example
	FunctionName *string `json:"functionName,omitempty" xml:"functionName,omitempty"`
	// The validation progress, end time, failure cause, and tool details for the current target assembly. For batch submissions, the items field contains only the results for the current MCP. After a new assembly is saved, the old validation details are no longer returned.
	LastValidation *GetMcpResponseBodyDataLastValidation `json:"lastValidation,omitempty" xml:"lastValidation,omitempty" type:"Struct"`
	// The ID of the last tool validation for the current target assembly.
	//
	// example:
	//
	// val-1234567890
	LastValidationId *string `json:"lastValidationId,omitempty" xml:"lastValidationId,omitempty"`
	// The MCP source marketplace template.
	MarketSource *GetMcpResponseBodyDataMarketSource `json:"marketSource,omitempty" xml:"marketSource,omitempty" type:"Struct"`
	// The server-side configuration of the MCP.
	//
	// example:
	//
	// {"type":"object"}
	McpServerConfig *string `json:"mcpServerConfig,omitempty" xml:"mcpServerConfig,omitempty"`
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
	Operation *GetMcpResponseBodyDataOperation `json:"operation,omitempty" xml:"operation,omitempty" type:"Struct"`
	// The ID of the most recent virtual MCP publishing task. You can use this ID to query and locate the results of the asynchronous publishing task.
	//
	// example:
	//
	// task-1234567890
	OperationTaskId *string `json:"operationTaskId,omitempty" xml:"operationTaskId,omitempty"`
	// Returns the minimal origin verification summary of the most recent task only for code deployment. It is empty for direct connection and HTTP to MCP. Queries do not trigger probing.
	OriginProbe *GetMcpResponseBodyDataOriginProbe `json:"originProbe,omitempty" xml:"originProbe,omitempty" type:"Struct"`
	// The optional saved metadata for the origin MCP protocol date display, in YYYY-MM-DD format. It can be specified during creation and modified during updates. If omitted during an update, the current value is retained. This field only saves and displays information. It is not a software version, does not restrict the external gateway protocol, does not control backend requests, and does not indicate that real-time verification has passed. It returns null if omitted during creation and not updated, if historically missing, or for HTTP_TO_MCP. There is no default value.
	//
	// example:
	//
	// 2025-03-26
	OriginProtocolVersion *string `json:"originProtocolVersion,omitempty" xml:"originProtocolVersion,omitempty"`
	// PUBLIC indicates public access. CONTROLLED indicates that access is controlled based on permission rules.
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
	// Read-only. Records the image URI and digest retrieved from Function Compute (FC) for the active deployment. The deployment still uses the tag specified in deploymentConfig.containerConfiguration.image. This field is not used as an input parameter for deployment. It is empty if the deployment is not yet active or the image digest has not been obtained.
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
	// The security reason code for the virtual MCP publishing failure.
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
	// The template schema for the bound version of the usage MCP. This field is not returned for regular MCPs.
	Template *GetMcpResponseBodyDataTemplate `json:"template,omitempty" xml:"template,omitempty" type:"Struct"`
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
	// The last update time of the MCP, in ISO 8601 UTC format.
	//
	// example:
	//
	// 2026-08-23T01:00:00Z
	UpdatedAt *string `json:"updatedAt,omitempty" xml:"updatedAt,omitempty"`
	// The access address of the MCP service.
	//
	// example:
	//
	// https://example.com/artifacts/example.zip
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
	// Specifies whether the MCP is still subject to the usage constraints of the official template.
	UsageActive *bool `json:"usageActive,omitempty" xml:"usageActive,omitempty"`
	// The target sources and tool selection.
	VirtualConfig *GetMcpResponseBodyDataVirtualConfig `json:"virtualConfig,omitempty" xml:"virtualConfig,omitempty" type:"Struct"`
}

func (s GetMcpResponseBodyData) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyData) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyData) GetAddresses() []*string {
	return s.Addresses
}

func (s *GetMcpResponseBodyData) GetAppliedRevision() *int64 {
	return s.AppliedRevision
}

func (s *GetMcpResponseBodyData) GetAppliedVirtualConfig() *GetMcpResponseBodyDataAppliedVirtualConfig {
	return s.AppliedVirtualConfig
}

func (s *GetMcpResponseBodyData) GetAuth() *GetMcpResponseBodyDataAuth {
	return s.Auth
}

func (s *GetMcpResponseBodyData) GetBackendMcpProtocol() *string {
	return s.BackendMcpProtocol
}

func (s *GetMcpResponseBodyData) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *GetMcpResponseBodyData) GetCustomTags() []*string {
	return s.CustomTags
}

func (s *GetMcpResponseBodyData) GetDeploymentConfig() *GetMcpResponseBodyDataDeploymentConfig {
	return s.DeploymentConfig
}

func (s *GetMcpResponseBodyData) GetDescription() *string {
	return s.Description
}

func (s *GetMcpResponseBodyData) GetEndpoint() *string {
	return s.Endpoint
}

func (s *GetMcpResponseBodyData) GetFunctionName() *string {
	return s.FunctionName
}

func (s *GetMcpResponseBodyData) GetLastValidation() *GetMcpResponseBodyDataLastValidation {
	return s.LastValidation
}

func (s *GetMcpResponseBodyData) GetLastValidationId() *string {
	return s.LastValidationId
}

func (s *GetMcpResponseBodyData) GetMarketSource() *GetMcpResponseBodyDataMarketSource {
	return s.MarketSource
}

func (s *GetMcpResponseBodyData) GetMcpServerConfig() *string {
	return s.McpServerConfig
}

func (s *GetMcpResponseBodyData) GetMcpServerId() *string {
	return s.McpServerId
}

func (s *GetMcpResponseBodyData) GetName() *string {
	return s.Name
}

func (s *GetMcpResponseBodyData) GetOfficialTag() *string {
	return s.OfficialTag
}

func (s *GetMcpResponseBodyData) GetOperation() *GetMcpResponseBodyDataOperation {
	return s.Operation
}

func (s *GetMcpResponseBodyData) GetOperationTaskId() *string {
	return s.OperationTaskId
}

func (s *GetMcpResponseBodyData) GetOriginProbe() *GetMcpResponseBodyDataOriginProbe {
	return s.OriginProbe
}

func (s *GetMcpResponseBodyData) GetOriginProtocolVersion() *string {
	return s.OriginProtocolVersion
}

func (s *GetMcpResponseBodyData) GetPermissionMode() *string {
	return s.PermissionMode
}

func (s *GetMcpResponseBodyData) GetProtocol() *string {
	return s.Protocol
}

func (s *GetMcpResponseBodyData) GetResolvedImageUri() *string {
	return s.ResolvedImageUri
}

func (s *GetMcpResponseBodyData) GetRevision() *int64 {
	return s.Revision
}

func (s *GetMcpResponseBodyData) GetSourceCount() *int32 {
	return s.SourceCount
}

func (s *GetMcpResponseBodyData) GetStatus() *string {
	return s.Status
}

func (s *GetMcpResponseBodyData) GetStatusReason() *string {
	return s.StatusReason
}

func (s *GetMcpResponseBodyData) GetStatusReasonCode() *string {
	return s.StatusReasonCode
}

func (s *GetMcpResponseBodyData) GetSwaggerConfig() *string {
	return s.SwaggerConfig
}

func (s *GetMcpResponseBodyData) GetTemplate() *GetMcpResponseBodyDataTemplate {
	return s.Template
}

func (s *GetMcpResponseBodyData) GetToolCount() *int32 {
	return s.ToolCount
}

func (s *GetMcpResponseBodyData) GetType() *string {
	return s.Type
}

func (s *GetMcpResponseBodyData) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *GetMcpResponseBodyData) GetUrl() *string {
	return s.Url
}

func (s *GetMcpResponseBodyData) GetUsageActive() *bool {
	return s.UsageActive
}

func (s *GetMcpResponseBodyData) GetVirtualConfig() *GetMcpResponseBodyDataVirtualConfig {
	return s.VirtualConfig
}

func (s *GetMcpResponseBodyData) SetAddresses(v []*string) *GetMcpResponseBodyData {
	s.Addresses = v
	return s
}

func (s *GetMcpResponseBodyData) SetAppliedRevision(v int64) *GetMcpResponseBodyData {
	s.AppliedRevision = &v
	return s
}

func (s *GetMcpResponseBodyData) SetAppliedVirtualConfig(v *GetMcpResponseBodyDataAppliedVirtualConfig) *GetMcpResponseBodyData {
	s.AppliedVirtualConfig = v
	return s
}

func (s *GetMcpResponseBodyData) SetAuth(v *GetMcpResponseBodyDataAuth) *GetMcpResponseBodyData {
	s.Auth = v
	return s
}

func (s *GetMcpResponseBodyData) SetBackendMcpProtocol(v string) *GetMcpResponseBodyData {
	s.BackendMcpProtocol = &v
	return s
}

func (s *GetMcpResponseBodyData) SetCreatedAt(v string) *GetMcpResponseBodyData {
	s.CreatedAt = &v
	return s
}

func (s *GetMcpResponseBodyData) SetCustomTags(v []*string) *GetMcpResponseBodyData {
	s.CustomTags = v
	return s
}

func (s *GetMcpResponseBodyData) SetDeploymentConfig(v *GetMcpResponseBodyDataDeploymentConfig) *GetMcpResponseBodyData {
	s.DeploymentConfig = v
	return s
}

func (s *GetMcpResponseBodyData) SetDescription(v string) *GetMcpResponseBodyData {
	s.Description = &v
	return s
}

func (s *GetMcpResponseBodyData) SetEndpoint(v string) *GetMcpResponseBodyData {
	s.Endpoint = &v
	return s
}

func (s *GetMcpResponseBodyData) SetFunctionName(v string) *GetMcpResponseBodyData {
	s.FunctionName = &v
	return s
}

func (s *GetMcpResponseBodyData) SetLastValidation(v *GetMcpResponseBodyDataLastValidation) *GetMcpResponseBodyData {
	s.LastValidation = v
	return s
}

func (s *GetMcpResponseBodyData) SetLastValidationId(v string) *GetMcpResponseBodyData {
	s.LastValidationId = &v
	return s
}

func (s *GetMcpResponseBodyData) SetMarketSource(v *GetMcpResponseBodyDataMarketSource) *GetMcpResponseBodyData {
	s.MarketSource = v
	return s
}

func (s *GetMcpResponseBodyData) SetMcpServerConfig(v string) *GetMcpResponseBodyData {
	s.McpServerConfig = &v
	return s
}

func (s *GetMcpResponseBodyData) SetMcpServerId(v string) *GetMcpResponseBodyData {
	s.McpServerId = &v
	return s
}

func (s *GetMcpResponseBodyData) SetName(v string) *GetMcpResponseBodyData {
	s.Name = &v
	return s
}

func (s *GetMcpResponseBodyData) SetOfficialTag(v string) *GetMcpResponseBodyData {
	s.OfficialTag = &v
	return s
}

func (s *GetMcpResponseBodyData) SetOperation(v *GetMcpResponseBodyDataOperation) *GetMcpResponseBodyData {
	s.Operation = v
	return s
}

func (s *GetMcpResponseBodyData) SetOperationTaskId(v string) *GetMcpResponseBodyData {
	s.OperationTaskId = &v
	return s
}

func (s *GetMcpResponseBodyData) SetOriginProbe(v *GetMcpResponseBodyDataOriginProbe) *GetMcpResponseBodyData {
	s.OriginProbe = v
	return s
}

func (s *GetMcpResponseBodyData) SetOriginProtocolVersion(v string) *GetMcpResponseBodyData {
	s.OriginProtocolVersion = &v
	return s
}

func (s *GetMcpResponseBodyData) SetPermissionMode(v string) *GetMcpResponseBodyData {
	s.PermissionMode = &v
	return s
}

func (s *GetMcpResponseBodyData) SetProtocol(v string) *GetMcpResponseBodyData {
	s.Protocol = &v
	return s
}

func (s *GetMcpResponseBodyData) SetResolvedImageUri(v string) *GetMcpResponseBodyData {
	s.ResolvedImageUri = &v
	return s
}

func (s *GetMcpResponseBodyData) SetRevision(v int64) *GetMcpResponseBodyData {
	s.Revision = &v
	return s
}

func (s *GetMcpResponseBodyData) SetSourceCount(v int32) *GetMcpResponseBodyData {
	s.SourceCount = &v
	return s
}

func (s *GetMcpResponseBodyData) SetStatus(v string) *GetMcpResponseBodyData {
	s.Status = &v
	return s
}

func (s *GetMcpResponseBodyData) SetStatusReason(v string) *GetMcpResponseBodyData {
	s.StatusReason = &v
	return s
}

func (s *GetMcpResponseBodyData) SetStatusReasonCode(v string) *GetMcpResponseBodyData {
	s.StatusReasonCode = &v
	return s
}

func (s *GetMcpResponseBodyData) SetSwaggerConfig(v string) *GetMcpResponseBodyData {
	s.SwaggerConfig = &v
	return s
}

func (s *GetMcpResponseBodyData) SetTemplate(v *GetMcpResponseBodyDataTemplate) *GetMcpResponseBodyData {
	s.Template = v
	return s
}

func (s *GetMcpResponseBodyData) SetToolCount(v int32) *GetMcpResponseBodyData {
	s.ToolCount = &v
	return s
}

func (s *GetMcpResponseBodyData) SetType(v string) *GetMcpResponseBodyData {
	s.Type = &v
	return s
}

func (s *GetMcpResponseBodyData) SetUpdatedAt(v string) *GetMcpResponseBodyData {
	s.UpdatedAt = &v
	return s
}

func (s *GetMcpResponseBodyData) SetUrl(v string) *GetMcpResponseBodyData {
	s.Url = &v
	return s
}

func (s *GetMcpResponseBodyData) SetUsageActive(v bool) *GetMcpResponseBodyData {
	s.UsageActive = &v
	return s
}

func (s *GetMcpResponseBodyData) SetVirtualConfig(v *GetMcpResponseBodyDataVirtualConfig) *GetMcpResponseBodyData {
	s.VirtualConfig = v
	return s
}

func (s *GetMcpResponseBodyData) Validate() error {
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
	if s.LastValidation != nil {
		if err := s.LastValidation.Validate(); err != nil {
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
	if s.Template != nil {
		if err := s.Template.Validate(); err != nil {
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

type GetMcpResponseBodyDataAppliedVirtualConfig struct {
	// Required for virtual MCPs. Specify 1 to 10 different source MCPs.
	Sources []*GetMcpResponseBodyDataAppliedVirtualConfigSources `json:"sources,omitempty" xml:"sources,omitempty" type:"Repeated"`
}

func (s GetMcpResponseBodyDataAppliedVirtualConfig) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataAppliedVirtualConfig) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataAppliedVirtualConfig) GetSources() []*GetMcpResponseBodyDataAppliedVirtualConfigSources {
	return s.Sources
}

func (s *GetMcpResponseBodyDataAppliedVirtualConfig) SetSources(v []*GetMcpResponseBodyDataAppliedVirtualConfigSources) *GetMcpResponseBodyDataAppliedVirtualConfig {
	s.Sources = v
	return s
}

func (s *GetMcpResponseBodyDataAppliedVirtualConfig) Validate() error {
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

type GetMcpResponseBodyDataAppliedVirtualConfigSources struct {
	// Required for virtual MCPs. The ID of the source MCP in the current workspace.
	//
	// example:
	//
	// mcp-server-source-1
	McpServerId *string `json:"mcpServerId,omitempty" xml:"mcpServerId,omitempty"`
	// Required for virtual MCPs. The manually selected tools. Specify at least one tool for each source, up to 100 tools across all sources.
	Tools []*GetMcpResponseBodyDataAppliedVirtualConfigSourcesTools `json:"tools,omitempty" xml:"tools,omitempty" type:"Repeated"`
}

func (s GetMcpResponseBodyDataAppliedVirtualConfigSources) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataAppliedVirtualConfigSources) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataAppliedVirtualConfigSources) GetMcpServerId() *string {
	return s.McpServerId
}

func (s *GetMcpResponseBodyDataAppliedVirtualConfigSources) GetTools() []*GetMcpResponseBodyDataAppliedVirtualConfigSourcesTools {
	return s.Tools
}

func (s *GetMcpResponseBodyDataAppliedVirtualConfigSources) SetMcpServerId(v string) *GetMcpResponseBodyDataAppliedVirtualConfigSources {
	s.McpServerId = &v
	return s
}

func (s *GetMcpResponseBodyDataAppliedVirtualConfigSources) SetTools(v []*GetMcpResponseBodyDataAppliedVirtualConfigSourcesTools) *GetMcpResponseBodyDataAppliedVirtualConfigSources {
	s.Tools = v
	return s
}

func (s *GetMcpResponseBodyDataAppliedVirtualConfigSources) Validate() error {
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

type GetMcpResponseBodyDataAppliedVirtualConfigSourcesTools struct {
	// Required for virtual MCPs. The definition digest obtained from the ListMcpTools operation or the validation result of the source MCP. The client passes this value back as is without calculating it. This value is used only to manually update the validation baseline and does not freeze the runtime schema.
	//
	// example:
	//
	// e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855
	ExpectedDigest *string `json:"expectedDigest,omitempty" xml:"expectedDigest,omitempty"`
	// Required for virtual MCPs. The name of the source tool.
	//
	// example:
	//
	// get-current-time
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s GetMcpResponseBodyDataAppliedVirtualConfigSourcesTools) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataAppliedVirtualConfigSourcesTools) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataAppliedVirtualConfigSourcesTools) GetExpectedDigest() *string {
	return s.ExpectedDigest
}

func (s *GetMcpResponseBodyDataAppliedVirtualConfigSourcesTools) GetName() *string {
	return s.Name
}

func (s *GetMcpResponseBodyDataAppliedVirtualConfigSourcesTools) SetExpectedDigest(v string) *GetMcpResponseBodyDataAppliedVirtualConfigSourcesTools {
	s.ExpectedDigest = &v
	return s
}

func (s *GetMcpResponseBodyDataAppliedVirtualConfigSourcesTools) SetName(v string) *GetMcpResponseBodyDataAppliedVirtualConfigSourcesTools {
	s.Name = &v
	return s
}

func (s *GetMcpResponseBodyDataAppliedVirtualConfigSourcesTools) Validate() error {
	return dara.Validate(s)
}

type GetMcpResponseBodyDataAuth struct {
	// The caller API key authentication configuration for the code-deployed MCP.
	CodePackage *GetMcpResponseBodyDataAuthCodePackage `json:"codePackage,omitempty" xml:"codePackage,omitempty" type:"Struct"`
	// The authentication configuration for the direct proxy.
	DirectProxy *GetMcpResponseBodyDataAuthDirectProxy `json:"directProxy,omitempty" xml:"directProxy,omitempty" type:"Struct"`
	// Specifies whether the configuration is enabled.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The list of authentication configurations for HTTP_TO_MCP.
	HttpToMcp []*GetMcpResponseBodyDataAuthHttpToMcp `json:"httpToMcp,omitempty" xml:"httpToMcp,omitempty" type:"Repeated"`
}

func (s GetMcpResponseBodyDataAuth) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataAuth) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataAuth) GetCodePackage() *GetMcpResponseBodyDataAuthCodePackage {
	return s.CodePackage
}

func (s *GetMcpResponseBodyDataAuth) GetDirectProxy() *GetMcpResponseBodyDataAuthDirectProxy {
	return s.DirectProxy
}

func (s *GetMcpResponseBodyDataAuth) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetMcpResponseBodyDataAuth) GetHttpToMcp() []*GetMcpResponseBodyDataAuthHttpToMcp {
	return s.HttpToMcp
}

func (s *GetMcpResponseBodyDataAuth) SetCodePackage(v *GetMcpResponseBodyDataAuthCodePackage) *GetMcpResponseBodyDataAuth {
	s.CodePackage = v
	return s
}

func (s *GetMcpResponseBodyDataAuth) SetDirectProxy(v *GetMcpResponseBodyDataAuthDirectProxy) *GetMcpResponseBodyDataAuth {
	s.DirectProxy = v
	return s
}

func (s *GetMcpResponseBodyDataAuth) SetEnabled(v bool) *GetMcpResponseBodyDataAuth {
	s.Enabled = &v
	return s
}

func (s *GetMcpResponseBodyDataAuth) SetHttpToMcp(v []*GetMcpResponseBodyDataAuthHttpToMcp) *GetMcpResponseBodyDataAuth {
	s.HttpToMcp = v
	return s
}

func (s *GetMcpResponseBodyDataAuth) Validate() error {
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

type GetMcpResponseBodyDataAuthCodePackage struct {
	// The API key used to verify MCP callers.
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

func (s GetMcpResponseBodyDataAuthCodePackage) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataAuthCodePackage) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataAuthCodePackage) GetApiKey() *string {
	return s.ApiKey
}

func (s *GetMcpResponseBodyDataAuthCodePackage) GetHeaderName() *string {
	return s.HeaderName
}

func (s *GetMcpResponseBodyDataAuthCodePackage) SetApiKey(v string) *GetMcpResponseBodyDataAuthCodePackage {
	s.ApiKey = &v
	return s
}

func (s *GetMcpResponseBodyDataAuthCodePackage) SetHeaderName(v string) *GetMcpResponseBodyDataAuthCodePackage {
	s.HeaderName = &v
	return s
}

func (s *GetMcpResponseBodyDataAuthCodePackage) Validate() error {
	return dara.Validate(s)
}

type GetMcpResponseBodyDataAuthDirectProxy struct {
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

func (s GetMcpResponseBodyDataAuthDirectProxy) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataAuthDirectProxy) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataAuthDirectProxy) GetName() *string {
	return s.Name
}

func (s *GetMcpResponseBodyDataAuthDirectProxy) GetValue() *string {
	return s.Value
}

func (s *GetMcpResponseBodyDataAuthDirectProxy) SetName(v string) *GetMcpResponseBodyDataAuthDirectProxy {
	s.Name = &v
	return s
}

func (s *GetMcpResponseBodyDataAuthDirectProxy) SetValue(v string) *GetMcpResponseBodyDataAuthDirectProxy {
	s.Value = &v
	return s
}

func (s *GetMcpResponseBodyDataAuthDirectProxy) Validate() error {
	return dara.Validate(s)
}

type GetMcpResponseBodyDataAuthHttpToMcp struct {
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

func (s GetMcpResponseBodyDataAuthHttpToMcp) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataAuthHttpToMcp) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataAuthHttpToMcp) GetCredential() *string {
	return s.Credential
}

func (s *GetMcpResponseBodyDataAuthHttpToMcp) GetId() *string {
	return s.Id
}

func (s *GetMcpResponseBodyDataAuthHttpToMcp) GetName() *string {
	return s.Name
}

func (s *GetMcpResponseBodyDataAuthHttpToMcp) GetPosition() *string {
	return s.Position
}

func (s *GetMcpResponseBodyDataAuthHttpToMcp) GetType() *string {
	return s.Type
}

func (s *GetMcpResponseBodyDataAuthHttpToMcp) SetCredential(v string) *GetMcpResponseBodyDataAuthHttpToMcp {
	s.Credential = &v
	return s
}

func (s *GetMcpResponseBodyDataAuthHttpToMcp) SetId(v string) *GetMcpResponseBodyDataAuthHttpToMcp {
	s.Id = &v
	return s
}

func (s *GetMcpResponseBodyDataAuthHttpToMcp) SetName(v string) *GetMcpResponseBodyDataAuthHttpToMcp {
	s.Name = &v
	return s
}

func (s *GetMcpResponseBodyDataAuthHttpToMcp) SetPosition(v string) *GetMcpResponseBodyDataAuthHttpToMcp {
	s.Position = &v
	return s
}

func (s *GetMcpResponseBodyDataAuthHttpToMcp) SetType(v string) *GetMcpResponseBodyDataAuthHttpToMcp {
	s.Type = &v
	return s
}

func (s *GetMcpResponseBodyDataAuthHttpToMcp) Validate() error {
	return dara.Validate(s)
}

type GetMcpResponseBodyDataDeploymentConfig struct {
	// Deprecated
	//
	// The MCP entry access control.
	AccessControl *GetMcpResponseBodyDataDeploymentConfigAccessControl `json:"accessControl,omitempty" xml:"accessControl,omitempty" type:"Struct"`
	// The Agent identity configuration.
	AgentIdentityConfiguration *GetMcpResponseBodyDataDeploymentConfigAgentIdentityConfiguration `json:"agentIdentityConfiguration,omitempty" xml:"agentIdentityConfiguration,omitempty" type:"Struct"`
	// The artifact type. Code indicates a ZIP code package, and Container indicates a custom container.
	//
	// example:
	//
	// Code
	ArtifactType *string `json:"artifactType,omitempty" xml:"artifactType,omitempty"`
	// The code package configuration.
	CodeConfiguration *GetMcpResponseBodyDataDeploymentConfigCodeConfiguration `json:"codeConfiguration,omitempty" xml:"codeConfiguration,omitempty" type:"Struct"`
	// The custom container configuration.
	ContainerConfiguration *GetMcpResponseBodyDataDeploymentConfigContainerConfiguration `json:"containerConfiguration,omitempty" xml:"containerConfiguration,omitempty" type:"Struct"`
	// The hook configuration.
	HookConfiguration *GetMcpResponseBodyDataDeploymentConfigHookConfiguration `json:"hookConfiguration,omitempty" xml:"hookConfiguration,omitempty" type:"Struct"`
	// The log configuration.
	LogConfiguration *GetMcpResponseBodyDataDeploymentConfigLogConfiguration `json:"logConfiguration,omitempty" xml:"logConfiguration,omitempty" type:"Struct"`
	// The MCP session configuration.
	McpConfiguration *GetMcpResponseBodyDataDeploymentConfigMcpConfiguration `json:"mcpConfiguration,omitempty" xml:"mcpConfiguration,omitempty" type:"Struct"`
	// The NAS storage configuration.
	NasConfiguration *GetMcpResponseBodyDataDeploymentConfigNasConfiguration `json:"nasConfiguration,omitempty" xml:"nasConfiguration,omitempty" type:"Struct"`
	// The network configuration.
	NetworkConfiguration *GetMcpResponseBodyDataDeploymentConfigNetworkConfiguration `json:"networkConfiguration,omitempty" xml:"networkConfiguration,omitempty" type:"Struct"`
	// The OSS mount configuration.
	OssMountConfiguration *GetMcpResponseBodyDataDeploymentConfigOssMountConfiguration `json:"ossMountConfiguration,omitempty" xml:"ossMountConfiguration,omitempty" type:"Struct"`
	// The parameter transformation and result enhancement configuration.
	ParameterTransformConfiguration *GetMcpResponseBodyDataDeploymentConfigParameterTransformConfiguration `json:"parameterTransformConfiguration,omitempty" xml:"parameterTransformConfiguration,omitempty" type:"Struct"`
	// The MCP proxy configuration.
	ProxyConfiguration *GetMcpResponseBodyDataDeploymentConfigProxyConfiguration `json:"proxyConfiguration,omitempty" xml:"proxyConfiguration,omitempty" type:"Struct"`
	// The runtime and resource configuration.
	RuntimeConfiguration *GetMcpResponseBodyDataDeploymentConfigRuntimeConfiguration `json:"runtimeConfiguration,omitempty" xml:"runtimeConfiguration,omitempty" type:"Struct"`
}

func (s GetMcpResponseBodyDataDeploymentConfig) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataDeploymentConfig) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataDeploymentConfig) GetAccessControl() *GetMcpResponseBodyDataDeploymentConfigAccessControl {
	return s.AccessControl
}

func (s *GetMcpResponseBodyDataDeploymentConfig) GetAgentIdentityConfiguration() *GetMcpResponseBodyDataDeploymentConfigAgentIdentityConfiguration {
	return s.AgentIdentityConfiguration
}

func (s *GetMcpResponseBodyDataDeploymentConfig) GetArtifactType() *string {
	return s.ArtifactType
}

func (s *GetMcpResponseBodyDataDeploymentConfig) GetCodeConfiguration() *GetMcpResponseBodyDataDeploymentConfigCodeConfiguration {
	return s.CodeConfiguration
}

func (s *GetMcpResponseBodyDataDeploymentConfig) GetContainerConfiguration() *GetMcpResponseBodyDataDeploymentConfigContainerConfiguration {
	return s.ContainerConfiguration
}

func (s *GetMcpResponseBodyDataDeploymentConfig) GetHookConfiguration() *GetMcpResponseBodyDataDeploymentConfigHookConfiguration {
	return s.HookConfiguration
}

func (s *GetMcpResponseBodyDataDeploymentConfig) GetLogConfiguration() *GetMcpResponseBodyDataDeploymentConfigLogConfiguration {
	return s.LogConfiguration
}

func (s *GetMcpResponseBodyDataDeploymentConfig) GetMcpConfiguration() *GetMcpResponseBodyDataDeploymentConfigMcpConfiguration {
	return s.McpConfiguration
}

func (s *GetMcpResponseBodyDataDeploymentConfig) GetNasConfiguration() *GetMcpResponseBodyDataDeploymentConfigNasConfiguration {
	return s.NasConfiguration
}

func (s *GetMcpResponseBodyDataDeploymentConfig) GetNetworkConfiguration() *GetMcpResponseBodyDataDeploymentConfigNetworkConfiguration {
	return s.NetworkConfiguration
}

func (s *GetMcpResponseBodyDataDeploymentConfig) GetOssMountConfiguration() *GetMcpResponseBodyDataDeploymentConfigOssMountConfiguration {
	return s.OssMountConfiguration
}

func (s *GetMcpResponseBodyDataDeploymentConfig) GetParameterTransformConfiguration() *GetMcpResponseBodyDataDeploymentConfigParameterTransformConfiguration {
	return s.ParameterTransformConfiguration
}

func (s *GetMcpResponseBodyDataDeploymentConfig) GetProxyConfiguration() *GetMcpResponseBodyDataDeploymentConfigProxyConfiguration {
	return s.ProxyConfiguration
}

func (s *GetMcpResponseBodyDataDeploymentConfig) GetRuntimeConfiguration() *GetMcpResponseBodyDataDeploymentConfigRuntimeConfiguration {
	return s.RuntimeConfiguration
}

func (s *GetMcpResponseBodyDataDeploymentConfig) SetAccessControl(v *GetMcpResponseBodyDataDeploymentConfigAccessControl) *GetMcpResponseBodyDataDeploymentConfig {
	s.AccessControl = v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfig) SetAgentIdentityConfiguration(v *GetMcpResponseBodyDataDeploymentConfigAgentIdentityConfiguration) *GetMcpResponseBodyDataDeploymentConfig {
	s.AgentIdentityConfiguration = v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfig) SetArtifactType(v string) *GetMcpResponseBodyDataDeploymentConfig {
	s.ArtifactType = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfig) SetCodeConfiguration(v *GetMcpResponseBodyDataDeploymentConfigCodeConfiguration) *GetMcpResponseBodyDataDeploymentConfig {
	s.CodeConfiguration = v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfig) SetContainerConfiguration(v *GetMcpResponseBodyDataDeploymentConfigContainerConfiguration) *GetMcpResponseBodyDataDeploymentConfig {
	s.ContainerConfiguration = v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfig) SetHookConfiguration(v *GetMcpResponseBodyDataDeploymentConfigHookConfiguration) *GetMcpResponseBodyDataDeploymentConfig {
	s.HookConfiguration = v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfig) SetLogConfiguration(v *GetMcpResponseBodyDataDeploymentConfigLogConfiguration) *GetMcpResponseBodyDataDeploymentConfig {
	s.LogConfiguration = v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfig) SetMcpConfiguration(v *GetMcpResponseBodyDataDeploymentConfigMcpConfiguration) *GetMcpResponseBodyDataDeploymentConfig {
	s.McpConfiguration = v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfig) SetNasConfiguration(v *GetMcpResponseBodyDataDeploymentConfigNasConfiguration) *GetMcpResponseBodyDataDeploymentConfig {
	s.NasConfiguration = v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfig) SetNetworkConfiguration(v *GetMcpResponseBodyDataDeploymentConfigNetworkConfiguration) *GetMcpResponseBodyDataDeploymentConfig {
	s.NetworkConfiguration = v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfig) SetOssMountConfiguration(v *GetMcpResponseBodyDataDeploymentConfigOssMountConfiguration) *GetMcpResponseBodyDataDeploymentConfig {
	s.OssMountConfiguration = v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfig) SetParameterTransformConfiguration(v *GetMcpResponseBodyDataDeploymentConfigParameterTransformConfiguration) *GetMcpResponseBodyDataDeploymentConfig {
	s.ParameterTransformConfiguration = v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfig) SetProxyConfiguration(v *GetMcpResponseBodyDataDeploymentConfigProxyConfiguration) *GetMcpResponseBodyDataDeploymentConfig {
	s.ProxyConfiguration = v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfig) SetRuntimeConfiguration(v *GetMcpResponseBodyDataDeploymentConfigRuntimeConfiguration) *GetMcpResponseBodyDataDeploymentConfig {
	s.RuntimeConfiguration = v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfig) Validate() error {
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

type GetMcpResponseBodyDataDeploymentConfigAccessControl struct {
	// Deprecated
	//
	// The ID of the AgentCore credential referenced when mode is set to CREDENTIAL.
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

func (s GetMcpResponseBodyDataDeploymentConfigAccessControl) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataDeploymentConfigAccessControl) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataDeploymentConfigAccessControl) GetCredentialId() *string {
	return s.CredentialId
}

func (s *GetMcpResponseBodyDataDeploymentConfigAccessControl) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetMcpResponseBodyDataDeploymentConfigAccessControl) GetMode() *string {
	return s.Mode
}

func (s *GetMcpResponseBodyDataDeploymentConfigAccessControl) SetCredentialId(v string) *GetMcpResponseBodyDataDeploymentConfigAccessControl {
	s.CredentialId = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigAccessControl) SetEnabled(v bool) *GetMcpResponseBodyDataDeploymentConfigAccessControl {
	s.Enabled = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigAccessControl) SetMode(v string) *GetMcpResponseBodyDataDeploymentConfigAccessControl {
	s.Mode = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigAccessControl) Validate() error {
	return dara.Validate(s)
}

type GetMcpResponseBodyDataDeploymentConfigAgentIdentityConfiguration struct {
	// Specifies whether authorization is enabled.
	AuthorizationEnabled *bool `json:"authorizationEnabled,omitempty" xml:"authorizationEnabled,omitempty"`
	// The ARN of the credential provider.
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
	// Specifies whether Agent identity is enabled.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s GetMcpResponseBodyDataDeploymentConfigAgentIdentityConfiguration) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataDeploymentConfigAgentIdentityConfiguration) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataDeploymentConfigAgentIdentityConfiguration) GetAuthorizationEnabled() *bool {
	return s.AuthorizationEnabled
}

func (s *GetMcpResponseBodyDataDeploymentConfigAgentIdentityConfiguration) GetCredentialProviderArn() *string {
	return s.CredentialProviderArn
}

func (s *GetMcpResponseBodyDataDeploymentConfigAgentIdentityConfiguration) GetCredentialProviderType() *string {
	return s.CredentialProviderType
}

func (s *GetMcpResponseBodyDataDeploymentConfigAgentIdentityConfiguration) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetMcpResponseBodyDataDeploymentConfigAgentIdentityConfiguration) SetAuthorizationEnabled(v bool) *GetMcpResponseBodyDataDeploymentConfigAgentIdentityConfiguration {
	s.AuthorizationEnabled = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigAgentIdentityConfiguration) SetCredentialProviderArn(v string) *GetMcpResponseBodyDataDeploymentConfigAgentIdentityConfiguration {
	s.CredentialProviderArn = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigAgentIdentityConfiguration) SetCredentialProviderType(v string) *GetMcpResponseBodyDataDeploymentConfigAgentIdentityConfiguration {
	s.CredentialProviderType = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigAgentIdentityConfiguration) SetEnabled(v bool) *GetMcpResponseBodyDataDeploymentConfigAgentIdentityConfiguration {
	s.Enabled = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigAgentIdentityConfiguration) Validate() error {
	return dara.Validate(s)
}

type GetMcpResponseBodyDataDeploymentConfigCodeConfiguration struct {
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
	// The name of the OSS bucket that belongs to the current Alibaba Cloud account, is in the same region as the workspace, and starts with agentcore-. This prefix matches the default oss:GetObject authorization scope of AliyunServiceRoleForAgentCore. This parameter must be provided together with ossObjectName and is mutually exclusive with codePackageToken. Explicitly specifying this parameter during an update triggers a new deployment generation. The value is returned as-is in queries, and the platform does not store a copy.
	//
	// example:
	//
	// agentcore-my-bucket-hz
	OssBucketName *string `json:"ossBucketName,omitempty" xml:"ossBucketName,omitempty"`
	// The relative object key of the ZIP code package in the customer-owned OSS bucket in the same region. The key must end with .zip and cannot start with / or \. This parameter must be provided together with ossBucketName. Explicitly specifying this parameter during an update triggers a new deployment generation. The value is returned as-is in queries.
	//
	// example:
	//
	// mcp/releases/server-v1.zip
	OssObjectName *string `json:"ossObjectName,omitempty" xml:"ossObjectName,omitempty"`
}

func (s GetMcpResponseBodyDataDeploymentConfigCodeConfiguration) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataDeploymentConfigCodeConfiguration) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataDeploymentConfigCodeConfiguration) GetCodePackageToken() *string {
	return s.CodePackageToken
}

func (s *GetMcpResponseBodyDataDeploymentConfigCodeConfiguration) GetCommand() []*string {
	return s.Command
}

func (s *GetMcpResponseBodyDataDeploymentConfigCodeConfiguration) GetLanguage() *string {
	return s.Language
}

func (s *GetMcpResponseBodyDataDeploymentConfigCodeConfiguration) GetOssBucketName() *string {
	return s.OssBucketName
}

func (s *GetMcpResponseBodyDataDeploymentConfigCodeConfiguration) GetOssObjectName() *string {
	return s.OssObjectName
}

func (s *GetMcpResponseBodyDataDeploymentConfigCodeConfiguration) SetCodePackageToken(v string) *GetMcpResponseBodyDataDeploymentConfigCodeConfiguration {
	s.CodePackageToken = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigCodeConfiguration) SetCommand(v []*string) *GetMcpResponseBodyDataDeploymentConfigCodeConfiguration {
	s.Command = v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigCodeConfiguration) SetLanguage(v string) *GetMcpResponseBodyDataDeploymentConfigCodeConfiguration {
	s.Language = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigCodeConfiguration) SetOssBucketName(v string) *GetMcpResponseBodyDataDeploymentConfigCodeConfiguration {
	s.OssBucketName = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigCodeConfiguration) SetOssObjectName(v string) *GetMcpResponseBodyDataDeploymentConfigCodeConfiguration {
	s.OssObjectName = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigCodeConfiguration) Validate() error {
	return dara.Validate(s)
}

type GetMcpResponseBodyDataDeploymentConfigContainerConfiguration struct {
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
	// The container image URI.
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
	// The MCP runtime mode. Custom containers must currently expose the standard MCP themselves. Set the value to SELF_HOSTED.
	//
	// example:
	//
	// SELF_HOSTED
	McpRuntimeMode *string `json:"mcpRuntimeMode,omitempty" xml:"mcpRuntimeMode,omitempty"`
	// The custom image registry configuration. This configuration takes effect only when ImageRegistryType is set to CUSTOM. It is used to configure image pull authentication, TLS certificate verification, and the private network for image pulling.
	RegistryConfig *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfig `json:"registryConfig,omitempty" xml:"registryConfig,omitempty" type:"Struct"`
	// The container source type. Currently fixed to CONTAINER_IMAGE.
	//
	// example:
	//
	// CONTAINER_IMAGE
	SourceType *string `json:"sourceType,omitempty" xml:"sourceType,omitempty"`
}

func (s GetMcpResponseBodyDataDeploymentConfigContainerConfiguration) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataDeploymentConfigContainerConfiguration) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfiguration) GetAcrInstanceId() *string {
	return s.AcrInstanceId
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfiguration) GetCommand() []*string {
	return s.Command
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfiguration) GetEntrypoint() []*string {
	return s.Entrypoint
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfiguration) GetImage() *string {
	return s.Image
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfiguration) GetImageRegistryType() *string {
	return s.ImageRegistryType
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfiguration) GetMcpRuntimeMode() *string {
	return s.McpRuntimeMode
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfiguration) GetRegistryConfig() *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfig {
	return s.RegistryConfig
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfiguration) GetSourceType() *string {
	return s.SourceType
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfiguration) SetAcrInstanceId(v string) *GetMcpResponseBodyDataDeploymentConfigContainerConfiguration {
	s.AcrInstanceId = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfiguration) SetCommand(v []*string) *GetMcpResponseBodyDataDeploymentConfigContainerConfiguration {
	s.Command = v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfiguration) SetEntrypoint(v []*string) *GetMcpResponseBodyDataDeploymentConfigContainerConfiguration {
	s.Entrypoint = v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfiguration) SetImage(v string) *GetMcpResponseBodyDataDeploymentConfigContainerConfiguration {
	s.Image = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfiguration) SetImageRegistryType(v string) *GetMcpResponseBodyDataDeploymentConfigContainerConfiguration {
	s.ImageRegistryType = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfiguration) SetMcpRuntimeMode(v string) *GetMcpResponseBodyDataDeploymentConfigContainerConfiguration {
	s.McpRuntimeMode = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfiguration) SetRegistryConfig(v *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfig) *GetMcpResponseBodyDataDeploymentConfigContainerConfiguration {
	s.RegistryConfig = v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfiguration) SetSourceType(v string) *GetMcpResponseBodyDataDeploymentConfigContainerConfiguration {
	s.SourceType = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfiguration) Validate() error {
	if s.RegistryConfig != nil {
		if err := s.RegistryConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfig struct {
	// The image registry authentication configuration. Specify this field when the image registry requires username and password authentication.
	AuthConfig *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigAuthConfig `json:"authConfig,omitempty" xml:"authConfig,omitempty" type:"Struct"`
	// The TLS certificate verification configuration for the image registry.
	CertConfig *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigCertConfig `json:"certConfig,omitempty" xml:"certConfig,omitempty" type:"Struct"`
	// The network configuration for image pulling. Specify this field only when the image registry is accessible only within a VPC. Function Compute (FC) pulls images through this network.
	NetworkConfig *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig `json:"networkConfig,omitempty" xml:"networkConfig,omitempty" type:"Struct"`
}

func (s GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfig) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfig) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfig) GetAuthConfig() *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigAuthConfig {
	return s.AuthConfig
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfig) GetCertConfig() *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigCertConfig {
	return s.CertConfig
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfig) GetNetworkConfig() *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig {
	return s.NetworkConfig
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfig) SetAuthConfig(v *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigAuthConfig) *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfig {
	s.AuthConfig = v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfig) SetCertConfig(v *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigCertConfig) *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfig {
	s.CertConfig = v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfig) SetNetworkConfig(v *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig) *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfig {
	s.NetworkConfig = v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfig) Validate() error {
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

type GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigAuthConfig struct {
	// The image registry password. The password is encrypted and stored on the server, and is not returned in query responses. Omit this field during updates to retain the existing password.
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

func (s GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigAuthConfig) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigAuthConfig) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigAuthConfig) GetPassword() *string {
	return s.Password
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigAuthConfig) GetUserName() *string {
	return s.UserName
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigAuthConfig) SetPassword(v string) *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigAuthConfig {
	s.Password = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigAuthConfig) SetUserName(v string) *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigAuthConfig {
	s.UserName = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigAuthConfig) Validate() error {
	return dara.Validate(s)
}

type GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigCertConfig struct {
	// Specifies whether to skip the verification of the image registry TLS certificate. Valid values:
	//
	// - true: The verification is skipped.
	//
	// - false: The verification is not skipped.
	//
	// Default value: false.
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

func (s GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigCertConfig) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigCertConfig) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigCertConfig) GetInsecure() *bool {
	return s.Insecure
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigCertConfig) GetRootCaCertBase64() *string {
	return s.RootCaCertBase64
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigCertConfig) SetInsecure(v bool) *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigCertConfig {
	s.Insecure = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigCertConfig) SetRootCaCertBase64(v string) *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigCertConfig {
	s.RootCaCertBase64 = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigCertConfig) Validate() error {
	return dara.Validate(s)
}

type GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig struct {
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
	// The ID of the VPC where the image registry is located.
	//
	// example:
	//
	// vpc-example
	VpcId *string `json:"vpcId,omitempty" xml:"vpcId,omitempty"`
}

func (s GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig) GetVSwitchId() *string {
	return s.VSwitchId
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig) GetVpcId() *string {
	return s.VpcId
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig) SetSecurityGroupId(v string) *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig {
	s.SecurityGroupId = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig) SetVSwitchId(v string) *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig {
	s.VSwitchId = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig) SetVpcId(v string) *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig {
	s.VpcId = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigContainerConfigurationRegistryConfigNetworkConfig) Validate() error {
	return dara.Validate(s)
}

type GetMcpResponseBodyDataDeploymentConfigHookConfiguration struct {
	// The ordered list of hooks. The system executes the PRE_LIST_TOOLS, PRE_CALL_TOOL, POST_LIST_TOOLS, and POST_CALL_TOOL hooks in the array order.
	Hooks []*GetMcpResponseBodyDataDeploymentConfigHookConfigurationHooks `json:"hooks,omitempty" xml:"hooks,omitempty" type:"Repeated"`
}

func (s GetMcpResponseBodyDataDeploymentConfigHookConfiguration) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataDeploymentConfigHookConfiguration) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataDeploymentConfigHookConfiguration) GetHooks() []*GetMcpResponseBodyDataDeploymentConfigHookConfigurationHooks {
	return s.Hooks
}

func (s *GetMcpResponseBodyDataDeploymentConfigHookConfiguration) SetHooks(v []*GetMcpResponseBodyDataDeploymentConfigHookConfigurationHooks) *GetMcpResponseBodyDataDeploymentConfigHookConfiguration {
	s.Hooks = v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigHookConfiguration) Validate() error {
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

type GetMcpResponseBodyDataDeploymentConfigHookConfigurationHooks struct {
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
	// Record MCP tool invoke
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// Specifies whether the hook is enabled.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The event that triggers the hook.
	//
	// example:
	//
	// PRE_CALL_TOOL
	Event *string `json:"event,omitempty" xml:"event,omitempty"`
	// The request headers of the hook.
	Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
	// The timeout period of the hook, in milliseconds.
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

func (s GetMcpResponseBodyDataDeploymentConfigHookConfigurationHooks) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataDeploymentConfigHookConfigurationHooks) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataDeploymentConfigHookConfigurationHooks) GetApiVersion() *string {
	return s.ApiVersion
}

func (s *GetMcpResponseBodyDataDeploymentConfigHookConfigurationHooks) GetDescription() *string {
	return s.Description
}

func (s *GetMcpResponseBodyDataDeploymentConfigHookConfigurationHooks) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetMcpResponseBodyDataDeploymentConfigHookConfigurationHooks) GetEvent() *string {
	return s.Event
}

func (s *GetMcpResponseBodyDataDeploymentConfigHookConfigurationHooks) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetMcpResponseBodyDataDeploymentConfigHookConfigurationHooks) GetTimeout() *int32 {
	return s.Timeout
}

func (s *GetMcpResponseBodyDataDeploymentConfigHookConfigurationHooks) GetUrl() *string {
	return s.Url
}

func (s *GetMcpResponseBodyDataDeploymentConfigHookConfigurationHooks) SetApiVersion(v string) *GetMcpResponseBodyDataDeploymentConfigHookConfigurationHooks {
	s.ApiVersion = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigHookConfigurationHooks) SetDescription(v string) *GetMcpResponseBodyDataDeploymentConfigHookConfigurationHooks {
	s.Description = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigHookConfigurationHooks) SetEnabled(v bool) *GetMcpResponseBodyDataDeploymentConfigHookConfigurationHooks {
	s.Enabled = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigHookConfigurationHooks) SetEvent(v string) *GetMcpResponseBodyDataDeploymentConfigHookConfigurationHooks {
	s.Event = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigHookConfigurationHooks) SetHeaders(v map[string]*string) *GetMcpResponseBodyDataDeploymentConfigHookConfigurationHooks {
	s.Headers = v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigHookConfigurationHooks) SetTimeout(v int32) *GetMcpResponseBodyDataDeploymentConfigHookConfigurationHooks {
	s.Timeout = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigHookConfigurationHooks) SetUrl(v string) *GetMcpResponseBodyDataDeploymentConfigHookConfigurationHooks {
	s.Url = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigHookConfigurationHooks) Validate() error {
	return dara.Validate(s)
}

type GetMcpResponseBodyDataDeploymentConfigLogConfiguration struct {
	// Specifies whether to collect instance metrics.
	EnableInstanceMetrics *bool `json:"enableInstanceMetrics,omitempty" xml:"enableInstanceMetrics,omitempty"`
	// Specifies whether to collect request metrics.
	EnableRequestMetrics *bool `json:"enableRequestMetrics,omitempty" xml:"enableRequestMetrics,omitempty"`
	// The Function Compute log splitting start rule.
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
	// The name of the Log Service project.
	//
	// example:
	//
	// agentcore-mcp-logs
	Project *string `json:"project,omitempty" xml:"project,omitempty"`
}

func (s GetMcpResponseBodyDataDeploymentConfigLogConfiguration) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataDeploymentConfigLogConfiguration) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataDeploymentConfigLogConfiguration) GetEnableInstanceMetrics() *bool {
	return s.EnableInstanceMetrics
}

func (s *GetMcpResponseBodyDataDeploymentConfigLogConfiguration) GetEnableRequestMetrics() *bool {
	return s.EnableRequestMetrics
}

func (s *GetMcpResponseBodyDataDeploymentConfigLogConfiguration) GetLogBeginRule() *string {
	return s.LogBeginRule
}

func (s *GetMcpResponseBodyDataDeploymentConfigLogConfiguration) GetLogstore() *string {
	return s.Logstore
}

func (s *GetMcpResponseBodyDataDeploymentConfigLogConfiguration) GetProject() *string {
	return s.Project
}

func (s *GetMcpResponseBodyDataDeploymentConfigLogConfiguration) SetEnableInstanceMetrics(v bool) *GetMcpResponseBodyDataDeploymentConfigLogConfiguration {
	s.EnableInstanceMetrics = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigLogConfiguration) SetEnableRequestMetrics(v bool) *GetMcpResponseBodyDataDeploymentConfigLogConfiguration {
	s.EnableRequestMetrics = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigLogConfiguration) SetLogBeginRule(v string) *GetMcpResponseBodyDataDeploymentConfigLogConfiguration {
	s.LogBeginRule = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigLogConfiguration) SetLogstore(v string) *GetMcpResponseBodyDataDeploymentConfigLogConfiguration {
	s.Logstore = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigLogConfiguration) SetProject(v string) *GetMcpResponseBodyDataDeploymentConfigLogConfiguration {
	s.Project = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigLogConfiguration) Validate() error {
	return dara.Validate(s)
}

type GetMcpResponseBodyDataDeploymentConfigMcpConfiguration struct {
	// The MCP endpoint path, such as /mcp or /sse.
	//
	// example:
	//
	// /mcp
	EndpointPath *string `json:"endpointPath,omitempty" xml:"endpointPath,omitempty"`
	// The number of concurrent sessions per instance. This value is currently fixed at 1.
	//
	// example:
	//
	// 1
	SessionConcurrencyPerInstance *int32 `json:"sessionConcurrencyPerInstance,omitempty" xml:"sessionConcurrencyPerInstance,omitempty"`
	// The session idle timeout in seconds. Default value: 1800.
	//
	// example:
	//
	// 1800
	SessionIdleTimeoutSeconds *int32 `json:"sessionIdleTimeoutSeconds,omitempty" xml:"sessionIdleTimeoutSeconds,omitempty"`
	// The maximum session lifetime in seconds. Default value: 21600.
	//
	// example:
	//
	// 21600
	SessionMaxLifetimeSeconds *int32 `json:"sessionMaxLifetimeSeconds,omitempty" xml:"sessionMaxLifetimeSeconds,omitempty"`
	// Applies only to StreamableHTTP. The default value is STATEFUL upon creation. If omitted during an update, the original value is retained. STATELESS disables Function Compute session affinity, and the stdio gateway does not enable stateful mode. Native HTTP services must support stateless MCP.
	//
	// example:
	//
	// STATEFUL
	SessionMode *string `json:"sessionMode,omitempty" xml:"sessionMode,omitempty"`
}

func (s GetMcpResponseBodyDataDeploymentConfigMcpConfiguration) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataDeploymentConfigMcpConfiguration) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataDeploymentConfigMcpConfiguration) GetEndpointPath() *string {
	return s.EndpointPath
}

func (s *GetMcpResponseBodyDataDeploymentConfigMcpConfiguration) GetSessionConcurrencyPerInstance() *int32 {
	return s.SessionConcurrencyPerInstance
}

func (s *GetMcpResponseBodyDataDeploymentConfigMcpConfiguration) GetSessionIdleTimeoutSeconds() *int32 {
	return s.SessionIdleTimeoutSeconds
}

func (s *GetMcpResponseBodyDataDeploymentConfigMcpConfiguration) GetSessionMaxLifetimeSeconds() *int32 {
	return s.SessionMaxLifetimeSeconds
}

func (s *GetMcpResponseBodyDataDeploymentConfigMcpConfiguration) GetSessionMode() *string {
	return s.SessionMode
}

func (s *GetMcpResponseBodyDataDeploymentConfigMcpConfiguration) SetEndpointPath(v string) *GetMcpResponseBodyDataDeploymentConfigMcpConfiguration {
	s.EndpointPath = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigMcpConfiguration) SetSessionConcurrencyPerInstance(v int32) *GetMcpResponseBodyDataDeploymentConfigMcpConfiguration {
	s.SessionConcurrencyPerInstance = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigMcpConfiguration) SetSessionIdleTimeoutSeconds(v int32) *GetMcpResponseBodyDataDeploymentConfigMcpConfiguration {
	s.SessionIdleTimeoutSeconds = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigMcpConfiguration) SetSessionMaxLifetimeSeconds(v int32) *GetMcpResponseBodyDataDeploymentConfigMcpConfiguration {
	s.SessionMaxLifetimeSeconds = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigMcpConfiguration) SetSessionMode(v string) *GetMcpResponseBodyDataDeploymentConfigMcpConfiguration {
	s.SessionMode = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigMcpConfiguration) Validate() error {
	return dara.Validate(s)
}

type GetMcpResponseBodyDataDeploymentConfigNasConfiguration struct {
	// The user group ID.
	//
	// example:
	//
	// 1000
	GroupId *int32 `json:"groupId,omitempty" xml:"groupId,omitempty"`
	// The list of NAS mount points.
	MountPoints []*GetMcpResponseBodyDataDeploymentConfigNasConfigurationMountPoints `json:"mountPoints,omitempty" xml:"mountPoints,omitempty" type:"Repeated"`
	// The user ID.
	//
	// example:
	//
	// 1000
	UserId *int32 `json:"userId,omitempty" xml:"userId,omitempty"`
}

func (s GetMcpResponseBodyDataDeploymentConfigNasConfiguration) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataDeploymentConfigNasConfiguration) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataDeploymentConfigNasConfiguration) GetGroupId() *int32 {
	return s.GroupId
}

func (s *GetMcpResponseBodyDataDeploymentConfigNasConfiguration) GetMountPoints() []*GetMcpResponseBodyDataDeploymentConfigNasConfigurationMountPoints {
	return s.MountPoints
}

func (s *GetMcpResponseBodyDataDeploymentConfigNasConfiguration) GetUserId() *int32 {
	return s.UserId
}

func (s *GetMcpResponseBodyDataDeploymentConfigNasConfiguration) SetGroupId(v int32) *GetMcpResponseBodyDataDeploymentConfigNasConfiguration {
	s.GroupId = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigNasConfiguration) SetMountPoints(v []*GetMcpResponseBodyDataDeploymentConfigNasConfigurationMountPoints) *GetMcpResponseBodyDataDeploymentConfigNasConfiguration {
	s.MountPoints = v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigNasConfiguration) SetUserId(v int32) *GetMcpResponseBodyDataDeploymentConfigNasConfiguration {
	s.UserId = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigNasConfiguration) Validate() error {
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

type GetMcpResponseBodyDataDeploymentConfigNasConfigurationMountPoints struct {
	// Specifies whether to enable TLS.
	EnableTls *bool `json:"enableTls,omitempty" xml:"enableTls,omitempty"`
	// The local mount directory.
	//
	// example:
	//
	// /mnt/data
	MountDir *string `json:"mountDir,omitempty" xml:"mountDir,omitempty"`
	// The NAS service address.
	//
	// example:
	//
	// example.cn-hangzhou.nas.aliyuncs.com
	ServerAddr *string `json:"serverAddr,omitempty" xml:"serverAddr,omitempty"`
}

func (s GetMcpResponseBodyDataDeploymentConfigNasConfigurationMountPoints) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataDeploymentConfigNasConfigurationMountPoints) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataDeploymentConfigNasConfigurationMountPoints) GetEnableTls() *bool {
	return s.EnableTls
}

func (s *GetMcpResponseBodyDataDeploymentConfigNasConfigurationMountPoints) GetMountDir() *string {
	return s.MountDir
}

func (s *GetMcpResponseBodyDataDeploymentConfigNasConfigurationMountPoints) GetServerAddr() *string {
	return s.ServerAddr
}

func (s *GetMcpResponseBodyDataDeploymentConfigNasConfigurationMountPoints) SetEnableTls(v bool) *GetMcpResponseBodyDataDeploymentConfigNasConfigurationMountPoints {
	s.EnableTls = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigNasConfigurationMountPoints) SetMountDir(v string) *GetMcpResponseBodyDataDeploymentConfigNasConfigurationMountPoints {
	s.MountDir = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigNasConfigurationMountPoints) SetServerAddr(v string) *GetMcpResponseBodyDataDeploymentConfigNasConfigurationMountPoints {
	s.ServerAddr = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigNasConfigurationMountPoints) Validate() error {
	return dara.Validate(s)
}

type GetMcpResponseBodyDataDeploymentConfigNetworkConfiguration struct {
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
	// The list of vSwitch IDs.
	VSwitchIds []*string `json:"vSwitchIds,omitempty" xml:"vSwitchIds,omitempty" type:"Repeated"`
	// The VPC ID.
	//
	// example:
	//
	// vpc-example
	VpcId *string `json:"vpcId,omitempty" xml:"vpcId,omitempty"`
}

func (s GetMcpResponseBodyDataDeploymentConfigNetworkConfiguration) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataDeploymentConfigNetworkConfiguration) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataDeploymentConfigNetworkConfiguration) GetNetworkMode() *string {
	return s.NetworkMode
}

func (s *GetMcpResponseBodyDataDeploymentConfigNetworkConfiguration) GetSecurityGroupId() *string {
	return s.SecurityGroupId
}

func (s *GetMcpResponseBodyDataDeploymentConfigNetworkConfiguration) GetVSwitchIds() []*string {
	return s.VSwitchIds
}

func (s *GetMcpResponseBodyDataDeploymentConfigNetworkConfiguration) GetVpcId() *string {
	return s.VpcId
}

func (s *GetMcpResponseBodyDataDeploymentConfigNetworkConfiguration) SetNetworkMode(v string) *GetMcpResponseBodyDataDeploymentConfigNetworkConfiguration {
	s.NetworkMode = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigNetworkConfiguration) SetSecurityGroupId(v string) *GetMcpResponseBodyDataDeploymentConfigNetworkConfiguration {
	s.SecurityGroupId = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigNetworkConfiguration) SetVSwitchIds(v []*string) *GetMcpResponseBodyDataDeploymentConfigNetworkConfiguration {
	s.VSwitchIds = v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigNetworkConfiguration) SetVpcId(v string) *GetMcpResponseBodyDataDeploymentConfigNetworkConfiguration {
	s.VpcId = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigNetworkConfiguration) Validate() error {
	return dara.Validate(s)
}

type GetMcpResponseBodyDataDeploymentConfigOssMountConfiguration struct {
	// The list of OSS mount points.
	MountPoints []*GetMcpResponseBodyDataDeploymentConfigOssMountConfigurationMountPoints `json:"mountPoints,omitempty" xml:"mountPoints,omitempty" type:"Repeated"`
}

func (s GetMcpResponseBodyDataDeploymentConfigOssMountConfiguration) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataDeploymentConfigOssMountConfiguration) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataDeploymentConfigOssMountConfiguration) GetMountPoints() []*GetMcpResponseBodyDataDeploymentConfigOssMountConfigurationMountPoints {
	return s.MountPoints
}

func (s *GetMcpResponseBodyDataDeploymentConfigOssMountConfiguration) SetMountPoints(v []*GetMcpResponseBodyDataDeploymentConfigOssMountConfigurationMountPoints) *GetMcpResponseBodyDataDeploymentConfigOssMountConfiguration {
	s.MountPoints = v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigOssMountConfiguration) Validate() error {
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

type GetMcpResponseBodyDataDeploymentConfigOssMountConfigurationMountPoints struct {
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
	// The OSS service endpoint.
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

func (s GetMcpResponseBodyDataDeploymentConfigOssMountConfigurationMountPoints) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataDeploymentConfigOssMountConfigurationMountPoints) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataDeploymentConfigOssMountConfigurationMountPoints) GetBucketName() *string {
	return s.BucketName
}

func (s *GetMcpResponseBodyDataDeploymentConfigOssMountConfigurationMountPoints) GetBucketPath() *string {
	return s.BucketPath
}

func (s *GetMcpResponseBodyDataDeploymentConfigOssMountConfigurationMountPoints) GetEndpoint() *string {
	return s.Endpoint
}

func (s *GetMcpResponseBodyDataDeploymentConfigOssMountConfigurationMountPoints) GetMountDir() *string {
	return s.MountDir
}

func (s *GetMcpResponseBodyDataDeploymentConfigOssMountConfigurationMountPoints) GetReadOnly() *bool {
	return s.ReadOnly
}

func (s *GetMcpResponseBodyDataDeploymentConfigOssMountConfigurationMountPoints) SetBucketName(v string) *GetMcpResponseBodyDataDeploymentConfigOssMountConfigurationMountPoints {
	s.BucketName = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigOssMountConfigurationMountPoints) SetBucketPath(v string) *GetMcpResponseBodyDataDeploymentConfigOssMountConfigurationMountPoints {
	s.BucketPath = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigOssMountConfigurationMountPoints) SetEndpoint(v string) *GetMcpResponseBodyDataDeploymentConfigOssMountConfigurationMountPoints {
	s.Endpoint = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigOssMountConfigurationMountPoints) SetMountDir(v string) *GetMcpResponseBodyDataDeploymentConfigOssMountConfigurationMountPoints {
	s.MountDir = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigOssMountConfigurationMountPoints) SetReadOnly(v bool) *GetMcpResponseBodyDataDeploymentConfigOssMountConfigurationMountPoints {
	s.ReadOnly = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigOssMountConfigurationMountPoints) Validate() error {
	return dara.Validate(s)
}

type GetMcpResponseBodyDataDeploymentConfigParameterTransformConfiguration struct {
	// Specifies whether parameter transformation and result enhancement are enabled.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The reserved reference to the parameter transformation and result enhancement rule set.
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

func (s GetMcpResponseBodyDataDeploymentConfigParameterTransformConfiguration) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataDeploymentConfigParameterTransformConfiguration) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataDeploymentConfigParameterTransformConfiguration) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetMcpResponseBodyDataDeploymentConfigParameterTransformConfiguration) GetRuleSetId() *string {
	return s.RuleSetId
}

func (s *GetMcpResponseBodyDataDeploymentConfigParameterTransformConfiguration) GetVersion() *string {
	return s.Version
}

func (s *GetMcpResponseBodyDataDeploymentConfigParameterTransformConfiguration) SetEnabled(v bool) *GetMcpResponseBodyDataDeploymentConfigParameterTransformConfiguration {
	s.Enabled = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigParameterTransformConfiguration) SetRuleSetId(v string) *GetMcpResponseBodyDataDeploymentConfigParameterTransformConfiguration {
	s.RuleSetId = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigParameterTransformConfiguration) SetVersion(v string) *GetMcpResponseBodyDataDeploymentConfigParameterTransformConfiguration {
	s.Version = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigParameterTransformConfiguration) Validate() error {
	return dara.Validate(s)
}

type GetMcpResponseBodyDataDeploymentConfigProxyConfiguration struct {
	// Specifies whether the MCP proxy is enabled.
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
}

func (s GetMcpResponseBodyDataDeploymentConfigProxyConfiguration) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataDeploymentConfigProxyConfiguration) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataDeploymentConfigProxyConfiguration) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetMcpResponseBodyDataDeploymentConfigProxyConfiguration) SetEnabled(v bool) *GetMcpResponseBodyDataDeploymentConfigProxyConfiguration {
	s.Enabled = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigProxyConfiguration) Validate() error {
	return dara.Validate(s)
}

type GetMcpResponseBodyDataDeploymentConfigRuntimeConfiguration struct {
	// The CPU specification, in cores. Default value: 0.25.
	//
	// example:
	//
	// 0.25
	Cpu *float64 `json:"cpu,omitempty" xml:"cpu,omitempty"`
	// The temporary disk size, in MB. Valid values: 512 and 10240.
	//
	// example:
	//
	// 512
	DiskSize *int32 `json:"diskSize,omitempty" xml:"diskSize,omitempty"`
	// The environment variables.
	EnvironmentVariables map[string]*string `json:"environmentVariables,omitempty" xml:"environmentVariables,omitempty"`
	// The ARN of the RAM role used when user code accesses downstream Alibaba Cloud resources.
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
	// The memory specification, in MB. Default value: 512.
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

func (s GetMcpResponseBodyDataDeploymentConfigRuntimeConfiguration) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataDeploymentConfigRuntimeConfiguration) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataDeploymentConfigRuntimeConfiguration) GetCpu() *float64 {
	return s.Cpu
}

func (s *GetMcpResponseBodyDataDeploymentConfigRuntimeConfiguration) GetDiskSize() *int32 {
	return s.DiskSize
}

func (s *GetMcpResponseBodyDataDeploymentConfigRuntimeConfiguration) GetEnvironmentVariables() map[string]*string {
	return s.EnvironmentVariables
}

func (s *GetMcpResponseBodyDataDeploymentConfigRuntimeConfiguration) GetExecutionRoleArn() *string {
	return s.ExecutionRoleArn
}

func (s *GetMcpResponseBodyDataDeploymentConfigRuntimeConfiguration) GetInstanceConcurrency() *int32 {
	return s.InstanceConcurrency
}

func (s *GetMcpResponseBodyDataDeploymentConfigRuntimeConfiguration) GetMemory() *int32 {
	return s.Memory
}

func (s *GetMcpResponseBodyDataDeploymentConfigRuntimeConfiguration) GetPort() *int32 {
	return s.Port
}

func (s *GetMcpResponseBodyDataDeploymentConfigRuntimeConfiguration) GetTimeout() *int32 {
	return s.Timeout
}

func (s *GetMcpResponseBodyDataDeploymentConfigRuntimeConfiguration) SetCpu(v float64) *GetMcpResponseBodyDataDeploymentConfigRuntimeConfiguration {
	s.Cpu = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigRuntimeConfiguration) SetDiskSize(v int32) *GetMcpResponseBodyDataDeploymentConfigRuntimeConfiguration {
	s.DiskSize = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigRuntimeConfiguration) SetEnvironmentVariables(v map[string]*string) *GetMcpResponseBodyDataDeploymentConfigRuntimeConfiguration {
	s.EnvironmentVariables = v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigRuntimeConfiguration) SetExecutionRoleArn(v string) *GetMcpResponseBodyDataDeploymentConfigRuntimeConfiguration {
	s.ExecutionRoleArn = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigRuntimeConfiguration) SetInstanceConcurrency(v int32) *GetMcpResponseBodyDataDeploymentConfigRuntimeConfiguration {
	s.InstanceConcurrency = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigRuntimeConfiguration) SetMemory(v int32) *GetMcpResponseBodyDataDeploymentConfigRuntimeConfiguration {
	s.Memory = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigRuntimeConfiguration) SetPort(v int32) *GetMcpResponseBodyDataDeploymentConfigRuntimeConfiguration {
	s.Port = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigRuntimeConfiguration) SetTimeout(v int32) *GetMcpResponseBodyDataDeploymentConfigRuntimeConfiguration {
	s.Timeout = &v
	return s
}

func (s *GetMcpResponseBodyDataDeploymentConfigRuntimeConfiguration) Validate() error {
	return dara.Validate(s)
}

type GetMcpResponseBodyDataLastValidation struct {
	// The time when the validation was submitted, in UTC ISO 8601 format.
	//
	// example:
	//
	// 2026-11-25T10:00:00Z
	CreatedAt *string `json:"createdAt,omitempty" xml:"createdAt,omitempty"`
	// Returned only when the status is FAILED. Valid values:
	//
	// - Workspace.NotFound: The workspace no longer exists during execution.
	//
	// - ValidationFailed: An exception occurred during task execution.
	//
	// Source MCP read failures are returned through items.sources.reasonCode, and the corresponding task status is PARTIAL_FAILED.
	//
	// example:
	//
	// ValidationFailed
	FailureCode *string `json:"failureCode,omitempty" xml:"failureCode,omitempty"`
	// The secure reason description returned only when the status is FAILED. It does not contain internal exceptions, credentials, or upstream raw responses. When querying a failed task, the API itself still returns a success response. You must read data.status and this field to obtain the failure details.
	//
	// example:
	//
	// Failed to validate virtual MCP tools.
	FailureMessage *string `json:"failureMessage,omitempty" xml:"failureMessage,omitempty"`
	// Returned only when the status is COMPLETED, PARTIAL_FAILED, FAILED, or CANCELED. The time is in UTC ISO 8601 format. This field is not returned when the status is PENDING, RUNNING, or PAUSED.
	//
	// example:
	//
	// 2026-11-25T10:00:05Z
	FinishedAt *string `json:"finishedAt,omitempty" xml:"finishedAt,omitempty"`
	// The itemized validation report for the selected tools. It does not automatically modify the selection or enumerate new unselected tools. New candidate tools are obtained through the ListMcpTools operation of the source MCP.
	Items []*GetMcpResponseBodyDataLastValidationItems `json:"items,omitempty" xml:"items,omitempty" type:"Repeated"`
	// The status of the validation task. Valid values:
	//
	// - PENDING: Waiting to be executed.
	//
	// - RUNNING: Executing, including waiting for retries.
	//
	// - PAUSED: Paused and not yet finished.
	//
	// - COMPLETED: The check is finished, but CHANGED or REMOVED items may still exist.
	//
	// - PARTIAL_FAILED: UNKNOWN items exist, and all sources may be unreadable. Successful items are not guaranteed.
	//
	// - FAILED: The task execution failed.
	//
	// - CANCELED: The task is canceled.
	//
	// The terminal states are COMPLETED, PARTIAL_FAILED, FAILED, and CANCELED. The internal SUCCESS state is mapped to COMPLETED or PARTIAL_FAILED and is not directly returned.
	//
	// example:
	//
	// COMPLETED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The ID of the validation task.
	//
	// example:
	//
	// val-1234567890
	ValidationId *string `json:"validationId,omitempty" xml:"validationId,omitempty"`
}

func (s GetMcpResponseBodyDataLastValidation) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataLastValidation) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataLastValidation) GetCreatedAt() *string {
	return s.CreatedAt
}

func (s *GetMcpResponseBodyDataLastValidation) GetFailureCode() *string {
	return s.FailureCode
}

func (s *GetMcpResponseBodyDataLastValidation) GetFailureMessage() *string {
	return s.FailureMessage
}

func (s *GetMcpResponseBodyDataLastValidation) GetFinishedAt() *string {
	return s.FinishedAt
}

func (s *GetMcpResponseBodyDataLastValidation) GetItems() []*GetMcpResponseBodyDataLastValidationItems {
	return s.Items
}

func (s *GetMcpResponseBodyDataLastValidation) GetStatus() *string {
	return s.Status
}

func (s *GetMcpResponseBodyDataLastValidation) GetValidationId() *string {
	return s.ValidationId
}

func (s *GetMcpResponseBodyDataLastValidation) SetCreatedAt(v string) *GetMcpResponseBodyDataLastValidation {
	s.CreatedAt = &v
	return s
}

func (s *GetMcpResponseBodyDataLastValidation) SetFailureCode(v string) *GetMcpResponseBodyDataLastValidation {
	s.FailureCode = &v
	return s
}

func (s *GetMcpResponseBodyDataLastValidation) SetFailureMessage(v string) *GetMcpResponseBodyDataLastValidation {
	s.FailureMessage = &v
	return s
}

func (s *GetMcpResponseBodyDataLastValidation) SetFinishedAt(v string) *GetMcpResponseBodyDataLastValidation {
	s.FinishedAt = &v
	return s
}

func (s *GetMcpResponseBodyDataLastValidation) SetItems(v []*GetMcpResponseBodyDataLastValidationItems) *GetMcpResponseBodyDataLastValidation {
	s.Items = v
	return s
}

func (s *GetMcpResponseBodyDataLastValidation) SetStatus(v string) *GetMcpResponseBodyDataLastValidation {
	s.Status = &v
	return s
}

func (s *GetMcpResponseBodyDataLastValidation) SetValidationId(v string) *GetMcpResponseBodyDataLastValidation {
	s.ValidationId = &v
	return s
}

func (s *GetMcpResponseBodyDataLastValidation) Validate() error {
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

type GetMcpResponseBodyDataLastValidationItems struct {
	// The virtual MCP revision number read by the server when the validation is submitted.
	//
	// example:
	//
	// 3
	CheckedRevision *int64 `json:"checkedRevision,omitempty" xml:"checkedRevision,omitempty"`
	// The results returned by source.
	Sources []*GetMcpResponseBodyDataLastValidationItemsSources `json:"sources,omitempty" xml:"sources,omitempty" type:"Repeated"`
	// The ID of the checked virtual MCP, used to associate with the mcpIds in the request.
	//
	// example:
	//
	// mcp-server-virtual-1
	VirtualMcpServerId *string `json:"virtualMcpServerId,omitempty" xml:"virtualMcpServerId,omitempty"`
}

func (s GetMcpResponseBodyDataLastValidationItems) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataLastValidationItems) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataLastValidationItems) GetCheckedRevision() *int64 {
	return s.CheckedRevision
}

func (s *GetMcpResponseBodyDataLastValidationItems) GetSources() []*GetMcpResponseBodyDataLastValidationItemsSources {
	return s.Sources
}

func (s *GetMcpResponseBodyDataLastValidationItems) GetVirtualMcpServerId() *string {
	return s.VirtualMcpServerId
}

func (s *GetMcpResponseBodyDataLastValidationItems) SetCheckedRevision(v int64) *GetMcpResponseBodyDataLastValidationItems {
	s.CheckedRevision = &v
	return s
}

func (s *GetMcpResponseBodyDataLastValidationItems) SetSources(v []*GetMcpResponseBodyDataLastValidationItemsSources) *GetMcpResponseBodyDataLastValidationItems {
	s.Sources = v
	return s
}

func (s *GetMcpResponseBodyDataLastValidationItems) SetVirtualMcpServerId(v string) *GetMcpResponseBodyDataLastValidationItems {
	s.VirtualMcpServerId = &v
	return s
}

func (s *GetMcpResponseBodyDataLastValidationItems) Validate() error {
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

type GetMcpResponseBodyDataLastValidationItemsSources struct {
	// The IDs of the virtual MCPs that reference this source. This field is for display purposes only.
	AffectedVirtualMcps []*string `json:"affectedVirtualMcps,omitempty" xml:"affectedVirtualMcps,omitempty" type:"Repeated"`
	// The time when the source was checked, in UTC ISO 8601 format.
	//
	// example:
	//
	// 2026-11-25T10:00:03Z
	CheckedAt *string `json:"checkedAt,omitempty" xml:"checkedAt,omitempty"`
	// The ID of the source MCP.
	//
	// example:
	//
	// mcp-server-source-1
	McpServerId *string `json:"mcpServerId,omitempty" xml:"mcpServerId,omitempty"`
	// The reason code indicating why the source is unreadable. A read failure is not treated as a tool deletion.
	//
	// example:
	//
	// SourceUnavailable
	ReasonCode *string `json:"reasonCode,omitempty" xml:"reasonCode,omitempty"`
	// The read status of the source. Valid values: AVAILABLE and UNKNOWN.
	//
	// example:
	//
	// AVAILABLE
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The validation results of the selected tools.
	Tools []*GetMcpResponseBodyDataLastValidationItemsSourcesTools `json:"tools,omitempty" xml:"tools,omitempty" type:"Repeated"`
}

func (s GetMcpResponseBodyDataLastValidationItemsSources) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataLastValidationItemsSources) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataLastValidationItemsSources) GetAffectedVirtualMcps() []*string {
	return s.AffectedVirtualMcps
}

func (s *GetMcpResponseBodyDataLastValidationItemsSources) GetCheckedAt() *string {
	return s.CheckedAt
}

func (s *GetMcpResponseBodyDataLastValidationItemsSources) GetMcpServerId() *string {
	return s.McpServerId
}

func (s *GetMcpResponseBodyDataLastValidationItemsSources) GetReasonCode() *string {
	return s.ReasonCode
}

func (s *GetMcpResponseBodyDataLastValidationItemsSources) GetStatus() *string {
	return s.Status
}

func (s *GetMcpResponseBodyDataLastValidationItemsSources) GetTools() []*GetMcpResponseBodyDataLastValidationItemsSourcesTools {
	return s.Tools
}

func (s *GetMcpResponseBodyDataLastValidationItemsSources) SetAffectedVirtualMcps(v []*string) *GetMcpResponseBodyDataLastValidationItemsSources {
	s.AffectedVirtualMcps = v
	return s
}

func (s *GetMcpResponseBodyDataLastValidationItemsSources) SetCheckedAt(v string) *GetMcpResponseBodyDataLastValidationItemsSources {
	s.CheckedAt = &v
	return s
}

func (s *GetMcpResponseBodyDataLastValidationItemsSources) SetMcpServerId(v string) *GetMcpResponseBodyDataLastValidationItemsSources {
	s.McpServerId = &v
	return s
}

func (s *GetMcpResponseBodyDataLastValidationItemsSources) SetReasonCode(v string) *GetMcpResponseBodyDataLastValidationItemsSources {
	s.ReasonCode = &v
	return s
}

func (s *GetMcpResponseBodyDataLastValidationItemsSources) SetStatus(v string) *GetMcpResponseBodyDataLastValidationItemsSources {
	s.Status = &v
	return s
}

func (s *GetMcpResponseBodyDataLastValidationItemsSources) SetTools(v []*GetMcpResponseBodyDataLastValidationItemsSourcesTools) *GetMcpResponseBodyDataLastValidationItemsSources {
	s.Tools = v
	return s
}

func (s *GetMcpResponseBodyDataLastValidationItemsSources) Validate() error {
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

type GetMcpResponseBodyDataLastValidationItemsSourcesTools struct {
	// The current definition. This field is not returned if the read fails or the tool does not exist.
	CurrentDefinition *GetMcpResponseBodyDataLastValidationItemsSourcesToolsCurrentDefinition `json:"currentDefinition,omitempty" xml:"currentDefinition,omitempty" type:"Struct"`
	// The digest of the current definition.
	//
	// example:
	//
	// e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855
	CurrentDigest *string `json:"currentDigest,omitempty" xml:"currentDigest,omitempty"`
	// The name of the source tool.
	//
	// example:
	//
	// get-current-time
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The digest saved at the time of selection.
	//
	// example:
	//
	// e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855
	SavedDigest *string `json:"savedDigest,omitempty" xml:"savedDigest,omitempty"`
	// The status of the tool: UNCHANGED, CHANGED, REMOVED, or UNKNOWN. The status is compared with the digest baseline at the time of saving. CHANGED does not necessarily mean that the current schema of the gateway is out of sync. UNKNOWN indicates a read failure and must not be treated as a deletion.
	//
	// example:
	//
	// UNCHANGED
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s GetMcpResponseBodyDataLastValidationItemsSourcesTools) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataLastValidationItemsSourcesTools) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataLastValidationItemsSourcesTools) GetCurrentDefinition() *GetMcpResponseBodyDataLastValidationItemsSourcesToolsCurrentDefinition {
	return s.CurrentDefinition
}

func (s *GetMcpResponseBodyDataLastValidationItemsSourcesTools) GetCurrentDigest() *string {
	return s.CurrentDigest
}

func (s *GetMcpResponseBodyDataLastValidationItemsSourcesTools) GetName() *string {
	return s.Name
}

func (s *GetMcpResponseBodyDataLastValidationItemsSourcesTools) GetSavedDigest() *string {
	return s.SavedDigest
}

func (s *GetMcpResponseBodyDataLastValidationItemsSourcesTools) GetStatus() *string {
	return s.Status
}

func (s *GetMcpResponseBodyDataLastValidationItemsSourcesTools) SetCurrentDefinition(v *GetMcpResponseBodyDataLastValidationItemsSourcesToolsCurrentDefinition) *GetMcpResponseBodyDataLastValidationItemsSourcesTools {
	s.CurrentDefinition = v
	return s
}

func (s *GetMcpResponseBodyDataLastValidationItemsSourcesTools) SetCurrentDigest(v string) *GetMcpResponseBodyDataLastValidationItemsSourcesTools {
	s.CurrentDigest = &v
	return s
}

func (s *GetMcpResponseBodyDataLastValidationItemsSourcesTools) SetName(v string) *GetMcpResponseBodyDataLastValidationItemsSourcesTools {
	s.Name = &v
	return s
}

func (s *GetMcpResponseBodyDataLastValidationItemsSourcesTools) SetSavedDigest(v string) *GetMcpResponseBodyDataLastValidationItemsSourcesTools {
	s.SavedDigest = &v
	return s
}

func (s *GetMcpResponseBodyDataLastValidationItemsSourcesTools) SetStatus(v string) *GetMcpResponseBodyDataLastValidationItemsSourcesTools {
	s.Status = &v
	return s
}

func (s *GetMcpResponseBodyDataLastValidationItemsSourcesTools) Validate() error {
	if s.CurrentDefinition != nil {
		if err := s.CurrentDefinition.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetMcpResponseBodyDataLastValidationItemsSourcesToolsCurrentDefinition struct {
	// The JSON schema for input parameters.
	//
	// example:
	//
	// {"type":"object","properties":{}}
	InputSchema *string `json:"inputSchema,omitempty" xml:"inputSchema,omitempty"`
	// The JSON schema for output results.
	//
	// example:
	//
	// {"type":"object","properties":{"time":{"type":"string"}}}
	OutputSchema *string `json:"outputSchema,omitempty" xml:"outputSchema,omitempty"`
	// The description of the tool.
	//
	// example:
	//
	// Get the current time
	ToolDescription *string `json:"toolDescription,omitempty" xml:"toolDescription,omitempty"`
	// The name of the tool.
	//
	// example:
	//
	// get-current-time
	ToolName *string `json:"toolName,omitempty" xml:"toolName,omitempty"`
}

func (s GetMcpResponseBodyDataLastValidationItemsSourcesToolsCurrentDefinition) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataLastValidationItemsSourcesToolsCurrentDefinition) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataLastValidationItemsSourcesToolsCurrentDefinition) GetInputSchema() *string {
	return s.InputSchema
}

func (s *GetMcpResponseBodyDataLastValidationItemsSourcesToolsCurrentDefinition) GetOutputSchema() *string {
	return s.OutputSchema
}

func (s *GetMcpResponseBodyDataLastValidationItemsSourcesToolsCurrentDefinition) GetToolDescription() *string {
	return s.ToolDescription
}

func (s *GetMcpResponseBodyDataLastValidationItemsSourcesToolsCurrentDefinition) GetToolName() *string {
	return s.ToolName
}

func (s *GetMcpResponseBodyDataLastValidationItemsSourcesToolsCurrentDefinition) SetInputSchema(v string) *GetMcpResponseBodyDataLastValidationItemsSourcesToolsCurrentDefinition {
	s.InputSchema = &v
	return s
}

func (s *GetMcpResponseBodyDataLastValidationItemsSourcesToolsCurrentDefinition) SetOutputSchema(v string) *GetMcpResponseBodyDataLastValidationItemsSourcesToolsCurrentDefinition {
	s.OutputSchema = &v
	return s
}

func (s *GetMcpResponseBodyDataLastValidationItemsSourcesToolsCurrentDefinition) SetToolDescription(v string) *GetMcpResponseBodyDataLastValidationItemsSourcesToolsCurrentDefinition {
	s.ToolDescription = &v
	return s
}

func (s *GetMcpResponseBodyDataLastValidationItemsSourcesToolsCurrentDefinition) SetToolName(v string) *GetMcpResponseBodyDataLastValidationItemsSourcesToolsCurrentDefinition {
	s.ToolName = &v
	return s
}

func (s *GetMcpResponseBodyDataLastValidationItemsSourcesToolsCurrentDefinition) Validate() error {
	return dara.Validate(s)
}

type GetMcpResponseBodyDataMarketSource struct {
	// The ID of the MCP marketplace template.
	//
	// example:
	//
	// market-1
	MarketItemId *string `json:"marketItemId,omitempty" xml:"marketItemId,omitempty"`
}

func (s GetMcpResponseBodyDataMarketSource) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataMarketSource) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataMarketSource) GetMarketItemId() *string {
	return s.MarketItemId
}

func (s *GetMcpResponseBodyDataMarketSource) SetMarketItemId(v string) *GetMcpResponseBodyDataMarketSource {
	s.MarketItemId = &v
	return s
}

func (s *GetMcpResponseBodyDataMarketSource) Validate() error {
	return dara.Validate(s)
}

type GetMcpResponseBodyDataOperation struct {
	// The desensitized error of the current release operation. Gateway or formal link failures after the origin passes are expressed by this field.
	Error *GetMcpResponseBodyDataOperationError `json:"error,omitempty" xml:"error,omitempty" type:"Struct"`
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

func (s GetMcpResponseBodyDataOperation) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataOperation) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataOperation) GetError() *GetMcpResponseBodyDataOperationError {
	return s.Error
}

func (s *GetMcpResponseBodyDataOperation) GetOperationId() *string {
	return s.OperationId
}

func (s *GetMcpResponseBodyDataOperation) GetStage() *string {
	return s.Stage
}

func (s *GetMcpResponseBodyDataOperation) GetStatus() *string {
	return s.Status
}

func (s *GetMcpResponseBodyDataOperation) GetType() *string {
	return s.Type
}

func (s *GetMcpResponseBodyDataOperation) GetUpdatedAt() *string {
	return s.UpdatedAt
}

func (s *GetMcpResponseBodyDataOperation) SetError(v *GetMcpResponseBodyDataOperationError) *GetMcpResponseBodyDataOperation {
	s.Error = v
	return s
}

func (s *GetMcpResponseBodyDataOperation) SetOperationId(v string) *GetMcpResponseBodyDataOperation {
	s.OperationId = &v
	return s
}

func (s *GetMcpResponseBodyDataOperation) SetStage(v string) *GetMcpResponseBodyDataOperation {
	s.Stage = &v
	return s
}

func (s *GetMcpResponseBodyDataOperation) SetStatus(v string) *GetMcpResponseBodyDataOperation {
	s.Status = &v
	return s
}

func (s *GetMcpResponseBodyDataOperation) SetType(v string) *GetMcpResponseBodyDataOperation {
	s.Type = &v
	return s
}

func (s *GetMcpResponseBodyDataOperation) SetUpdatedAt(v string) *GetMcpResponseBodyDataOperation {
	s.UpdatedAt = &v
	return s
}

func (s *GetMcpResponseBodyDataOperation) Validate() error {
	if s.Error != nil {
		if err := s.Error.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetMcpResponseBodyDataOperationError struct {
	// Returns only bounded diagnostic codes and does not return the original error body from the origin.
	//
	// example:
	//
	// PROBE_TIMEOUT
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The trimmed and desensitized necessary diagnostics, which do not include credentials or original responses.
	//
	// example:
	//
	// The probe deadline was exceeded.
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// Indicates whether it is suitable to retry according to the restricted policy. It does not trigger automatic retries.
	Retryable *bool `json:"retryable,omitempty" xml:"retryable,omitempty"`
	// MAGIC, ROUTER, NETWORK, ORIGIN, or UNKNOWN. It is determined solely based on actual evidence.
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

func (s GetMcpResponseBodyDataOperationError) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataOperationError) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataOperationError) GetCode() *string {
	return s.Code
}

func (s *GetMcpResponseBodyDataOperationError) GetMessage() *string {
	return s.Message
}

func (s *GetMcpResponseBodyDataOperationError) GetRetryable() *bool {
	return s.Retryable
}

func (s *GetMcpResponseBodyDataOperationError) GetSource() *string {
	return s.Source
}

func (s *GetMcpResponseBodyDataOperationError) GetStage() *string {
	return s.Stage
}

func (s *GetMcpResponseBodyDataOperationError) SetCode(v string) *GetMcpResponseBodyDataOperationError {
	s.Code = &v
	return s
}

func (s *GetMcpResponseBodyDataOperationError) SetMessage(v string) *GetMcpResponseBodyDataOperationError {
	s.Message = &v
	return s
}

func (s *GetMcpResponseBodyDataOperationError) SetRetryable(v bool) *GetMcpResponseBodyDataOperationError {
	s.Retryable = &v
	return s
}

func (s *GetMcpResponseBodyDataOperationError) SetSource(v string) *GetMcpResponseBodyDataOperationError {
	s.Source = &v
	return s
}

func (s *GetMcpResponseBodyDataOperationError) SetStage(v string) *GetMcpResponseBodyDataOperationError {
	s.Stage = &v
	return s
}

func (s *GetMcpResponseBodyDataOperationError) Validate() error {
	return dara.Validate(s)
}

type GetMcpResponseBodyDataOriginProbe struct {
	// Returned only for CODE_PACKAGE. It is cleared when a new task starts and is empty if no verification has been performed or if the old task did not perform verification. If a subsequent release fails, this summary is retained, which does not indicate real-time health or the active version status.
	LastResult *GetMcpResponseBodyDataOriginProbeLastResult `json:"lastResult,omitempty" xml:"lastResult,omitempty" type:"Struct"`
}

func (s GetMcpResponseBodyDataOriginProbe) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataOriginProbe) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataOriginProbe) GetLastResult() *GetMcpResponseBodyDataOriginProbeLastResult {
	return s.LastResult
}

func (s *GetMcpResponseBodyDataOriginProbe) SetLastResult(v *GetMcpResponseBodyDataOriginProbeLastResult) *GetMcpResponseBodyDataOriginProbe {
	s.LastResult = v
	return s
}

func (s *GetMcpResponseBodyDataOriginProbe) Validate() error {
	if s.LastResult != nil {
		if err := s.LastResult.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetMcpResponseBodyDataOriginProbeLastResult struct {
	// The actual configuration confirmed by evidence in this verification. It is empty when no confirmed information is available and is not inferred from the expected configuration.
	ActualConfiguration *GetMcpResponseBodyDataOriginProbeLastResultActualConfiguration `json:"actualConfiguration,omitempty" xml:"actualConfiguration,omitempty" type:"Struct"`
	// Empty upon success. It only saves the desensitized diagnostics required for this verification.
	Error *GetMcpResponseBodyDataOriginProbeLastResultError `json:"error,omitempty" xml:"error,omitempty" type:"Struct"`
	// The time of this origin verification, in ISO 8601 UTC format.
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
	// SUCCESS or FAILED. The status is SUCCESS if the protocol and applicable session checks pass. Not declaring any capabilities does not affect the passing status.
	//
	// example:
	//
	// SUCCESS
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
}

func (s GetMcpResponseBodyDataOriginProbeLastResult) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataOriginProbeLastResult) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataOriginProbeLastResult) GetActualConfiguration() *GetMcpResponseBodyDataOriginProbeLastResultActualConfiguration {
	return s.ActualConfiguration
}

func (s *GetMcpResponseBodyDataOriginProbeLastResult) GetError() *GetMcpResponseBodyDataOriginProbeLastResultError {
	return s.Error
}

func (s *GetMcpResponseBodyDataOriginProbeLastResult) GetProbedAt() *string {
	return s.ProbedAt
}

func (s *GetMcpResponseBodyDataOriginProbeLastResult) GetStage() *string {
	return s.Stage
}

func (s *GetMcpResponseBodyDataOriginProbeLastResult) GetStatus() *string {
	return s.Status
}

func (s *GetMcpResponseBodyDataOriginProbeLastResult) SetActualConfiguration(v *GetMcpResponseBodyDataOriginProbeLastResultActualConfiguration) *GetMcpResponseBodyDataOriginProbeLastResult {
	s.ActualConfiguration = v
	return s
}

func (s *GetMcpResponseBodyDataOriginProbeLastResult) SetError(v *GetMcpResponseBodyDataOriginProbeLastResultError) *GetMcpResponseBodyDataOriginProbeLastResult {
	s.Error = v
	return s
}

func (s *GetMcpResponseBodyDataOriginProbeLastResult) SetProbedAt(v string) *GetMcpResponseBodyDataOriginProbeLastResult {
	s.ProbedAt = &v
	return s
}

func (s *GetMcpResponseBodyDataOriginProbeLastResult) SetStage(v string) *GetMcpResponseBodyDataOriginProbeLastResult {
	s.Stage = &v
	return s
}

func (s *GetMcpResponseBodyDataOriginProbeLastResult) SetStatus(v string) *GetMcpResponseBodyDataOriginProbeLastResult {
	s.Status = &v
	return s
}

func (s *GetMcpResponseBodyDataOriginProbeLastResult) Validate() error {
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

type GetMcpResponseBodyDataOriginProbeLastResultActualConfiguration struct {
	// The verified legacy or modern policy. It is empty when unconfirmed.
	//
	// example:
	//
	// modern
	BackendMcpProtocol *string `json:"backendMcpProtocol,omitempty" xml:"backendMcpProtocol,omitempty"`
	// The verified SSE or StreamableHTTP. It is empty when unconfirmed.
	//
	// example:
	//
	// StreamableHTTP
	Protocol *string `json:"protocol,omitempty" xml:"protocol,omitempty"`
	// The actual negotiated or selected and verified date version. It is empty when unconfirmed.
	//
	// example:
	//
	// 2025-03-26
	ProtocolVersion *string `json:"protocolVersion,omitempty" xml:"protocolVersion,omitempty"`
	// STATEFUL, STATELESS, or NOT_APPLICABLE. It is empty when unconfirmed.
	//
	// example:
	//
	// STATELESS
	SessionMode *string `json:"sessionMode,omitempty" xml:"sessionMode,omitempty"`
}

func (s GetMcpResponseBodyDataOriginProbeLastResultActualConfiguration) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataOriginProbeLastResultActualConfiguration) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataOriginProbeLastResultActualConfiguration) GetBackendMcpProtocol() *string {
	return s.BackendMcpProtocol
}

func (s *GetMcpResponseBodyDataOriginProbeLastResultActualConfiguration) GetProtocol() *string {
	return s.Protocol
}

func (s *GetMcpResponseBodyDataOriginProbeLastResultActualConfiguration) GetProtocolVersion() *string {
	return s.ProtocolVersion
}

func (s *GetMcpResponseBodyDataOriginProbeLastResultActualConfiguration) GetSessionMode() *string {
	return s.SessionMode
}

func (s *GetMcpResponseBodyDataOriginProbeLastResultActualConfiguration) SetBackendMcpProtocol(v string) *GetMcpResponseBodyDataOriginProbeLastResultActualConfiguration {
	s.BackendMcpProtocol = &v
	return s
}

func (s *GetMcpResponseBodyDataOriginProbeLastResultActualConfiguration) SetProtocol(v string) *GetMcpResponseBodyDataOriginProbeLastResultActualConfiguration {
	s.Protocol = &v
	return s
}

func (s *GetMcpResponseBodyDataOriginProbeLastResultActualConfiguration) SetProtocolVersion(v string) *GetMcpResponseBodyDataOriginProbeLastResultActualConfiguration {
	s.ProtocolVersion = &v
	return s
}

func (s *GetMcpResponseBodyDataOriginProbeLastResultActualConfiguration) SetSessionMode(v string) *GetMcpResponseBodyDataOriginProbeLastResultActualConfiguration {
	s.SessionMode = &v
	return s
}

func (s *GetMcpResponseBodyDataOriginProbeLastResultActualConfiguration) Validate() error {
	return dara.Validate(s)
}

type GetMcpResponseBodyDataOriginProbeLastResultError struct {
	// Returns only bounded diagnostic codes and does not return the original error body from the origin.
	//
	// example:
	//
	// PROBE_TIMEOUT
	Code *string `json:"code,omitempty" xml:"code,omitempty"`
	// The trimmed and desensitized necessary diagnostics, which do not include credentials or original responses.
	//
	// example:
	//
	// The probe deadline was exceeded.
	Message *string `json:"message,omitempty" xml:"message,omitempty"`
	// Indicates whether it is suitable to retry according to the restricted policy. It does not trigger automatic retries.
	Retryable *bool `json:"retryable,omitempty" xml:"retryable,omitempty"`
	// MAGIC, ROUTER, NETWORK, ORIGIN, or UNKNOWN. It is determined solely based on actual evidence.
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

func (s GetMcpResponseBodyDataOriginProbeLastResultError) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataOriginProbeLastResultError) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataOriginProbeLastResultError) GetCode() *string {
	return s.Code
}

func (s *GetMcpResponseBodyDataOriginProbeLastResultError) GetMessage() *string {
	return s.Message
}

func (s *GetMcpResponseBodyDataOriginProbeLastResultError) GetRetryable() *bool {
	return s.Retryable
}

func (s *GetMcpResponseBodyDataOriginProbeLastResultError) GetSource() *string {
	return s.Source
}

func (s *GetMcpResponseBodyDataOriginProbeLastResultError) GetStage() *string {
	return s.Stage
}

func (s *GetMcpResponseBodyDataOriginProbeLastResultError) SetCode(v string) *GetMcpResponseBodyDataOriginProbeLastResultError {
	s.Code = &v
	return s
}

func (s *GetMcpResponseBodyDataOriginProbeLastResultError) SetMessage(v string) *GetMcpResponseBodyDataOriginProbeLastResultError {
	s.Message = &v
	return s
}

func (s *GetMcpResponseBodyDataOriginProbeLastResultError) SetRetryable(v bool) *GetMcpResponseBodyDataOriginProbeLastResultError {
	s.Retryable = &v
	return s
}

func (s *GetMcpResponseBodyDataOriginProbeLastResultError) SetSource(v string) *GetMcpResponseBodyDataOriginProbeLastResultError {
	s.Source = &v
	return s
}

func (s *GetMcpResponseBodyDataOriginProbeLastResultError) SetStage(v string) *GetMcpResponseBodyDataOriginProbeLastResultError {
	s.Stage = &v
	return s
}

func (s *GetMcpResponseBodyDataOriginProbeLastResultError) Validate() error {
	return dara.Validate(s)
}

type GetMcpResponseBodyDataTemplate struct {
	// The template version currently applied to the MCP.
	//
	// example:
	//
	// 1.0.0
	AppliedTemplateVersion *string `json:"appliedTemplateVersion,omitempty" xml:"appliedTemplateVersion,omitempty"`
	// The latest template version.
	//
	// example:
	//
	// 1.1.0
	LatestTemplateVersion *string `json:"latestTemplateVersion,omitempty" xml:"latestTemplateVersion,omitempty"`
	// The version of the template schema.
	//
	// example:
	//
	// 1.0
	SchemaVersion *string `json:"schemaVersion,omitempty" xml:"schemaVersion,omitempty"`
	// The input schema of the template, represented as a JSON Schema string.
	//
	// example:
	//
	// {"type":"object","properties":{"addresses":{"type":"array","items":{"type":"string"}}}}
	TemplateInputSchema *string `json:"templateInputSchema,omitempty" xml:"templateInputSchema,omitempty"`
	// Specifies whether an updated template version is available.
	UpdateAvailable *bool `json:"updateAvailable,omitempty" xml:"updateAvailable,omitempty"`
}

func (s GetMcpResponseBodyDataTemplate) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataTemplate) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataTemplate) GetAppliedTemplateVersion() *string {
	return s.AppliedTemplateVersion
}

func (s *GetMcpResponseBodyDataTemplate) GetLatestTemplateVersion() *string {
	return s.LatestTemplateVersion
}

func (s *GetMcpResponseBodyDataTemplate) GetSchemaVersion() *string {
	return s.SchemaVersion
}

func (s *GetMcpResponseBodyDataTemplate) GetTemplateInputSchema() *string {
	return s.TemplateInputSchema
}

func (s *GetMcpResponseBodyDataTemplate) GetUpdateAvailable() *bool {
	return s.UpdateAvailable
}

func (s *GetMcpResponseBodyDataTemplate) SetAppliedTemplateVersion(v string) *GetMcpResponseBodyDataTemplate {
	s.AppliedTemplateVersion = &v
	return s
}

func (s *GetMcpResponseBodyDataTemplate) SetLatestTemplateVersion(v string) *GetMcpResponseBodyDataTemplate {
	s.LatestTemplateVersion = &v
	return s
}

func (s *GetMcpResponseBodyDataTemplate) SetSchemaVersion(v string) *GetMcpResponseBodyDataTemplate {
	s.SchemaVersion = &v
	return s
}

func (s *GetMcpResponseBodyDataTemplate) SetTemplateInputSchema(v string) *GetMcpResponseBodyDataTemplate {
	s.TemplateInputSchema = &v
	return s
}

func (s *GetMcpResponseBodyDataTemplate) SetUpdateAvailable(v bool) *GetMcpResponseBodyDataTemplate {
	s.UpdateAvailable = &v
	return s
}

func (s *GetMcpResponseBodyDataTemplate) Validate() error {
	return dara.Validate(s)
}

type GetMcpResponseBodyDataVirtualConfig struct {
	// Required for virtual MCPs. Specify 1 to 10 different source MCPs.
	Sources []*GetMcpResponseBodyDataVirtualConfigSources `json:"sources,omitempty" xml:"sources,omitempty" type:"Repeated"`
}

func (s GetMcpResponseBodyDataVirtualConfig) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataVirtualConfig) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataVirtualConfig) GetSources() []*GetMcpResponseBodyDataVirtualConfigSources {
	return s.Sources
}

func (s *GetMcpResponseBodyDataVirtualConfig) SetSources(v []*GetMcpResponseBodyDataVirtualConfigSources) *GetMcpResponseBodyDataVirtualConfig {
	s.Sources = v
	return s
}

func (s *GetMcpResponseBodyDataVirtualConfig) Validate() error {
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

type GetMcpResponseBodyDataVirtualConfigSources struct {
	// Required for virtual MCPs. The ID of the source MCP in the current workspace.
	//
	// example:
	//
	// mcp-server-source-1
	McpServerId *string `json:"mcpServerId,omitempty" xml:"mcpServerId,omitempty"`
	// Required for virtual MCPs. The manually selected tools. Specify at least one tool for each source, up to 100 tools across all sources.
	Tools []*GetMcpResponseBodyDataVirtualConfigSourcesTools `json:"tools,omitempty" xml:"tools,omitempty" type:"Repeated"`
}

func (s GetMcpResponseBodyDataVirtualConfigSources) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataVirtualConfigSources) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataVirtualConfigSources) GetMcpServerId() *string {
	return s.McpServerId
}

func (s *GetMcpResponseBodyDataVirtualConfigSources) GetTools() []*GetMcpResponseBodyDataVirtualConfigSourcesTools {
	return s.Tools
}

func (s *GetMcpResponseBodyDataVirtualConfigSources) SetMcpServerId(v string) *GetMcpResponseBodyDataVirtualConfigSources {
	s.McpServerId = &v
	return s
}

func (s *GetMcpResponseBodyDataVirtualConfigSources) SetTools(v []*GetMcpResponseBodyDataVirtualConfigSourcesTools) *GetMcpResponseBodyDataVirtualConfigSources {
	s.Tools = v
	return s
}

func (s *GetMcpResponseBodyDataVirtualConfigSources) Validate() error {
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

type GetMcpResponseBodyDataVirtualConfigSourcesTools struct {
	// Required for virtual MCPs. The definition digest obtained from the ListMcpTools operation or the validation result of the source MCP. The client passes this value back as is without calculating it. This value is used only to manually update the validation baseline and does not freeze the runtime schema.
	//
	// example:
	//
	// e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855
	ExpectedDigest *string `json:"expectedDigest,omitempty" xml:"expectedDigest,omitempty"`
	// Required for virtual MCPs. The name of the source tool.
	//
	// example:
	//
	// get-current-time
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
}

func (s GetMcpResponseBodyDataVirtualConfigSourcesTools) String() string {
	return dara.Prettify(s)
}

func (s GetMcpResponseBodyDataVirtualConfigSourcesTools) GoString() string {
	return s.String()
}

func (s *GetMcpResponseBodyDataVirtualConfigSourcesTools) GetExpectedDigest() *string {
	return s.ExpectedDigest
}

func (s *GetMcpResponseBodyDataVirtualConfigSourcesTools) GetName() *string {
	return s.Name
}

func (s *GetMcpResponseBodyDataVirtualConfigSourcesTools) SetExpectedDigest(v string) *GetMcpResponseBodyDataVirtualConfigSourcesTools {
	s.ExpectedDigest = &v
	return s
}

func (s *GetMcpResponseBodyDataVirtualConfigSourcesTools) SetName(v string) *GetMcpResponseBodyDataVirtualConfigSourcesTools {
	s.Name = &v
	return s
}

func (s *GetMcpResponseBodyDataVirtualConfigSourcesTools) Validate() error {
	return dara.Validate(s)
}
