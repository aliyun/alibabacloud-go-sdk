// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSatelliteExtensionResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetConfigRevision(v int64) *CreateSatelliteExtensionResponseBody
	GetConfigRevision() *int64
	SetExtension(v *CreateSatelliteExtensionResponseBodyExtension) *CreateSatelliteExtensionResponseBody
	GetExtension() *CreateSatelliteExtensionResponseBodyExtension
	SetRequestId(v string) *CreateSatelliteExtensionResponseBody
	GetRequestId() *string
}

type CreateSatelliteExtensionResponseBody struct {
	// The version of the extension configuration after creation. You can compare this version with the appliedConfigRevision returned by GetSatelliteExtension to determine whether the machine has applied the configuration.
	//
	// example:
	//
	// 7
	ConfigRevision *int64 `json:"configRevision,omitempty" xml:"configRevision,omitempty"`
	// The extension configuration after creation, excluding the running status.
	Extension *CreateSatelliteExtensionResponseBodyExtension `json:"extension,omitempty" xml:"extension,omitempty" type:"Struct"`
	// The request ID.
	//
	// example:
	//
	// 0E5B3C2A-1D4F-4A6B-8C9D-7E1F2A3B4C5D
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CreateSatelliteExtensionResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateSatelliteExtensionResponseBody) GoString() string {
	return s.String()
}

func (s *CreateSatelliteExtensionResponseBody) GetConfigRevision() *int64 {
	return s.ConfigRevision
}

func (s *CreateSatelliteExtensionResponseBody) GetExtension() *CreateSatelliteExtensionResponseBodyExtension {
	return s.Extension
}

func (s *CreateSatelliteExtensionResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateSatelliteExtensionResponseBody) SetConfigRevision(v int64) *CreateSatelliteExtensionResponseBody {
	s.ConfigRevision = &v
	return s
}

func (s *CreateSatelliteExtensionResponseBody) SetExtension(v *CreateSatelliteExtensionResponseBodyExtension) *CreateSatelliteExtensionResponseBody {
	s.Extension = v
	return s
}

