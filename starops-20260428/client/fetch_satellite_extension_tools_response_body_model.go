// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iFetchSatelliteExtensionToolsResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetErrorCode(v string) *FetchSatelliteExtensionToolsResponseBody
	GetErrorCode() *string
	SetErrorMessage(v string) *FetchSatelliteExtensionToolsResponseBody
	GetErrorMessage() *string
	SetMachineId(v string) *FetchSatelliteExtensionToolsResponseBody
	GetMachineId() *string
	SetMcp(v *FetchSatelliteExtensionToolsResponseBodyMcp) *FetchSatelliteExtensionToolsResponseBody
	GetMcp() *FetchSatelliteExtensionToolsResponseBodyMcp
	SetRequestId(v string) *FetchSatelliteExtensionToolsResponseBody
	GetRequestId() *string
	SetSkippedTools(v []*FetchSatelliteExtensionToolsResponseBodySkippedTools) *FetchSatelliteExtensionToolsResponseBody
	GetSkippedTools() []*FetchSatelliteExtensionToolsResponseBodySkippedTools
	SetStage(v string) *FetchSatelliteExtensionToolsResponseBody
	GetStage() *string
	SetStatus(v string) *FetchSatelliteExtensionToolsResponseBody
	GetStatus() *string
	SetTools(v []*FetchSatelliteExtensionToolsResponseBodyTools) *FetchSatelliteExtensionToolsResponseBody
	GetTools() []*FetchSatelliteExtensionToolsResponseBodyTools
}

