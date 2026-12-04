// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSatelliteExtensionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDefaultToolMode(v string) *CreateSatelliteExtensionRequest
	GetDefaultToolMode() *string
	SetDescription(v string) *CreateSatelliteExtensionRequest
	GetDescription() *string
	SetDisplayName(v string) *CreateSatelliteExtensionRequest
	GetDisplayName() *string
	SetEnabled(v bool) *CreateSatelliteExtensionRequest
	GetEnabled() *bool
	SetExtensionName(v string) *CreateSatelliteExtensionRequest
	GetExtensionName() *string
	SetMcp(v *CreateSatelliteExtensionRequestMcp) *CreateSatelliteExtensionRequest
	GetMcp() *CreateSatelliteExtensionRequestMcp
	SetToolPolicies(v []*CreateSatelliteExtensionRequestToolPolicies) *CreateSatelliteExtensionRequest
	GetToolPolicies() []*CreateSatelliteExtensionRequestToolPolicies
	SetType(v string) *CreateSatelliteExtensionRequest
	GetType() *string
}

type CreateSatelliteExtensionRequest struct {
	// The mode used for tools not listed in toolPolicies, including tools added later by the MCP server. Valid values: auto (automatic execution), hil (manual confirmation required before each execution), and disabled (unavailable). Default value: disabled.
	//
	// example:
	//
	// disabled
	DefaultToolMode *string `json:"defaultToolMode,omitempty" xml:"defaultToolMode,omitempty"`
	// The description of the extension. The description cannot exceed 1,024 bytes in length. Default value: an empty string.
	//
	// example:
	//
	// Internal Jira MCP service
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The display name. The name cannot exceed 512 bytes in length. Default value: an empty string.
	//
	// example:
	//
	// Jira
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// Specifies whether to enable the extension. Default value: true. If this parameter is set to false, the machine stops the extension.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The name of the extension. The name must be unique within the same environment agent. It must start with a lowercase letter and can contain only lowercase letters, digits, and hyphens (-). The name cannot exceed 32 characters in length. The name cannot be modified after creation.
	//
	// This parameter is required.
	//
	// example:
	//
	// jira
	ExtensionName *string `json:"extensionName,omitempty" xml:"extensionName,omitempty"`
	// The connection configuration of the MCP server. This parameter is required when type is set to mcp. Only HTTP connections (Streamable HTTP or HTTP+SSE) are supported. The protocol version and transport method are automatically identified. Only the url, headers, and auth fields can be included.
	Mcp *CreateSatelliteExtensionRequestMcp `json:"mcp,omitempty" xml:"mcp,omitempty" type:"Struct"`
	// The mode settings for individual tools. A maximum of 256 items are allowed. The list can include tools that are not in the current tool catalog.
	ToolPolicies []*CreateSatelliteExtensionRequestToolPolicies `json:"toolPolicies,omitempty" xml:"toolPolicies,omitempty" type:"Repeated"`
	// The type of the extension. Only mcp is supported. The type cannot be modified after creation.
	//
	// This parameter is required.
	//
	// example:
	//
	// mcp
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s CreateSatelliteExtensionRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateSatelliteExtensionRequest) GoString() string {
	return s.String()
}

func (s *CreateSatelliteExtensionRequest) GetDefaultToolMode() *string {
	return s.DefaultToolMode
}

func (s *CreateSatelliteExtensionRequest) GetDescription() *string {
	return s.Description
}

func (s *CreateSatelliteExtensionRequest) GetDisplayName() *string {
	return s.DisplayName
}

func (s *CreateSatelliteExtensionRequest) GetEnabled() *bool {
	return s.Enabled
}

func (s *CreateSatelliteExtensionRequest) GetExtensionName() *string {
	return s.ExtensionName
}

func (s *CreateSatelliteExtensionRequest) GetMcp() *CreateSatelliteExtensionRequestMcp {
	return s.Mcp
}

