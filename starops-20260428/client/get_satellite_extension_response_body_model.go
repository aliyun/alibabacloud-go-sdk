// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSatelliteExtensionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetAppliedConfigRevision(v int64) *GetSatelliteExtensionResponseBody
	GetAppliedConfigRevision() *int64
	SetConfigRevision(v int64) *GetSatelliteExtensionResponseBody
	GetConfigRevision() *int64
	SetExtension(v *GetSatelliteExtensionResponseBodyExtension) *GetSatelliteExtensionResponseBody
	GetExtension() *GetSatelliteExtensionResponseBodyExtension
	SetMachineId(v string) *GetSatelliteExtensionResponseBody
	GetMachineId() *string
	SetMachinePresence(v string) *GetSatelliteExtensionResponseBody
	GetMachinePresence() *string
	SetReportedAt(v string) *GetSatelliteExtensionResponseBody
	GetReportedAt() *string
	SetRequestId(v string) *GetSatelliteExtensionResponseBody
	GetRequestId() *string
	SetSyncStatus(v string) *GetSatelliteExtensionResponseBody
	GetSyncStatus() *string
}

type GetSatelliteExtensionResponseBody struct {
	// The applied configuration version last reported by the machine. The value is 0 if no report is received.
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
	// The configuration and runtime status of the extension.
	Extension *GetSatelliteExtensionResponseBodyExtension `json:"extension,omitempty" xml:"extension,omitempty" type:"Struct"`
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
	// - UNKNOWN: The status is unknown.
	//
	// The value is UNKNOWN if no machine is bound or the online status is temporarily unavailable. A machine may be offline even when the syncStatus is SYNCED, so you should also check this field.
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

func (s GetSatelliteExtensionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetSatelliteExtensionResponseBody) GoString() string {
	return s.String()
}

func (s *GetSatelliteExtensionResponseBody) GetAppliedConfigRevision() *int64 {
	return s.AppliedConfigRevision
}

func (s *GetSatelliteExtensionResponseBody) GetConfigRevision() *int64 {
	return s.ConfigRevision
}

func (s *GetSatelliteExtensionResponseBody) GetExtension() *GetSatelliteExtensionResponseBodyExtension {
	return s.Extension
}

func (s *GetSatelliteExtensionResponseBody) GetMachineId() *string {
	return s.MachineId
}

func (s *GetSatelliteExtensionResponseBody) GetMachinePresence() *string {
	return s.MachinePresence
}

func (s *GetSatelliteExtensionResponseBody) GetReportedAt() *string {
	return s.ReportedAt
}

func (s *GetSatelliteExtensionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetSatelliteExtensionResponseBody) GetSyncStatus() *string {
	return s.SyncStatus
}

func (s *GetSatelliteExtensionResponseBody) SetAppliedConfigRevision(v int64) *GetSatelliteExtensionResponseBody {
	s.AppliedConfigRevision = &v
	return s
}

func (s *GetSatelliteExtensionResponseBody) SetConfigRevision(v int64) *GetSatelliteExtensionResponseBody {
	s.ConfigRevision = &v
	return s
}

func (s *GetSatelliteExtensionResponseBody) SetExtension(v *GetSatelliteExtensionResponseBodyExtension) *GetSatelliteExtensionResponseBody {
	s.Extension = v
	return s
}

func (s *GetSatelliteExtensionResponseBody) SetMachineId(v string) *GetSatelliteExtensionResponseBody {
	s.MachineId = &v
	return s
}

func (s *GetSatelliteExtensionResponseBody) SetMachinePresence(v string) *GetSatelliteExtensionResponseBody {
	s.MachinePresence = &v
	return s
}

func (s *GetSatelliteExtensionResponseBody) SetReportedAt(v string) *GetSatelliteExtensionResponseBody {
	s.ReportedAt = &v
	return s
}

func (s *GetSatelliteExtensionResponseBody) SetRequestId(v string) *GetSatelliteExtensionResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetSatelliteExtensionResponseBody) SetSyncStatus(v string) *GetSatelliteExtensionResponseBody {
	s.SyncStatus = &v
	return s
}