func (s *CreateSatelliteExtensionResponseBody) SetRequestId(v string) *CreateSatelliteExtensionResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateSatelliteExtensionResponseBody) Validate() error {
	if s.Extension != nil {
		if err := s.Extension.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateSatelliteExtensionResponseBodyExtension struct {
	// The creation time in ISO 8601 format (UTC), accurate to seconds.
	//
	// example:
	//
	// 2026-10-13T08:00:00Z
	CreateTime *string `json:"createTime,omitempty" xml:"createTime,omitempty"`
	// The mode used for tools not listed in toolPolicies. Valid values: auto, hil, and disabled.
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
	Mcp *CreateSatelliteExtensionResponseBodyExtensionMcp `json:"mcp,omitempty" xml:"mcp,omitempty" type:"Struct"`
	// The mode settings for an individual tool.
	ToolPolicies []*CreateSatelliteExtensionResponseBodyExtensionToolPolicies `json:"toolPolicies,omitempty" xml:"toolPolicies,omitempty" type:"Repeated"`
	// The type of the extension. The current value is mcp.
	//
	// example:
	//
	// mcp
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
	// The last update time in ISO 8601 format (UTC), accurate to seconds.
	//
	// example:
	//
	// 2026-10-13T08:00:00Z
	UpdateTime *string `json:"updateTime,omitempty" xml:"updateTime,omitempty"`
}

func (s CreateSatelliteExtensionResponseBodyExtension) String() string {
	return dara.Prettify(s)
}

func (s CreateSatelliteExtensionResponseBodyExtension) GoString() string {
	return s.String()
}

func (s *CreateSatelliteExtensionResponseBodyExtension) GetCreateTime() *string {
	return s.CreateTime
}

func (s *CreateSatelliteExtensionResponseBodyExtension) GetDefaultToolMode() *string {
	return s.DefaultToolMode
}

func (s *CreateSatelliteExtensionResponseBodyExtension) GetDescription() *string {
	return s.Description
}

func (s *CreateSatelliteExtensionResponseBodyExtension) GetDisplayName() *string {
	return s.DisplayName
}

func (s *CreateSatelliteExtensionResponseBodyExtension) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateSatelliteExtensionResponseBodyExtension) GetExtensionName() *string {
	return s.ExtensionName
}

func (s *CreateSatelliteExtensionResponseBodyExtension) GetMcp() *CreateSatelliteExtensionResponseBodyExtensionMcp {
	return s.Mcp
}

func (s *CreateSatelliteExtensionResponseBodyExtension) GetToolPolicies() []*CreateSatelliteExtensionResponseBodyExtensionToolPolicies {
	return s.ToolPolicies
}

func (s *CreateSatelliteExtensionResponseBodyExtension) GetType() *string {
	return s.Type
}

func (s *CreateSatelliteExtensionResponseBodyExtension) GetUpdateTime() *string {
	return s.UpdateTime
}

func (s *CreateSatelliteExtensionResponseBodyExtension) SetCreateTime(v string) *CreateSatelliteExtensionResponseBodyExtension {
	s.CreateTime = &v
	return s
}

func (s *CreateSatelliteExtensionResponseBodyExtension) SetDefaultToolMode(v string) *CreateSatelliteExtensionResponseBodyExtension {
	s.DefaultToolMode = &v
	return s
}

func (s *CreateSatelliteExtensionResponseBodyExtension) SetDescription(v string) *CreateSatelliteExtensionResponseBodyExtension {
	s.Description = &v
	return s
}

func (s *CreateSatelliteExtensionResponseBodyExtension) SetDisplayName(v string) *CreateSatelliteExtensionResponseBodyExtension {
	s.DisplayName = &v
	return s
}

func (s *CreateSatelliteExtensionResponseBodyExtension) SetEnabled(v bool) *CreateSatelliteExtensionResponseBodyExtension {
	s.Enabled = &v
	return s
}

func (s *CreateSatelliteExtensionResponseBodyExtension) SetExtensionName(v string) *CreateSatelliteExtensionResponseBodyExtension {
	s.ExtensionName = &v
	return s
}

func (s *CreateSatelliteExtensionResponseBodyExtension) SetMcp(v *CreateSatelliteExtensionResponseBodyExtensionMcp) *CreateSatelliteExtensionResponseBodyExtension {
	s.Mcp = v
	return s
}

func (s *CreateSatelliteExtensionResponseBodyExtension) SetToolPolicies(v []*CreateSatelliteExtensionResponseBodyExtensionToolPolicies) *CreateSatelliteExtensionResponseBodyExtension {
	s.ToolPolicies = v
	return s
}

func (s *CreateSatelliteExtensionResponseBodyExtension) SetType(v string) *CreateSatelliteExtensionResponseBodyExtension {
	s.Type = &v
	return s
}

func (s *CreateSatelliteExtensionResponseBodyExtension) SetUpdateTime(v string) *CreateSatelliteExtensionResponseBodyExtension {
	s.UpdateTime = &v
	return s
}

func (s *CreateSatelliteExtensionResponseBodyExtension) Validate() error {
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

type CreateSatelliteExtensionResponseBodyExtensionMcp struct {
	// The authentication configuration for accessing the MCP server.
	Auth *CreateSatelliteExtensionResponseBodyExtensionMcpAuth `json:"auth,omitempty" xml:"auth,omitempty" type:"Struct"`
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

func (s CreateSatelliteExtensionResponseBodyExtensionMcp) String() string {
	return dara.Prettify(s)
}

func (s CreateSatelliteExtensionResponseBodyExtensionMcp) GoString() string {
	return s.String()
}

func (s *CreateSatelliteExtensionResponseBodyExtensionMcp) GetAuth() *CreateSatelliteExtensionResponseBodyExtensionMcpAuth {
	return s.Auth
}

func (s *CreateSatelliteExtensionResponseBodyExtensionMcp) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateSatelliteExtensionResponseBodyExtensionMcp) GetUrl() *string {
	return s.Url
}

func (s *CreateSatelliteExtensionResponseBodyExtensionMcp) SetAuth(v *CreateSatelliteExtensionResponseBodyExtensionMcpAuth) *CreateSatelliteExtensionResponseBodyExtensionMcp {
	s.Auth = v
	return s
}

func (s *CreateSatelliteExtensionResponseBodyExtensionMcp) SetHeaders(v map[string]*string) *CreateSatelliteExtensionResponseBodyExtensionMcp {
	s.Headers = v
	return s
}

func (s *CreateSatelliteExtensionResponseBodyExtensionMcp) SetUrl(v string) *CreateSatelliteExtensionResponseBodyExtensionMcp {
	s.Url = &v
	return s
}

func (s *CreateSatelliteExtensionResponseBodyExtensionMcp) Validate() error {
	if s.Auth != nil {
		if err := s.Auth.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateSatelliteExtensionResponseBodyExtensionMcpAuth struct {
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

func (s CreateSatelliteExtensionResponseBodyExtensionMcpAuth) String() string {
	return dara.Prettify(s)
}

func (s CreateSatelliteExtensionResponseBodyExtensionMcpAuth) GoString() string {
	return s.String()
}

func (s *CreateSatelliteExtensionResponseBodyExtensionMcpAuth) GetKeyInfo() map[string]*string {
	return s.KeyInfo
}

func (s *CreateSatelliteExtensionResponseBodyExtensionMcpAuth) GetType() *string {
	return s.Type
}

func (s *CreateSatelliteExtensionResponseBodyExtensionMcpAuth) SetKeyInfo(v map[string]*string) *CreateSatelliteExtensionResponseBodyExtensionMcpAuth {
	s.KeyInfo = v
	return s
}

func (s *CreateSatelliteExtensionResponseBodyExtensionMcpAuth) SetType(v string) *CreateSatelliteExtensionResponseBodyExtensionMcpAuth {
	s.Type = &v
	return s
}

func (s *CreateSatelliteExtensionResponseBodyExtensionMcpAuth) Validate() error {
	return dara.Validate(s)
}

type CreateSatelliteExtensionResponseBodyExtensionToolPolicies struct {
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

func (s CreateSatelliteExtensionResponseBodyExtensionToolPolicies) String() string {
	return dara.Prettify(s)
}

func (s CreateSatelliteExtensionResponseBodyExtensionToolPolicies) GoString() string {
	return s.String()
}

func (s *CreateSatelliteExtensionResponseBodyExtensionToolPolicies) GetMode() *string {
	return s.Mode
}

func (s *CreateSatelliteExtensionResponseBodyExtensionToolPolicies) GetToolName() *string {
	return s.ToolName
}

func (s *CreateSatelliteExtensionResponseBodyExtensionToolPolicies) SetMode(v string) *CreateSatelliteExtensionResponseBodyExtensionToolPolicies {
	s.Mode = &v
	return s
}

func (s *CreateSatelliteExtensionResponseBodyExtensionToolPolicies) SetToolName(v string) *CreateSatelliteExtensionResponseBodyExtensionToolPolicies {
	s.ToolName = &v
	return s
}

func (s *CreateSatelliteExtensionResponseBodyExtensionToolPolicies) Validate() error {
	return dara.Validate(s)
}