func (s *CreateSatelliteExtensionRequest) GetToolPolicies() []*CreateSatelliteExtensionRequestToolPolicies {
	return s.ToolPolicies
}

func (s *CreateSatelliteExtensionRequest) GetType() *string {
	return s.Type
}

func (s *CreateSatelliteExtensionRequest) SetDefaultToolMode(v string) *CreateSatelliteExtensionRequest {
	s.DefaultToolMode = &v
	return s
}

func (s *CreateSatelliteExtensionRequest) SetDescription(v string) *CreateSatelliteExtensionRequest {
	s.Description = &v
	return s
}

func (s *CreateSatelliteExtensionRequest) SetDisplayName(v string) *CreateSatelliteExtensionRequest {
	s.DisplayName = &v
	return s
}

func (s *CreateSatelliteExtensionRequest) SetEnabled(v bool) *CreateSatelliteExtensionRequest {
	s.Enabled = &v
	return s
}

func (s *CreateSatelliteExtensionRequest) SetExtensionName(v string) *CreateSatelliteExtensionRequest {
	s.ExtensionName = &v
	return s
}

func (s *CreateSatelliteExtensionRequest) SetMcp(v *CreateSatelliteExtensionRequestMcp) *CreateSatelliteExtensionRequest {
	s.Mcp = v
	return s
}

func (s *CreateSatelliteExtensionRequest) SetToolPolicies(v []*CreateSatelliteExtensionRequestToolPolicies) *CreateSatelliteExtensionRequest {
	s.ToolPolicies = v
	return s
}

func (s *CreateSatelliteExtensionRequest) SetType(v string) *CreateSatelliteExtensionRequest {
	s.Type = &v
	return s
}

func (s *CreateSatelliteExtensionRequest) Validate() error {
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

type CreateSatelliteExtensionRequestMcp struct {
	// The authentication configuration for accessing the MCP server. No authentication is performed if this parameter is not passed or if type is an empty string. If this parameter is configured at the same time as Authorization in headers, the authentication information generated by this field takes precedence.
	Auth *CreateSatelliteExtensionRequestMcpAuth `json:"auth,omitempty" xml:"auth,omitempty" type:"Struct"`
	// The additional request headers used when connecting to the MCP server. The key is the header name and the value is the header value. The name must conform to the HTTP token syntax, is case-insensitive, and cannot be repeated. A maximum of 16 headers are allowed, excluding Authorization. A single name cannot exceed 64 bytes, and a single value cannot exceed 4 KiB. The total size of the name and value cannot exceed 8 KiB, including Authorization. You cannot set the Host, Content-Length, Content-Type, Accept, Connection, Transfer-Encoding, Mcp-Session-Id, MCP-Protocol-Version, Mcp-Method, and Mcp-Name headers, or any headers that start with Mcp-Param-.
	//
	// example:
	//
	// {"X-Custom-Header":"example-value"}
	Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
	// The URL of the MCP server. This parameter is required when type is set to mcp. The URL must be an absolute URL that starts with http:// or https:// in lowercase. It cannot exceed 2,048 bytes in length and cannot contain user information (user:pass@) or fragments (#). Credentials must be placed in auth or headers.
	//
	// example:
	//
	// https://mcp.example.com/mcp
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
}

func (s CreateSatelliteExtensionRequestMcp) String() string {
	return dara.Prettify(s)
}

func (s CreateSatelliteExtensionRequestMcp) GoString() string {
	return s.String()
}

func (s *CreateSatelliteExtensionRequestMcp) GetAuth() *CreateSatelliteExtensionRequestMcpAuth {
	return s.Auth
}

func (s *CreateSatelliteExtensionRequestMcp) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateSatelliteExtensionRequestMcp) GetUrl() *string {
	return s.Url
}

func (s *CreateSatelliteExtensionRequestMcp) SetAuth(v *CreateSatelliteExtensionRequestMcpAuth) *CreateSatelliteExtensionRequestMcp {
	s.Auth = v
	return s
}

