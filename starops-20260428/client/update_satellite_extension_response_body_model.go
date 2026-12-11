// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSatelliteExtensionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetConfigRevision(v int64) *UpdateSatelliteExtensionResponseBody
	GetConfigRevision() *int64
	SetExtension(v *UpdateSatelliteExtensionResponseBodyExtension) *UpdateSatelliteExtensionResponseBody
	GetExtension() *UpdateSatelliteExtensionResponseBodyExtension
	SetRequestId(v string) *UpdateSatelliteExtensionResponseBody
	GetRequestId() *string
}

type UpdateSatelliteExtensionResponseBody struct {
	// The version of the updated extension configuration. You can compare this version with the appliedConfigRevision returned by GetSatelliteExtension to determine whether the machine has applied the configuration.
	//
	// example:
	//
	// 8
	ConfigRevision *int64 `json:"configRevision,omitempty" xml:"configRevision,omitempty"`
	// The updated extension configuration, excluding the running status.
	Extension *UpdateSatelliteExtensionResponseBodyExtension `json:"extension,omitempty" xml:"extension,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 0E5B3C2A-1D4F-4A6B-8C9D-7E1F2A3B4C5D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s UpdateSatelliteExtensionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s UpdateSatelliteExtensionResponseBody) GoString() string {
	return s.String()
}

func (s *UpdateSatelliteExtensionResponseBody) GetConfigRevision() *int64 {
	return s.ConfigRevision
}

func (s *UpdateSatelliteExtensionResponseBody) GetExtension() *UpdateSatelliteExtensionResponseBodyExtension {
	return s.Extension
}

func (s *UpdateSatelliteExtensionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *UpdateSatelliteExtensionResponseBody) SetConfigRevision(v int64) *UpdateSatelliteExtensionResponseBody {
	s.ConfigRevision = &v
	return s
}

func (s *UpdateSatelliteExtensionResponseBody) SetExtension(v *UpdateSatelliteExtensionResponseBodyExtension) *UpdateSatelliteExtensionResponseBody {
	s.Extension = v
	return s
}

func (s *UpdateSatelliteExtensionResponseBody) SetRequestId(v string) *UpdateSatelliteExtensionResponseBody {
	s.RequestId = &v
	return s
}

func (s *UpdateSatelliteExtensionResponseBody) Validate() error {
	if s.Extension != nil {
		if err := s.Extension.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateSatelliteExtensionResponseBodyExtension struct {
	// The creation time. The time is in ISO 8601 format (UTC) and accurate to seconds.
	//
	// example:
	//
	// 2026-10-13T08:00:00Z
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The mode used for tools that are not listed in toolPolicies. Valid values: auto, hil, and disabled.
	//
	// example:
	//
	// disabled
	DefaultToolMode *string `json:"defaultToolMode,omitempty" xml:"defaultToolMode,omitempty"`
	// The description of the extension. If not set, the value is an empty string.
	//
	// example:
	//
	// Internal Jira MCP service
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The display name. If not set, the value is an empty string.
	//
	// example:
	//
	// Jira
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// Indicates whether the extension is enabled.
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
	Mcp *UpdateSatelliteExtensionResponseBodyExtensionMcp `json:"mcp,omitempty" xml:"mcp,omitempty" type:"Struct"`
	// The mode settings for an individual tool.
	ToolPolicies []*UpdateSatelliteExtensionResponseBodyExtensionToolPolicies `json:"toolPolicies,omitempty" xml:"toolPolicies,omitempty" type:"Repeated"`
	// The type of the extension. Currently, the value is mcp.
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

func (s UpdateSatelliteExtensionResponseBodyExtension) String() string {
	return dara.Prettify(s)
}

func (s UpdateSatelliteExtensionResponseBodyExtension) GoString() string {
	return s.String()
}

func (s *UpdateSatelliteExtensionResponseBodyExtension) GetCreateTime() *string {
	return s.CreateTime
}

func (s *UpdateSatelliteExtensionResponseBodyExtension) GetDefaultToolMode() *string {
	return s.DefaultToolMode
}

func (s *UpdateSatelliteExtensionResponseBodyExtension) GetDescription() *string {
	return s.Description
}

func (s *UpdateSatelliteExtensionResponseBodyExtension) GetDisplayName() *string {
	return s.DisplayName
}

func (s *UpdateSatelliteExtensionResponseBodyExtension) GetEnabled() *bool {
	return s.Enabled
}

func (s *UpdateSatelliteExtensionResponseBodyExtension) GetExtensionName() *string {
	return s.ExtensionName
}

func (s *UpdateSatelliteExtensionResponseBodyExtension) GetMcp() *UpdateSatelliteExtensionResponseBodyExtensionMcp {
	return s.Mcp
}

func (s *UpdateSatelliteExtensionResponseBodyExtension) GetToolPolicies() []*UpdateSatelliteExtensionResponseBodyExtensionToolPolicies {
	return s.ToolPolicies
}

func (s *UpdateSatelliteExtensionResponseBodyExtension) GetType() *string {
	return s.Type
}

func (s *UpdateSatelliteExtensionResponseBodyExtension) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *UpdateSatelliteExtensionResponseBodyExtension) SetCreateTime(v string) *UpdateSatelliteExtensionResponseBodyExtension {
	s.CreateTime = &v
	return s
}

func (s *UpdateSatelliteExtensionResponseBodyExtension) SetDefaultToolMode(v string) *UpdateSatelliteExtensionResponseBodyExtension {
	s.DefaultToolMode = &v
	return s
}

func (s *UpdateSatelliteExtensionResponseBodyExtension) SetDescription(v string) *UpdateSatelliteExtensionResponseBodyExtension {
	s.Description = &v
	return s
}

func (s *UpdateSatelliteExtensionResponseBodyExtension) SetDisplayName(v string) *UpdateSatelliteExtensionResponseBodyExtension {
	s.DisplayName = &v
	return s
}

func (s *UpdateSatelliteExtensionResponseBodyExtension) SetEnabled(v bool) *UpdateSatelliteExtensionResponseBodyExtension {
	s.Enabled = &v
	return s
}

func (s *UpdateSatelliteExtensionResponseBodyExtension) SetExtensionName(v string) *UpdateSatelliteExtensionResponseBodyExtension {
	s.ExtensionName = &v
	return s
}

func (s *UpdateSatelliteExtensionResponseBodyExtension) SetMcp(v *UpdateSatelliteExtensionResponseBodyExtensionMcp) *UpdateSatelliteExtensionResponseBodyExtension {
	s.Mcp = v
	return s
}

func (s *UpdateSatelliteExtensionResponseBodyExtension) SetToolPolicies(v []*UpdateSatelliteExtensionResponseBodyExtensionToolPolicies) *UpdateSatelliteExtensionResponseBodyExtension {
	s.ToolPolicies = v
	return s
}

func (s *UpdateSatelliteExtensionResponseBodyExtension) SetType(v string) *UpdateSatelliteExtensionResponseBodyExtension {
	s.Type = &v
	return s
}

func (s *UpdateSatelliteExtensionResponseBodyExtension) SetUpdateTime(v string) *UpdateSatelliteExtensionResponseBodyExtension {
	s.UpdateTime = &v
	return s
}

func (s *UpdateSatelliteExtensionResponseBodyExtension) Validate() error {
	if s.Mcp != nil {
		if err := s.Mcp.Validate(); err != nil {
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

type UpdateSatelliteExtensionResponseBodyExtensionMcp struct {
	// The authentication configuration for accessing the MCP server.
	Auth *UpdateSatelliteExtensionResponseBodyExtensionMcpAuth `json:"auth,omitempty" xml:"auth,omitempty" type:"Struct"`
	// The additional request headers used when connecting to the MCP server. The key is the header name.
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

func (s UpdateSatelliteExtensionResponseBodyExtensionMcp) String() string {
	return dara.Prettify(s)
}

func (s UpdateSatelliteExtensionResponseBodyExtensionMcp) GoString() string {
	return s.String()
}

func (s *UpdateSatelliteExtensionResponseBodyExtensionMcp) GetAuth() *UpdateSatelliteExtensionResponseBodyExtensionMcpAuth {
	return s.Auth
}

func (s *UpdateSatelliteExtensionResponseBodyExtensionMcp) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateSatelliteExtensionResponseBodyExtensionMcp) GetUrl() *string {
	return s.Url
}

func (s *UpdateSatelliteExtensionResponseBodyExtensionMcp) SetAuth(v *UpdateSatelliteExtensionResponseBodyExtensionMcpAuth) *UpdateSatelliteExtensionResponseBodyExtensionMcp {
	s.Auth = v
	return s
}

func (s *UpdateSatelliteExtensionResponseBodyExtensionMcp) SetHeaders(v map[string]*string) *UpdateSatelliteExtensionResponseBodyExtensionMcp {
	s.Headers = v
	return s
}

func (s *UpdateSatelliteExtensionResponseBodyExtensionMcp) SetUrl(v string) *UpdateSatelliteExtensionResponseBodyExtensionMcp {
	s.Url = &v
	return s
}

func (s *UpdateSatelliteExtensionResponseBodyExtensionMcp) Validate() error {
	if s.Auth != nil {
		if err := s.Auth.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateSatelliteExtensionResponseBodyExtensionMcpAuth struct {
	// The authentication information. The saved credentials are returned as-is.
	//
	// example:
	//
	// {"token":"example-token"}
	KeyInfo map[string]*string `json:"keyInfo,omitempty" xml:"keyInfo,omitempty"`
	// The authentication method. Valid values: bearer and basic.
	//
	// example:
	//
	// bearer
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s UpdateSatelliteExtensionResponseBodyExtensionMcpAuth) String() string {
	return dara.Prettify(s)
}

func (s UpdateSatelliteExtensionResponseBodyExtensionMcpAuth) GoString() string {
	return s.String()
}

func (s *UpdateSatelliteExtensionResponseBodyExtensionMcpAuth) GetKeyInfo() map[string]*string {
	return s.KeyInfo
}

func (s *UpdateSatelliteExtensionResponseBodyExtensionMcpAuth) GetType() *string {
	return s.Type
}

func (s *UpdateSatelliteExtensionResponseBodyExtensionMcpAuth) SetKeyInfo(v map[string]*string) *UpdateSatelliteExtensionResponseBodyExtensionMcpAuth {
	s.KeyInfo = v
	return s
}

func (s *UpdateSatelliteExtensionResponseBodyExtensionMcpAuth) SetType(v string) *UpdateSatelliteExtensionResponseBodyExtensionMcpAuth {
	s.Type = &v
	return s
}

func (s *UpdateSatelliteExtensionResponseBodyExtensionMcpAuth) Validate() error {
	return dara.Validate(s)
}

type UpdateSatelliteExtensionResponseBodyExtensionToolPolicies struct {
	// The target mode of the tool. Valid values: auto, hil, and disabled.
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

func (s UpdateSatelliteExtensionResponseBodyExtensionToolPolicies) String() string {
	return dara.Prettify(s)
}

func (s UpdateSatelliteExtensionResponseBodyExtensionToolPolicies) GoString() string {
	return s.String()
}

func (s *UpdateSatelliteExtensionResponseBodyExtensionToolPolicies) GetMode() *string {
	return s.Mode
}

func (s *UpdateSatelliteExtensionResponseBodyExtensionToolPolicies) GetToolName() *string {
	return s.ToolName
}

func (s *UpdateSatelliteExtensionResponseBodyExtensionToolPolicies) SetMode(v string) *UpdateSatelliteExtensionResponseBodyExtensionToolPolicies {
	s.Mode = &v
	return s
}

func (s *UpdateSatelliteExtensionResponseBodyExtensionToolPolicies) SetToolName(v string) *UpdateSatelliteExtensionResponseBodyExtensionToolPolicies {
	s.ToolName = &v
	return s
}

func (s *UpdateSatelliteExtensionResponseBodyExtensionToolPolicies) Validate() error {
	return dara.Validate(s)
}