func (s *GetSatelliteExtensionResponseBody) Validate() error {
	if s.Extension != nil {
		if err := s.Extension.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetSatelliteExtensionResponseBodyExtension struct {
	// The creation time. The time is in ISO 8601 format (UTC) and accurate to seconds.
	//
	// example:
	//
	// 2026-10-13T08:00:00Z
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The mode used for tools not listed in toolPolicies. Valid values:
	//
	// - auto: The automatic mode.
	//
	// - hil: The human-in-the-loop mode.
	//
	// - disabled: The disabled mode.
	//
	// example:
	//
	// disabled
	DefaultToolMode *string `json:"defaultToolMode,omitempty" xml:"defaultToolMode,omitempty"`
	// The description of the extension. The value is an empty string if it is not set.
	//
	// example:
	//
	// Internal Jira MCP service
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The display name. The value is an empty string if it is not set.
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
	Mcp *GetSatelliteExtensionResponseBodyExtensionMcp `json:"mcp,omitempty" xml:"mcp,omitempty" type:"Struct"`
	// The runtime status of the extension. This status is asynchronously reported by the machine and may lag behind the current configuration. To determine whether the current configuration is applied, check the appliedConfigRevision field. The value is an empty object if the machine has not reported the extension.
	State *GetSatelliteExtensionResponseBodyExtensionState `json:"state,omitempty" xml:"state,omitempty" type:"Struct"`
	// The mode settings for individual tools.
	ToolPolicies []*GetSatelliteExtensionResponseBodyExtensionToolPolicies `json:"toolPolicies,omitempty" xml:"toolPolicies,omitempty" type:"Repeated"`
	// The type of the extension. The current value is mcp.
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

func (s GetSatelliteExtensionResponseBodyExtension) String() string {
	return dara.Prettify(s)
}

func (s GetSatelliteExtensionResponseBodyExtension) GoString() string {
	return s.String()
}

func (s *GetSatelliteExtensionResponseBodyExtension) GetCreateTime() *string {
	return s.CreateTime
}

func (s *GetSatelliteExtensionResponseBodyExtension) GetDefaultToolMode() *string {
	return s.DefaultToolMode
}

func (s *GetSatelliteExtensionResponseBodyExtension) GetDescription() *string {
	return s.Description
}

func (s *GetSatelliteExtensionResponseBodyExtension) GetDisplayName() *string {
	return s.DisplayName
}

func (s *GetSatelliteExtensionResponseBodyExtension) GetEnabled() *bool {
	return s.Enabled
}

func (s *GetSatelliteExtensionResponseBodyExtension) GetExtensionName() *string {
	return s.ExtensionName
}

func (s *GetSatelliteExtensionResponseBodyExtension) GetMcp() *GetSatelliteExtensionResponseBodyExtensionMcp {
	return s.Mcp
}

func (s *GetSatelliteExtensionResponseBodyExtension) GetState() *GetSatelliteExtensionResponseBodyExtensionState {
	return s.State
}

func (s *GetSatelliteExtensionResponseBodyExtension) GetToolPolicies() []*GetSatelliteExtensionResponseBodyExtensionToolPolicies {
	return s.ToolPolicies
}

func (s *GetSatelliteExtensionResponseBodyExtension) GetType() *string {
	return s.Type
}

func (s *GetSatelliteExtensionResponseBodyExtension) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *GetSatelliteExtensionResponseBodyExtension) SetCreateTime(v string) *GetSatelliteExtensionResponseBodyExtension {
	s.CreateTime = &v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtension) SetDefaultToolMode(v string) *GetSatelliteExtensionResponseBodyExtension {
	s.DefaultToolMode = &v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtension) SetDescription(v string) *GetSatelliteExtensionResponseBodyExtension {
	s.Description = &v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtension) SetDisplayName(v string) *GetSatelliteExtensionResponseBodyExtension {
	s.DisplayName = &v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtension) SetEnabled(v bool) *GetSatelliteExtensionResponseBodyExtension {
	s.Enabled = &v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtension) SetExtensionName(v string) *GetSatelliteExtensionResponseBodyExtension {
	s.ExtensionName = &v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtension) SetMcp(v *GetSatelliteExtensionResponseBodyExtensionMcp) *GetSatelliteExtensionResponseBodyExtension {
	s.Mcp = v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtension) SetState(v *GetSatelliteExtensionResponseBodyExtensionState) *GetSatelliteExtensionResponseBodyExtension {
	s.State = v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtension) SetToolPolicies(v []*GetSatelliteExtensionResponseBodyExtensionToolPolicies) *GetSatelliteExtensionResponseBodyExtension {
	s.ToolPolicies = v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtension) SetType(v string) *GetSatelliteExtensionResponseBodyExtension {
	s.Type = &v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtension) SetUpdateTime(v string) *GetSatelliteExtensionResponseBodyExtension {
	s.UpdateTime = &v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtension) Validate() error {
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

type GetSatelliteExtensionResponseBodyExtensionMcp struct {
	// The authentication configuration for accessing the MCP server.
	Auth *GetSatelliteExtensionResponseBodyExtensionMcpAuth `json:"auth,omitempty" xml:"auth,omitempty" type:"Struct"`
	// The additional request headers used when connecting to the MCP server. The key is the request header name.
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

func (s GetSatelliteExtensionResponseBodyExtensionMcp) String() string {
	return dara.Prettify(s)
}

func (s GetSatelliteExtensionResponseBodyExtensionMcp) GoString() string {
	return s.String()
}

func (s *GetSatelliteExtensionResponseBodyExtensionMcp) GetAuth() *GetSatelliteExtensionResponseBodyExtensionMcpAuth {
	return s.Auth
}

func (s *GetSatelliteExtensionResponseBodyExtensionMcp) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetSatelliteExtensionResponseBodyExtensionMcp) GetUrl() *string {
	return s.Url
}

func (s *GetSatelliteExtensionResponseBodyExtensionMcp) SetAuth(v *GetSatelliteExtensionResponseBodyExtensionMcpAuth) *GetSatelliteExtensionResponseBodyExtensionMcp {
	s.Auth = v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtensionMcp) SetHeaders(v map[string]*string) *GetSatelliteExtensionResponseBodyExtensionMcp {
	s.Headers = v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtensionMcp) SetUrl(v string) *GetSatelliteExtensionResponseBodyExtensionMcp {
	s.Url = &v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtensionMcp) Validate() error {
	if s.Auth != nil {
		if err := s.Auth.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetSatelliteExtensionResponseBodyExtensionMcpAuth struct {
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

func (s GetSatelliteExtensionResponseBodyExtensionMcpAuth) String() string {
	return dara.Prettify(s)
}

func (s GetSatelliteExtensionResponseBodyExtensionMcpAuth) GoString() string {
	return s.String()
}

func (s *GetSatelliteExtensionResponseBodyExtensionMcpAuth) GetKeyInfo() map[string]*string {
	return s.KeyInfo
}

func (s *GetSatelliteExtensionResponseBodyExtensionMcpAuth) GetType() *string {
	return s.Type
}

func (s *GetSatelliteExtensionResponseBodyExtensionMcpAuth) SetKeyInfo(v map[string]*string) *GetSatelliteExtensionResponseBodyExtensionMcpAuth {
	s.KeyInfo = v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtensionMcpAuth) SetType(v string) *GetSatelliteExtensionResponseBodyExtensionMcpAuth {
	s.Type = &v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtensionMcpAuth) Validate() error {
	return dara.Validate(s)
}

type GetSatelliteExtensionResponseBodyExtensionState struct {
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
	Mcp *GetSatelliteExtensionResponseBodyExtensionStateMcp `json:"mcp,omitempty" xml:"mcp,omitempty" type:"Struct"`
	// The tools that are not provided.
	SkippedTools []*GetSatelliteExtensionResponseBodyExtensionStateSkippedTools `json:"skippedTools,omitempty" xml:"skippedTools,omitempty" type:"Repeated"`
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
	// When the status is STARTING, this field indicates the current stage. When the status is ERROR, this field indicates the stage where the failure occurred. In other states, the value is an empty string.
	//
	// example:
	//
	// LIST_TOOLS
	Stage *string `json:"stage,omitempty" xml:"stage,omitempty"`
	// The runtime status. Valid values:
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
	// The tool catalog that was last successfully read. The catalog may be outdated if the status is not READY. Refer to the catalogAt field for the exact time.
	Tools []*GetSatelliteExtensionResponseBodyExtensionStateTools `json:"tools,omitempty" xml:"tools,omitempty" type:"Repeated"`
}

func (s GetSatelliteExtensionResponseBodyExtensionState) String() string {
	return dara.Prettify(s)
}

func (s GetSatelliteExtensionResponseBodyExtensionState) GoString() string {
	return s.String()
}

func (s *GetSatelliteExtensionResponseBodyExtensionState) GetCatalogAt() *string {
	return s.CatalogAt
}

func (s *GetSatelliteExtensionResponseBodyExtensionState) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *GetSatelliteExtensionResponseBodyExtensionState) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *GetSatelliteExtensionResponseBodyExtensionState) GetMcp() *GetSatelliteExtensionResponseBodyExtensionStateMcp {
	return s.Mcp
}

func (s *GetSatelliteExtensionResponseBodyExtensionState) GetSkippedTools() []*GetSatelliteExtensionResponseBodyExtensionStateSkippedTools {
	return s.SkippedTools
}

func (s *GetSatelliteExtensionResponseBodyExtensionState) GetStage() *string {
	return s.Stage
}

func (s *GetSatelliteExtensionResponseBodyExtensionState) GetStatus() *string {
	return s.Status
}

func (s *GetSatelliteExtensionResponseBodyExtensionState) GetTools() []*GetSatelliteExtensionResponseBodyExtensionStateTools {
	return s.Tools
}

func (s *GetSatelliteExtensionResponseBodyExtensionState) SetCatalogAt(v string) *GetSatelliteExtensionResponseBodyExtensionState {
	s.CatalogAt = &v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtensionState) SetErrorCode(v string) *GetSatelliteExtensionResponseBodyExtensionState {
	s.ErrorCode = &v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtensionState) SetErrorMessage(v string) *GetSatelliteExtensionResponseBodyExtensionState {
	s.ErrorMessage = &v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtensionState) SetMcp(v *GetSatelliteExtensionResponseBodyExtensionStateMcp) *GetSatelliteExtensionResponseBodyExtensionState {
	s.Mcp = v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtensionState) SetSkippedTools(v []*GetSatelliteExtensionResponseBodyExtensionStateSkippedTools) *GetSatelliteExtensionResponseBodyExtensionState {
	s.SkippedTools = v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtensionState) SetStage(v string) *GetSatelliteExtensionResponseBodyExtensionState {
	s.Stage = &v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtensionState) SetStatus(v string) *GetSatelliteExtensionResponseBodyExtensionState {
	s.Status = &v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtensionState) SetTools(v []*GetSatelliteExtensionResponseBodyExtensionStateTools) *GetSatelliteExtensionResponseBodyExtensionState {
	s.Tools = v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtensionState) Validate() error {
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

type GetSatelliteExtensionResponseBodyExtensionStateMcp struct {
	// The actual MCP protocol version used.
	//
	// example:
	//
	// 2025-06-18
	ProtocolVersion *string `json:"protocolVersion,omitempty" xml:"protocolVersion,omitempty"`
	// The service information self-reported by the MCP server.
	ServerInfo *GetSatelliteExtensionResponseBodyExtensionStateMcpServerInfo `json:"serverInfo,omitempty" xml:"serverInfo,omitempty" type:"Struct"`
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

func (s GetSatelliteExtensionResponseBodyExtensionStateMcp) String() string {
	return dara.Prettify(s)
}

func (s GetSatelliteExtensionResponseBodyExtensionStateMcp) GoString() string {
	return s.String()
}

func (s *GetSatelliteExtensionResponseBodyExtensionStateMcp) GetProtocolVersion() *string {
	return s.ProtocolVersion
}

func (s *GetSatelliteExtensionResponseBodyExtensionStateMcp) GetServerInfo() *GetSatelliteExtensionResponseBodyExtensionStateMcpServerInfo {
	return s.ServerInfo
}

func (s *GetSatelliteExtensionResponseBodyExtensionStateMcp) GetTransport() *string {
	return s.Transport
}

func (s *GetSatelliteExtensionResponseBodyExtensionStateMcp) SetProtocolVersion(v string) *GetSatelliteExtensionResponseBodyExtensionStateMcp {
	s.ProtocolVersion = &v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtensionStateMcp) SetServerInfo(v *GetSatelliteExtensionResponseBodyExtensionStateMcpServerInfo) *GetSatelliteExtensionResponseBodyExtensionStateMcp {
	s.ServerInfo = v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtensionStateMcp) SetTransport(v string) *GetSatelliteExtensionResponseBodyExtensionStateMcp {
	s.Transport = &v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtensionStateMcp) Validate() error {
	if s.ServerInfo != nil {
		if err := s.ServerInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type GetSatelliteExtensionResponseBodyExtensionStateMcpServerInfo struct {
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

func (s GetSatelliteExtensionResponseBodyExtensionStateMcpServerInfo) String() string {
	return dara.Prettify(s)
}

func (s GetSatelliteExtensionResponseBodyExtensionStateMcpServerInfo) GoString() string {
	return s.String()
}

func (s *GetSatelliteExtensionResponseBodyExtensionStateMcpServerInfo) GetName() *string {
	return s.Name
}

func (s *GetSatelliteExtensionResponseBodyExtensionStateMcpServerInfo) GetVersion() *string {
	return s.Version
}

func (s *GetSatelliteExtensionResponseBodyExtensionStateMcpServerInfo) SetName(v string) *GetSatelliteExtensionResponseBodyExtensionStateMcpServerInfo {
	s.Name = &v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtensionStateMcpServerInfo) SetVersion(v string) *GetSatelliteExtensionResponseBodyExtensionStateMcpServerInfo {
	s.Version = &v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtensionStateMcpServerInfo) Validate() error {
	return dara.Validate(s)
}

type GetSatelliteExtensionResponseBodyExtensionStateSkippedTools struct {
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

func (s GetSatelliteExtensionResponseBodyExtensionStateSkippedTools) String() string {
	return dara.Prettify(s)
}

func (s GetSatelliteExtensionResponseBodyExtensionStateSkippedTools) GoString() string {
	return s.String()
}

func (s *GetSatelliteExtensionResponseBodyExtensionStateSkippedTools) GetName() *string {
	return s.Name
}

func (s *GetSatelliteExtensionResponseBodyExtensionStateSkippedTools) GetReason() *string {
	return s.Reason
}

func (s *GetSatelliteExtensionResponseBodyExtensionStateSkippedTools) SetName(v string) *GetSatelliteExtensionResponseBodyExtensionStateSkippedTools {
	s.Name = &v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtensionStateSkippedTools) SetReason(v string) *GetSatelliteExtensionResponseBodyExtensionStateSkippedTools {
	s.Reason = &v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtensionStateSkippedTools) Validate() error {
	return dara.Validate(s)
}

type GetSatelliteExtensionResponseBodyExtensionStateTools struct {
	// The effective mode of the tool. Valid values:
	//
	// - auto: The automatic mode.
	//
	// - hil: The human-in-the-loop mode.
	//
	// - disabled: The disabled mode.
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
	// The tool definition, which is the JSON text of the MCP Tool object. Preserve the original numbers when parsing.
	//
	// example:
	//
	// {"name":"search_issues","description":"Search issues.","inputSchema":{"type":"object"}}
	ToolJson *string `json:"toolJson,omitempty" xml:"toolJson,omitempty"`
}

func (s GetSatelliteExtensionResponseBodyExtensionStateTools) String() string {
	return dara.Prettify(s)
}

func (s GetSatelliteExtensionResponseBodyExtensionStateTools) GoString() string {
	return s.String()
}

func (s *GetSatelliteExtensionResponseBodyExtensionStateTools) GetEffectiveMode() *string {
	return s.EffectiveMode
}

func (s *GetSatelliteExtensionResponseBodyExtensionStateTools) GetName() *string {
	return s.Name
}

func (s *GetSatelliteExtensionResponseBodyExtensionStateTools) GetToolJson() *string {
	return s.ToolJson
}

func (s *GetSatelliteExtensionResponseBodyExtensionStateTools) SetEffectiveMode(v string) *GetSatelliteExtensionResponseBodyExtensionStateTools {
	s.EffectiveMode = &v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtensionStateTools) SetName(v string) *GetSatelliteExtensionResponseBodyExtensionStateTools {
	s.Name = &v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtensionStateTools) SetToolJson(v string) *GetSatelliteExtensionResponseBodyExtensionStateTools {
	s.ToolJson = &v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtensionStateTools) Validate() error {
	return dara.Validate(s)
}

type GetSatelliteExtensionResponseBodyExtensionToolPolicies struct {
	// The target mode for the tool. Valid values:
	//
	// - auto: The automatic mode.
	//
	// - hil: The human-in-the-loop mode.
	//
	// - disabled: The disabled mode.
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

func (s GetSatelliteExtensionResponseBodyExtensionToolPolicies) String() string {
	return dara.Prettify(s)
}

func (s GetSatelliteExtensionResponseBodyExtensionToolPolicies) GoString() string {
	return s.String()
}

func (s *GetSatelliteExtensionResponseBodyExtensionToolPolicies) GetMode() *string {
	return s.Mode
}

func (s *GetSatelliteExtensionResponseBodyExtensionToolPolicies) GetToolName() *string {
	return s.ToolName
}

func (s *GetSatelliteExtensionResponseBodyExtensionToolPolicies) SetMode(v string) *GetSatelliteExtensionResponseBodyExtensionToolPolicies {
	s.Mode = &v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtensionToolPolicies) SetToolName(v string) *GetSatelliteExtensionResponseBodyExtensionToolPolicies {
	s.ToolName = &v
	return s
}

func (s *GetSatelliteExtensionResponseBodyExtensionToolPolicies) Validate() error {
	return dara.Validate(s)
}