func (s *CreateSatelliteExtensionRequestMcp) SetHeaders(v map[string]*string) *CreateSatelliteExtensionRequestMcp {
	s.Headers = v
	return s
}

func (s *CreateSatelliteExtensionRequestMcp) SetUrl(v string) *CreateSatelliteExtensionRequestMcp {
	s.Url = &v
	return s
}

func (s *CreateSatelliteExtensionRequestMcp) Validate() error {
	if s.Auth != nil {
		if err := s.Auth.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateSatelliteExtensionRequestMcpAuth struct {
	// The authentication information. Keys must be unique. When type is set to bearer, this parameter must include a token. The token cannot be empty, consist only of whitespace characters, or contain control characters. The token can include or omit the Bearer prefix. When type is set to basic, this parameter must include a username and a password. The username cannot be empty or contain colons (:) or control characters. The password cannot be empty or consist only of whitespace characters. Other keys are not used for authentication and are saved and returned as-is.
	//
	// example:
	//
	// {"token":"example-token"}
	KeyInfo map[string]*string `json:"keyInfo,omitempty" xml:"keyInfo,omitempty"`
	// The authentication method. Valid values: bearer and basic. The value is case-insensitive. No authentication is performed when the value is an empty string. In this case, keyInfo must be empty.
	//
	// example:
	//
	// bearer
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s CreateSatelliteExtensionRequestMcpAuth) String() string {
	return dara.Prettify(s)
}

func (s CreateSatelliteExtensionRequestMcpAuth) GoString() string {
	return s.String()
}

func (s *CreateSatelliteExtensionRequestMcpAuth) GetKeyInfo() map[string]*string {
	return s.KeyInfo
}

func (s *CreateSatelliteExtensionRequestMcpAuth) GetType() *string {
	return s.Type
}

func (s *CreateSatelliteExtensionRequestMcpAuth) SetKeyInfo(v map[string]*string) *CreateSatelliteExtensionRequestMcpAuth {
	s.KeyInfo = v
	return s
}

func (s *CreateSatelliteExtensionRequestMcpAuth) SetType(v string) *CreateSatelliteExtensionRequestMcpAuth {
	s.Type = &v
	return s
}

func (s *CreateSatelliteExtensionRequestMcpAuth) Validate() error {
	return dara.Validate(s)
}

type CreateSatelliteExtensionRequestToolPolicies struct {
	// The mode of the tool. Valid values: auto (automatic execution), hil (manual confirmation required before each execution), and disabled (unavailable).
	//
	// This parameter is required.
	//
	// example:
	//
	// auto
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// The name of the tool, which is obtained from the tool catalog returned by FetchSatelliteExtensionTools. The name cannot be empty, cannot exceed 256 bytes in length, and cannot contain control characters. The name must be unique within the list.
	//
	// This parameter is required.
	//
	// example:
	//
	// search_issues
	ToolName *string `json:"toolName,omitempty" xml:"toolName,omitempty"`
}

func (s CreateSatelliteExtensionRequestToolPolicies) String() string {
	return dara.Prettify(s)
}

func (s CreateSatelliteExtensionRequestToolPolicies) GoString() string {
	return s.String()
}

func (s *CreateSatelliteExtensionRequestToolPolicies) GetMode() *string {
	return s.Mode
}

func (s *CreateSatelliteExtensionRequestToolPolicies) GetToolName() *string {
	return s.ToolName
}

func (s *CreateSatelliteExtensionRequestToolPolicies) SetMode(v string) *CreateSatelliteExtensionRequestToolPolicies {
	s.Mode = &v
	return s
}

func (s *CreateSatelliteExtensionRequestToolPolicies) SetToolName(v string) *CreateSatelliteExtensionRequestToolPolicies {
	s.ToolName = &v
	return s
}

func (s *CreateSatelliteExtensionRequestToolPolicies) Validate() error {
	return dara.Validate(s)
}