type FetchSatelliteExtensionToolsResponseBody struct {
	// The error code. Examples: STARTUP_TIMEOUT (retrieval timed out), FETCH_BUSY (too many ongoing retrievals on the machine). If the retrieval is successful, an empty string is returned.
	//
	// example:
	//
	// STARTUP_TIMEOUT
	ErrorCode *string `json:"errorCode,omitempty" xml:"errorCode,omitempty"`
	// The error message. It is an English technical message of up to 2 KiB in size, in which credentials are replaced with ***. Callers must not parse its content. If the retrieval is successful, an empty string is returned.
	//
	// example:
	//
	// failed to connect to the MCP server: connection refused
	ErrorMessage *string `json:"errorMessage,omitempty" xml:"errorMessage,omitempty"`
	// The ID of the machine that performs the retrieval.
	//
	// example:
	//
	// c-0123456789abcdef
	MachineId *string `json:"machineId,omitempty" xml:"machineId,omitempty"`
	// The connection information of the MCP server, which is for display purposes only.
	Mcp *FetchSatelliteExtensionToolsResponseBodyMcp `json:"mcp,omitempty" xml:"mcp,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 0E5B3C2A-1D4F-4A6B-8C9D-7E1F2A3B4C5D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// The tools that are not provided.
	SkippedTools []*FetchSatelliteExtensionToolsResponseBodySkippedTools `json:"skippedTools,omitempty" xml:"skippedTools,omitempty" type:"Repeated"`
	// The stage where the failure occurred. Valid values: CONFIG, START, INITIALIZE, LIST_TOOLS. If the retrieval is successful, an empty string is returned.
	//
	// example:
	//
	// INITIALIZE
	Stage *string `json:"stage,omitempty" xml:"stage,omitempty"`
	// The retrieval result. Valid values: READY (retrieval succeeded), ERROR (retrieval failed), UNSUPPORTED_TYPE (the machine does not support the extension type). Failures on the MCP server side, such as connection or authentication failures, are returned in this field while the HTTP status code remains 200.
	//
	// example:
	//
	// READY
	Status *string `json:"status,omitempty" xml:"status,omitempty"`
	// The retrieved tool catalog. If the retrieval fails, an empty array is returned.
	Tools []*FetchSatelliteExtensionToolsResponseBodyTools `json:"tools,omitempty" xml:"tools,omitempty" type:"Repeated"`
}

func (s FetchSatelliteExtensionToolsResponseBody) String() string {
	return dara.Prettify(s)
}

func (s FetchSatelliteExtensionToolsResponseBody) GoString() string {
	return s.String()
}

func (s *FetchSatelliteExtensionToolsResponseBody) GetErrorCode() *string {
	return s.ErrorCode
}

func (s *FetchSatelliteExtensionToolsResponseBody) GetErrorMessage() *string {
	return s.ErrorMessage
}

func (s *FetchSatelliteExtensionToolsResponseBody) GetMachineId() *string {
	return s.MachineId
}

func (s *FetchSatelliteExtensionToolsResponseBody) GetMcp() *FetchSatelliteExtensionToolsResponseBodyMcp {
	return s.Mcp
}

func (s *FetchSatelliteExtensionToolsResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *FetchSatelliteExtensionToolsResponseBody) GetSkippedTools() []*FetchSatelliteExtensionToolsResponseBodySkippedTools {
	return s.SkippedTools
}

func (s *FetchSatelliteExtensionToolsResponseBody) GetStage() *string {
	return s.Stage
}

func (s *FetchSatelliteExtensionToolsResponseBody) GetStatus() *string {
	return s.Status
}

func (s *FetchSatelliteExtensionToolsResponseBody) GetTools() []*FetchSatelliteExtensionToolsResponseBodyTools {
	return s.Tools
}

func (s *FetchSatelliteExtensionToolsResponseBody) SetErrorCode(v string) *FetchSatelliteExtensionToolsResponseBody {
	s.ErrorCode = &v
	return s
}

func (s *FetchSatelliteExtensionToolsResponseBody) SetErrorMessage(v string) *FetchSatelliteExtensionToolsResponseBody {
	s.ErrorMessage = &v
	return s
}

func (s *FetchSatelliteExtensionToolsResponseBody) SetMachineId(v string) *FetchSatelliteExtensionToolsResponseBody {
	s.MachineId = &v
	return s
}

func (s *FetchSatelliteExtensionToolsResponseBody) SetMcp(v *FetchSatelliteExtensionToolsResponseBodyMcp) *FetchSatelliteExtensionToolsResponseBody {
	s.Mcp = v
	return s
}

func (s *FetchSatelliteExtensionToolsResponseBody) SetRequestId(v string) *FetchSatelliteExtensionToolsResponseBody {
	s.RequestId = &v
	return s
}

func (s *FetchSatelliteExtensionToolsResponseBody) SetSkippedTools(v []*FetchSatelliteExtensionToolsResponseBodySkippedTools) *FetchSatelliteExtensionToolsResponseBody {
	s.SkippedTools = v
	return s
}

func (s *FetchSatelliteExtensionToolsResponseBody) SetStage(v string) *FetchSatelliteExtensionToolsResponseBody {
	s.Stage = &v
	return s
}

func (s *FetchSatelliteExtensionToolsResponseBody) SetStatus(v string) *FetchSatelliteExtensionToolsResponseBody {
	s.Status = &v
	return s
}

func (s *FetchSatelliteExtensionToolsResponseBody) SetTools(v []*FetchSatelliteExtensionToolsResponseBodyTools) *FetchSatelliteExtensionToolsResponseBody {
	s.Tools = v
	return s
}

func (s *FetchSatelliteExtensionToolsResponseBody) Validate() error {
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

type FetchSatelliteExtensionToolsResponseBodyMcp struct {
	// The MCP protocol version actually used.
	//
	// example:
	//
	// 2025-06-18
	ProtocolVersion *string `json:"protocolVersion,omitempty" xml:"protocolVersion,omitempty"`
	// The service information self-reported by the MCP server.
	ServerInfo *FetchSatelliteExtensionToolsResponseBodyMcpServerInfo `json:"serverInfo,omitempty" xml:"serverInfo,omitempty" type:"Struct"`
	// The transport method actually used. Valid values: streamable-http, sse.
	//
	// example:
	//
	// streamable-http
	Transport *string `json:"transport,omitempty" xml:"transport,omitempty"`
}

func (s FetchSatelliteExtensionToolsResponseBodyMcp) String() string {
	return dara.Prettify(s)
}

func (s FetchSatelliteExtensionToolsResponseBodyMcp) GoString() string {
	return s.String()
}

func (s *FetchSatelliteExtensionToolsResponseBodyMcp) GetProtocolVersion() *string {
	return s.ProtocolVersion
}

func (s *FetchSatelliteExtensionToolsResponseBodyMcp) GetServerInfo() *FetchSatelliteExtensionToolsResponseBodyMcpServerInfo {
	return s.ServerInfo
}

func (s *FetchSatelliteExtensionToolsResponseBodyMcp) GetTransport() *string {
	return s.Transport
}

func (s *FetchSatelliteExtensionToolsResponseBodyMcp) SetProtocolVersion(v string) *FetchSatelliteExtensionToolsResponseBodyMcp {
	s.ProtocolVersion = &v
	return s
}

func (s *FetchSatelliteExtensionToolsResponseBodyMcp) SetServerInfo(v *FetchSatelliteExtensionToolsResponseBodyMcpServerInfo) *FetchSatelliteExtensionToolsResponseBodyMcp {
	s.ServerInfo = v
	return s
}

func (s *FetchSatelliteExtensionToolsResponseBodyMcp) SetTransport(v string) *FetchSatelliteExtensionToolsResponseBodyMcp {
	s.Transport = &v
	return s
}

func (s *FetchSatelliteExtensionToolsResponseBodyMcp) Validate() error {
	if s.ServerInfo != nil {
		if err := s.ServerInfo.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type FetchSatelliteExtensionToolsResponseBodyMcpServerInfo struct {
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

func (s FetchSatelliteExtensionToolsResponseBodyMcpServerInfo) String() string {
	return dara.Prettify(s)
}

func (s FetchSatelliteExtensionToolsResponseBodyMcpServerInfo) GoString() string {
	return s.String()
}

func (s *FetchSatelliteExtensionToolsResponseBodyMcpServerInfo) GetName() *string {
	return s.Name
}

func (s *FetchSatelliteExtensionToolsResponseBodyMcpServerInfo) GetVersion() *string {
	return s.Version
}

func (s *FetchSatelliteExtensionToolsResponseBodyMcpServerInfo) SetName(v string) *FetchSatelliteExtensionToolsResponseBodyMcpServerInfo {
	s.Name = &v
	return s
}

func (s *FetchSatelliteExtensionToolsResponseBodyMcpServerInfo) SetVersion(v string) *FetchSatelliteExtensionToolsResponseBodyMcpServerInfo {
	s.Version = &v
	return s
}

func (s *FetchSatelliteExtensionToolsResponseBodyMcpServerInfo) Validate() error {
	return dara.Validate(s)
}

type FetchSatelliteExtensionToolsResponseBodySkippedTools struct {
	// The name of the tool.
	//
	// example:
	//
	// long_export
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The reason why the tool is not provided. Valid values: TASK_REQUIRED, INVALID_X_MCP_HEADER, DUPLICATE_NAME, INVALID_NAME, TOO_LARGE.
	//
	// example:
	//
	// TASK_REQUIRED
	Reason *string `json:"reason,omitempty" xml:"reason,omitempty"`
}

func (s FetchSatelliteExtensionToolsResponseBodySkippedTools) String() string {
	return dara.Prettify(s)
}

func (s FetchSatelliteExtensionToolsResponseBodySkippedTools) GoString() string {
	return s.String()
}

func (s *FetchSatelliteExtensionToolsResponseBodySkippedTools) GetName() *string {
	return s.Name
}

func (s *FetchSatelliteExtensionToolsResponseBodySkippedTools) GetReason() *string {
	return s.Reason
}

func (s *FetchSatelliteExtensionToolsResponseBodySkippedTools) SetName(v string) *FetchSatelliteExtensionToolsResponseBodySkippedTools {
	s.Name = &v
	return s
}

func (s *FetchSatelliteExtensionToolsResponseBodySkippedTools) SetReason(v string) *FetchSatelliteExtensionToolsResponseBodySkippedTools {
	s.Reason = &v
	return s
}

func (s *FetchSatelliteExtensionToolsResponseBodySkippedTools) Validate() error {
	return dara.Validate(s)
}

type FetchSatelliteExtensionToolsResponseBodyTools struct {
	// The name of the tool.
	//
	// example:
	//
	// search_issues
	Name *string `json:"name,omitempty" xml:"name,omitempty"`
	// The tool definition in the JSON text format of the MCP Tool object. Original numbers must be preserved during parsing.
	//
	// example:
	//
	// {"name":"search_issues","description":"Search issues.","inputSchema":{"type":"object"}}
	ToolJson *string `json:"toolJson,omitempty" xml:"toolJson,omitempty"`
}

func (s FetchSatelliteExtensionToolsResponseBodyTools) String() string {
	return dara.Prettify(s)
}

func (s FetchSatelliteExtensionToolsResponseBodyTools) GoString() string {
	return s.String()
}

func (s *FetchSatelliteExtensionToolsResponseBodyTools) GetName() *string {
	return s.Name
}

func (s *FetchSatelliteExtensionToolsResponseBodyTools) GetToolJson() *string {
	return s.ToolJson
}

func (s *FetchSatelliteExtensionToolsResponseBodyTools) SetName(v string) *FetchSatelliteExtensionToolsResponseBodyTools {
	s.Name = &v
	return s
}

func (s *FetchSatelliteExtensionToolsResponseBodyTools) SetToolJson(v string) *FetchSatelliteExtensionToolsResponseBodyTools {
	s.ToolJson = &v
	return s
}

func (s *FetchSatelliteExtensionToolsResponseBodyTools) Validate() error {
	return dara.Validate(s)
}
