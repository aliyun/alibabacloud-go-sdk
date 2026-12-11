// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSatelliteExtensionsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAppliedConfigRevision(v int64) *ListSatelliteExtensionsResponseBody
	GetAppliedConfigRevision() *int64
	SetConfigRevision(v int64) *ListSatelliteExtensionsResponseBody
	GetConfigRevision() *int64
	SetExtensions(v []*ListSatelliteExtensionsResponseBodyExtensions) *ListSatelliteExtensionsResponseBody
	GetExtensions() []*ListSatelliteExtensionsResponseBodyExtensions
	SetMachineId(v string) *ListSatelliteExtensionsResponseBody
	GetMachineId() *string
	SetMachinePresence(v string) *ListSatelliteExtensionsResponseBody
	GetMachinePresence() *string
	SetReportedAt(v string) *ListSatelliteExtensionsResponseBody
	GetReportedAt() *string
	SetRequestId(v string) *ListSatelliteExtensionsResponseBody
	GetRequestId() *string
	SetSyncStatus(v string) *ListSatelliteExtensionsResponseBody
	GetSyncStatus() *string
}

type ListSatelliteExtensionsResponseBody struct {
	// The latest applied configuration version reported by the machine. The value is 0 if no report is received.
	//
	// example:
	//
	// 6
	AppliedConfigRevision *int64 `json:"appliedConfigRevision,omitempty" xml:"appliedConfigRevision,omitempty"`
	// The current extension configuration version of the environment agent. The version increases when any extension is created, updated, deleted, or rechecked.
	//
	// example:
	//
	// 7
	ConfigRevision *int64 `json:"configRevision,omitempty" xml:"configRevision,omitempty"`
	// All extensions under the environment agent, sorted by extensionName. Each environment agent supports up to 16 extensions.
	Extensions []*ListSatelliteExtensionsResponseBodyExtensions `json:"extensions,omitempty" xml:"extensions,omitempty" type:"Repeated"`
	// The ID of the currently bound machine. The value is an empty string if no machine is bound.
	//
	// example:
	//
	// c-0123456789abcdef
	MachineId *string `json:"machineId,omitempty" xml:"machineId,omitempty"`
	// Indicates whether the currently bound machine is online. Valid values:
	//
	// - ONLINE: The machine is online.
	//
	// - OFFLINE: The machine is offline.
	//
	// - UNKNOWN: The status is unknown. This value is returned when no machine is bound or the online status is temporarily unavailable. The machine may be offline even if the syncStatus is SYNCED. Refer to this field for confirmation.
	//
	// example:
	//
	// ONLINE
	MachinePresence *string `json:"machinePresence,omitempty" xml:"machinePresence,omitempty"`
	// The time when the machine last reported the extension status. The time is in ISO 8601 format (UTC) and accurate to seconds. The value is an empty string if no report is received.
	//
	// example:
	//
	// 2026-10-13T08:05:00Z
	ReportedAt *string `json:"reportedAt,omitempty" xml:"reportedAt,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 0E5B3C2A-1D4F-4A6B-8C9D-7E1F2A3B4C5D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The configuration synchronization status. Valid values:
	//
	// - SYNCED: The machine has applied the current configuration.
	//
	// - PENDING: The configuration is waiting to be applied by the machine.
	//
	// - OFFLINE: The machine is offline.
	//
	// - NO_MACHINE: No machine is bound.
	//
	// example:
	//
	// PENDING
	SyncStatus *string `json:"syncStatus,omitempty" xml:"syncStatus,omitempty"`
}

func (s ListSatelliteExtensionsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s ListSatelliteExtensionsResponseBody) GoString() string {
	return s.String()
}

func (s *ListSatelliteExtensionsResponseBody) GetAppliedConfigRevision() *int64 {
	return s.AppliedConfigRevision
}

func (s *ListSatelliteExtensionsResponseBody) GetConfigRevision() *int64 {
	return s.ConfigRevision
}

func (s *ListSatelliteExtensionsResponseBody) GetExtensions() []*ListSatelliteExtensionsResponseBodyExtensions {
	return s.Extensions
}

func (s *ListSatelliteExtensionsResponseBody) GetMachineId() *string {
	return s.MachineId
}

func (s *ListSatelliteExtensionsResponseBody) GetMachinePresence() *string {
	return s.MachinePresence
}

func (s *ListSatelliteExtensionsResponseBody) GetReportedAt() *string {
	return s.ReportedAt
}

func (s *ListSatelliteExtensionsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *ListSatelliteExtensionsResponseBody) GetSyncStatus() *string {
	return s.SyncStatus
}

func (s *ListSatelliteExtensionsResponseBody) SetAppliedConfigRevision(v int64) *ListSatelliteExtensionsResponseBody {
	s.AppliedConfigRevision = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBody) SetConfigRevision(v int64) *ListSatelliteExtensionsResponseBody {
	s.ConfigRevision = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBody) SetExtensions(v []*ListSatelliteExtensionsResponseBodyExtensions) *ListSatelliteExtensionsResponseBody {
	s.Extensions = v
	return s
}

func (s *ListSatelliteExtensionsResponseBody) SetMachineId(v string) *ListSatelliteExtensionsResponseBody {
	s.MachineId = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBody) SetMachinePresence(v string) *ListSatelliteExtensionsResponseBody {
	s.MachinePresence = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBody) SetReportedAt(v string) *ListSatelliteExtensionsResponseBody {
	s.ReportedAt = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBody) SetRequestId(v string) *ListSatelliteExtensionsResponseBody {
	s.RequestId = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBody) SetSyncStatus(v string) *ListSatelliteExtensionsResponseBody {
	s.SyncStatus = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBody) Validate() error {
	if s.Extensions != nil {
		for _, item := range s.Extensions {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListSatelliteExtensionsResponseBodyExtensions struct {
	// The creation time. The time is in ISO 8601 format (UTC) and accurate to seconds.
	//
	// example:
	//
	// 2026-10-13T08:00:00Z
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The mode used for tools not listed in toolPolicies. Valid values:
	//
	// - auto: Automatic mode.
	//
	// - hil: Human-in-the-loop mode.
	//
	// - disabled: Disabled mode.
	//
	// example:
	//
	// disabled
	DefaultToolMode *string `json:"defaultToolMode,omitempty" xml:"defaultToolMode,omitempty"`
	// The description of the extension. The value is an empty string if not set.
	//
	// example:
	//
	// Internal Jira MCP service
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The display name. The value is an empty string if not set.
	//
	// example:
	//
	// Jira
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// Specifies whether the extension is enabled.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The name of the extension.
	//
	// example:
	//
	// jira
	ExtensionName *string `json:"extensionName,omitempty" xml:"extensionName,omitempty"`
	// The connection configuration of the MCP server, including the saved authentication credentials.
	Mcp *ListSatelliteExtensionsResponseBodyExtensionsMcp `json:"mcp,omitempty" xml:"mcp,omitempty" type:"Struct"`
	// The running status of the extension. The status is asynchronously reported by the machine and may lag behind the current configuration. To determine whether the current configuration is applied, refer to appliedConfigRevision. The value is an empty object if the machine has not reported the extension.
	State *ListSatelliteExtensionsResponseBodyExtensionsState `json:"state,omitempty" xml:"state,omitempty" type:"Struct"`
	// The mode settings for individual tools.
	ToolPolicies []*ListSatelliteExtensionsResponseBodyExtensionsToolPolicies `json:"toolPolicies,omitempty" xml:"toolPolicies,omitempty" type:"Repeated"`
	// The type of the extension. The current valid value is mcp.
	//
	// example:
	//
	// mcp
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The last update time. The time is in ISO 8601 format (UTC) and accurate to seconds.
	//
	// example:
	//
	// 2026-10-13T08:00:00Z
	UpdateTime *string `json:"updateTime,omitempty" xml:"updateTime,omitempty"`
}

func (s ListSatelliteExtensionsResponseBodyExtensions) String() string {
	return dara.Prettify(s)
}

func (s ListSatelliteExtensionsResponseBodyExtensions) GoString() string {
	return s.String()
}

func (s *ListSatelliteExtensionsResponseBodyExtensions) GetCreateTime() *string {
	return s.CreateTime
}

func (s *ListSatelliteExtensionsResponseBodyExtensions) GetDefaultToolMode() *string {
	return s.DefaultToolMode
}

func (s *ListSatelliteExtensionsResponseBodyExtensions) GetDescription() *string {
	return s.Description
}

func (s *ListSatelliteExtensionsResponseBodyExtensions) GetDisplayName() *string {
	return s.DisplayName
}

func (s *ListSatelliteExtensionsResponseBodyExtensions) GetEnabled() *bool {
	return s.Enabled
}

func (s *ListSatelliteExtensionsResponseBodyExtensions) GetExtensionName() *string {
	return s.ExtensionName
}

func (s *ListSatelliteExtensionsResponseBodyExtensions) GetMcp() *ListSatelliteExtensionsResponseBodyExtensionsMcp {
	return s.Mcp
}

func (s *ListSatelliteExtensionsResponseBodyExtensions) GetState() *ListSatelliteExtensionsResponseBodyExtensionsState {
	return s.State
}

func (s *ListSatelliteExtensionsResponseBodyExtensions) GetToolPolicies() []*ListSatelliteExtensionsResponseBodyExtensionsToolPolicies {
	return s.ToolPolicies
}

func (s *ListSatelliteExtensionsResponseBodyExtensions) GetType() *string {
	return s.Type
}

func (s *ListSatelliteExtensionsResponseBodyExtensions) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *ListSatelliteExtensionsResponseBodyExtensions) SetCreateTime(v string) *ListSatelliteExtensionsResponseBodyExtensions {
	s.CreateTime = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensions) SetDefaultToolMode(v string) *ListSatelliteExtensionsResponseBodyExtensions {
	s.DefaultToolMode = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensions) SetDescription(v string) *ListSatelliteExtensionsResponseBodyExtensions {
	s.Description = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensions) SetDisplayName(v string) *ListSatelliteExtensionsResponseBodyExtensions {
	s.DisplayName = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensions) SetEnabled(v bool) *ListSatelliteExtensionsResponseBodyExtensions {
	s.Enabled = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensions) SetExtensionName(v string) *ListSatelliteExtensionsResponseBodyExtensions {
	s.ExtensionName = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensions) SetMcp(v *ListSatelliteExtensionsResponseBodyExtensionsMcp) *ListSatelliteExtensionsResponseBodyExtensions {
	s.Mcp = v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensions) SetState(v *ListSatelliteExtensionsResponseBodyExtensionsState) *ListSatelliteExtensionsResponseBodyExtensions {
	s.State = v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensions) SetToolPolicies(v []*ListSatelliteExtensionsResponseBodyExtensionsToolPolicies) *ListSatelliteExtensionsResponseBodyExtensions {
	s.ToolPolicies = v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensions) SetType(v string) *ListSatelliteExtensionsResponseBodyExtensions {
	s.Type = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensions) SetUpdateTime(v string) *ListSatelliteExtensionsResponseBodyExtensions {
	s.UpdateTime = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensions) Validate() error {
	if s.Mcp != nil {
		if err := s.Mcp.Validate(); err != nil {
			return err
		}
	}
	if s.State != nil {
		if err := s.State.Validate(); err != nil {
			return err
		}
	}
	if s.ToolPolicies != nil {
		for _, item := range s.ToolPolicies {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

type ListSatelliteExtensionsResponseBodyExtensionsMcp struct {
	// The authentication configuration for accessing the MCP server.
	Auth *ListSatelliteExtensionsResponseBodyExtensionsMcpAuth `json:"auth,omitempty" xml:"auth,omitempty" type:"Struct"`
	// The additional request headers added when connecting to the MCP server. The key is the request header name.
	//
	// example:
	//
	// {"X-Custom-Header":"example-value"}
	Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
	// The URL of the MCP server.
	//
	// example:
	//
	// https://mcp.example.com/mcp
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
}

func (s ListSatelliteExtensionsResponseBodyExtensionsMcp) String() string {
	return dara.Prettify(s)
}

func (s ListSatelliteExtensionsResponseBodyExtensionsMcp) GoString() string {
	return s.String()
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsMcp) GetAuth() *ListSatelliteExtensionsResponseBodyExtensionsMcpAuth {
	return s.Auth
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsMcp) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsMcp) GetUrl() *string {
	return s.Url
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsMcp) SetAuth(v *ListSatelliteExtensionsResponseBodyExtensionsMcpAuth) *ListSatelliteExtensionsResponseBodyExtensionsMcp {
	s.Auth = v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsMcp) SetHeaders(v map[string]*string) *ListSatelliteExtensionsResponseBodyExtensionsMcp {
	s.Headers = v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsMcp) SetUrl(v string) *ListSatelliteExtensionsResponseBodyExtensionsMcp {
	s.Url = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsMcp) Validate() error {
	if s.Auth != nil {
		if err := s.Auth.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListSatelliteExtensionsResponseBodyExtensionsMcpAuth struct {
	// The authentication information. The saved credentials are returned as-is.
	//
	// example:
	//
	// {"token":"example-token"}
	KeyInfo map[string]*string `json:"keyInfo,omitempty" xml:"keyInfo,omitempty"`
	// The authentication method. Valid values:
	//
	// - bearer: Bearer authentication.
	//
	// - basic: Basic authentication.
	//
	// example:
	//
	// bearer
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s ListSatelliteExtensionsResponseBodyExtensionsMcpAuth) String() string {
	return dara.Prettify(s)
}

func (s ListSatelliteExtensionsResponseBodyExtensionsMcpAuth) GoString() string {
	return s.String()
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsMcpAuth) GetKeyInfo() map[string]*string {
	return s.KeyInfo
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsMcpAuth) GetType() *string {
	return s.Type
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsMcpAuth) SetKeyInfo(v map[string]*string) *ListSatelliteExtensionsResponseBodyExtensionsMcpAuth {
	s.KeyInfo = v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsMcpAuth) SetType(v string) *ListSatelliteExtensionsResponseBodyExtensionsMcpAuth {
	s.Type = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsMcpAuth) Validate() error {
	return dara.Validate(s)
}

type ListSatelliteExtensionsResponseBodyExtensionsState struct {
	// The time when the tool catalog was last successfully read. The time is in ISO 8601 format (UTC) and accurate to seconds. The value is an empty string if the catalog has never been successfully read.
	//
	// example:
	//
	// 2026-10-13T08:04:58Z
	CatalogAt *string `json:"catalogAt,omitempty" xml:"catalogAt,omitempty"`
	// The error code. The value is an empty string if no error occurs.
	//
	// example:
	//
	// STARTUP_TIMEOUT
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message. The message is in English, up to 2 KiB in size, and credentials are replaced with ***. Callers should not parse the content. The value is an empty string if no error occurs.
	//
	// example:
	//
	// failed to connect to the MCP server: connection refused
	ErrorMessage *string `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	// The connection information of the MCP server. This information is for display purposes only.
	Mcp *ListSatelliteExtensionsResponseBodyExtensionsStateMcp `json:"mcp,omitempty" xml:"mcp,omitempty" type:"Struct"`
	// The skipped tools.
	SkippedTools []*ListSatelliteExtensionsResponseBodyExtensionsStateSkippedTools `json:"skippedTools,omitempty" xml:"skippedTools,omitempty" type:"Repeated"`
	// The current stage. Valid values:
	//
	// - CONFIG: The configuration stage.
	//
	// - START: The start stage.
	//
	// - INITIALIZE: The initialization stage.
	//
	// - LIST_TOOLS: The tool listing stage.
	//
	// When the status is STARTING, this field indicates the current stage. When the status is ERROR, this field indicates the failed stage. For other statuses, the value is an empty string.
	//
	// example:
	//
	// LIST_TOOLS
	Stage *string `json:"stage,omitempty" xml:"stage,omitempty"`
	// The running status. Valid values:
	//
	// - STARTING: The extension is connecting.
	//
	// - READY: The extension is ready.
	//
	// - ERROR: An error occurred.
	//
	// - DISABLED: The extension is disabled.
	//
	// - UNSUPPORTED_TYPE: The machine does not support the extension type.
	//
	// example:
	//
	// READY
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The tool catalog that was last successfully read. The catalog may be outdated if the status is not READY. Refer to catalogAt for the actual time.
	Tools []*ListSatelliteExtensionsResponseBodyExtensionsStateTools `json:"tools,omitempty" xml:"tools,omitempty" type:"Repeated"`
}

func (s ListSatelliteExtensionsResponseBodyExtensionsState) String() string {
	return dara.Prettify(s)
}

func (s ListSatelliteExtensionsResponseBodyExtensionsState) GoString() string {
	return s.String()
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsState) GetCatalogAt() *string {
	return s.CatalogAt
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsState) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsState) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsState) GetMcp() *ListSatelliteExtensionsResponseBodyExtensionsStateMcp {
	return s.Mcp
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsState) GetSkippedTools() []*ListSatelliteExtensionsResponseBodyExtensionsStateSkippedTools {
	return s.SkippedTools
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsState) GetStage() *string {
	return s.Stage
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsState) GetStatus() *string {
	return s.Status
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsState) GetTools() []*ListSatelliteExtensionsResponseBodyExtensionsStateTools {
	return s.Tools
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsState) SetCatalogAt(v string) *ListSatelliteExtensionsResponseBodyExtensionsState {
	s.CatalogAt = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsState) SetErrorCode(v string) *ListSatelliteExtensionsResponseBodyExtensionsState {
	s.ErrorCode = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsState) SetErrorMessage(v string) *ListSatelliteExtensionsResponseBodyExtensionsState {
	s.ErrorMessage = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsState) SetMcp(v *ListSatelliteExtensionsResponseBodyExtensionsStateMcp) *ListSatelliteExtensionsResponseBodyExtensionsState {
	s.Mcp = v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsState) SetSkippedTools(v []*ListSatelliteExtensionsResponseBodyExtensionsStateSkippedTools) *ListSatelliteExtensionsResponseBodyExtensionsState {
	s.SkippedTools = v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsState) SetStage(v string) *ListSatelliteExtensionsResponseBodyExtensionsState {
	s.Stage = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsState) SetStatus(v string) *ListSatelliteExtensionsResponseBodyExtensionsState {
	s.Status = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsState) SetTools(v []*ListSatelliteExtensionsResponseBodyExtensionsStateTools) *ListSatelliteExtensionsResponseBodyExtensionsState {
	s.Tools = v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsState) Validate() error {
	if s.Mcp != nil {
		if err := s.Mcp.Validate(); err != nil {
			return err
		}
	}
	if s.SkippedTools != nil {
		for _, item := range s.SkippedTools {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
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

type ListSatelliteExtensionsResponseBodyExtensionsStateMcp struct {
	// The actual MCP protocol version used.
	//
	// example:
	//
	// 2025-06-18
	ProtocolVersion *string `json:"protocolVersion,omitempty" xml:"protocolVersion,omitempty"`
	// The service information self-reported by the MCP server.
	ServerInfo *ListSatelliteExtensionsResponseBodyExtensionsStateMcpServerInfo `json:"serverInfo,omitempty" xml:"serverInfo,omitempty" type:"Struct"`
	// The actual transport method used. Valid values:
	//
	// - streamable-http: Streamable HTTP.
	//
	// - sse: Server-Sent Events.
	//
	// example:
	//
	// streamable-http
	Transport *string `json:"transport,omitempty" xml:"transport,omitempty"`
}

func (s ListSatelliteExtensionsResponseBodyExtensionsStateMcp) String() string {
	return dara.Prettify(s)
}

func (s ListSatelliteExtensionsResponseBodyExtensionsStateMcp) GoString() string {
	return s.String()
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsStateMcp) GetProtocolVersion() *string {
	return s.ProtocolVersion
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsStateMcp) GetServerInfo() *ListSatelliteExtensionsResponseBodyExtensionsStateMcpServerInfo {
	return s.ServerInfo
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsStateMcp) GetTransport() *string {
	return s.Transport
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsStateMcp) SetProtocolVersion(v string) *ListSatelliteExtensionsResponseBodyExtensionsStateMcp {
	s.ProtocolVersion = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsStateMcp) SetServerInfo(v *ListSatelliteExtensionsResponseBodyExtensionsStateMcpServerInfo) *ListSatelliteExtensionsResponseBodyExtensionsStateMcp {
	s.ServerInfo = v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsStateMcp) SetTransport(v string) *ListSatelliteExtensionsResponseBodyExtensionsStateMcp {
	s.Transport = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsStateMcp) Validate() error {
	if s.ServerInfo != nil {
		if err := s.ServerInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ListSatelliteExtensionsResponseBodyExtensionsStateMcpServerInfo struct {
	// The name of the MCP server.
	//
	// example:
	//
	// jira-mcp
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The version of the MCP server.
	//
	// example:
	//
	// 1.2.0
	Version *string `json:"version,omitempty" xml:"version,omitempty"`
}

func (s ListSatelliteExtensionsResponseBodyExtensionsStateMcpServerInfo) String() string {
	return dara.Prettify(s)
}

func (s ListSatelliteExtensionsResponseBodyExtensionsStateMcpServerInfo) GoString() string {
	return s.String()
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsStateMcpServerInfo) GetName() *string {
	return s.Name
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsStateMcpServerInfo) GetVersion() *string {
	return s.Version
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsStateMcpServerInfo) SetName(v string) *ListSatelliteExtensionsResponseBodyExtensionsStateMcpServerInfo {
	s.Name = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsStateMcpServerInfo) SetVersion(v string) *ListSatelliteExtensionsResponseBodyExtensionsStateMcpServerInfo {
	s.Version = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsStateMcpServerInfo) Validate() error {
	return dara.Validate(s)
}

type ListSatelliteExtensionsResponseBodyExtensionsStateSkippedTools struct {
	// The name of the tool.
	//
	// example:
	//
	// long_export
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The reason why the tool is not provided. Valid values:
	//
	// - TASK_REQUIRED: A task is required.
	//
	// - INVALID_X_MCP_HEADER: The X-MCP header is invalid.
	//
	// - DUPLICATE_NAME: The name is duplicated.
	//
	// - INVALID_NAME: The name is invalid.
	//
	// - TOO_LARGE: The tool is too large.
	//
	// example:
	//
	// TASK_REQUIRED
	Reason *string `json:"reason,omitempty" xml:"reason,omitempty"`
}

func (s ListSatelliteExtensionsResponseBodyExtensionsStateSkippedTools) String() string {
	return dara.Prettify(s)
}

func (s ListSatelliteExtensionsResponseBodyExtensionsStateSkippedTools) GoString() string {
	return s.String()
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsStateSkippedTools) GetName() *string {
	return s.Name
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsStateSkippedTools) GetReason() *string {
	return s.Reason
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsStateSkippedTools) SetName(v string) *ListSatelliteExtensionsResponseBodyExtensionsStateSkippedTools {
	s.Name = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsStateSkippedTools) SetReason(v string) *ListSatelliteExtensionsResponseBodyExtensionsStateSkippedTools {
	s.Reason = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsStateSkippedTools) Validate() error {
	return dara.Validate(s)
}

type ListSatelliteExtensionsResponseBodyExtensionsStateTools struct {
	// The effective mode of the tool. Valid values:
	//
	// - auto: Automatic mode.
	//
	// - hil: Human-in-the-loop mode.
	//
	// - disabled: Disabled mode.
	//
	// example:
	//
	// hil
	EffectiveMode *string `json:"effectiveMode,omitempty" xml:"effectiveMode,omitempty"`
	// The name of the tool.
	//
	// example:
	//
	// search_issues
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The tool definition, which is the JSON text of the MCP Tool object. Numbers should be preserved as-is during parsing.
	//
	// example:
	//
	// {"name":"search_issues","description":"Search issues.","inputSchema":{"type":"object"}}
	ToolJson *string `json:"toolJson,omitempty" xml:"toolJson,omitempty"`
}

func (s ListSatelliteExtensionsResponseBodyExtensionsStateTools) String() string {
	return dara.Prettify(s)
}

func (s ListSatelliteExtensionsResponseBodyExtensionsStateTools) GoString() string {
	return s.String()
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsStateTools) GetEffectiveMode() *string {
	return s.EffectiveMode
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsStateTools) GetName() *string {
	return s.Name
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsStateTools) GetToolJson() *string {
	return s.ToolJson
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsStateTools) SetEffectiveMode(v string) *ListSatelliteExtensionsResponseBodyExtensionsStateTools {
	s.EffectiveMode = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsStateTools) SetName(v string) *ListSatelliteExtensionsResponseBodyExtensionsStateTools {
	s.Name = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsStateTools) SetToolJson(v string) *ListSatelliteExtensionsResponseBodyExtensionsStateTools {
	s.ToolJson = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsStateTools) Validate() error {
	return dara.Validate(s)
}

type ListSatelliteExtensionsResponseBodyExtensionsToolPolicies struct {
	// The target mode for the tool. Valid values:
	//
	// - auto: Automatic mode.
	//
	// - hil: Human-in-the-loop mode.
	//
	// - disabled: Disabled mode.
	//
	// example:
	//
	// auto
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// The name of the tool.
	//
	// example:
	//
	// search_issues
	ToolName *string `json:"toolName,omitempty" xml:"toolName,omitempty"`
}

func (s ListSatelliteExtensionsResponseBodyExtensionsToolPolicies) String() string {
	return dara.Prettify(s)
}

func (s ListSatelliteExtensionsResponseBodyExtensionsToolPolicies) GoString() string {
	return s.String()
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsToolPolicies) GetMode() *string {
	return s.Mode
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsToolPolicies) GetToolName() *string {
	return s.ToolName
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsToolPolicies) SetMode(v string) *ListSatelliteExtensionsResponseBodyExtensionsToolPolicies {
	s.Mode = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsToolPolicies) SetToolName(v string) *ListSatelliteExtensionsResponseBodyExtensionsToolPolicies {
	s.ToolName = &v
	return s
}

func (s *ListSatelliteExtensionsResponseBodyExtensionsToolPolicies) Validate() error {
	return dara.Validate(s)
}
