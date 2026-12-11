// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSatelliteExtensionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDefaultToolMode(v string) *UpdateSatelliteExtensionRequest
	GetDefaultToolMode() *string
	SetDescription(v string) *UpdateSatelliteExtensionRequest
	GetDescription() *string
	SetDisplayName(v string) *UpdateSatelliteExtensionRequest
	GetDisplayName() *string
	SetEnabled(v bool) *UpdateSatelliteExtensionRequest
	GetEnabled() *bool
	SetExtensionName(v string) *UpdateSatelliteExtensionRequest
	GetExtensionName() *string
	SetMcp(v *UpdateSatelliteExtensionRequestMcp) *UpdateSatelliteExtensionRequest
	GetMcp() *UpdateSatelliteExtensionRequestMcp
	SetToolPolicies(v []*UpdateSatelliteExtensionRequestToolPolicies) *UpdateSatelliteExtensionRequest
	GetToolPolicies() []*UpdateSatelliteExtensionRequestToolPolicies
	SetType(v string) *UpdateSatelliteExtensionRequest
	GetType() *string
}

type UpdateSatelliteExtensionRequest struct {
	// The mode used for tools that are not listed in toolPolicies, including tools added to the MCP server later. Valid values: auto (automatic execution), hil (manual confirmation required before each execution), and disabled (unavailable). If this parameter is not provided, it is restored to the default value disabled.
	//
	// example:
	//
	// disabled
	DefaultToolMode *string `json:"defaultToolMode,omitempty" xml:"defaultToolMode,omitempty"`
	// The description of the extension. The description can be up to 1,024 bytes in length. If this parameter is not provided, it is restored to the default value, which is an empty string.
	//
	// example:
	//
	// Internal Jira MCP service
	Description *string `json:"description,omitempty" xml:"description,omitempty"`
	// The display name. The name can be up to 512 bytes in length. If this parameter is not provided, it is restored to the default value, which is an empty string.
	//
	// example:
	//
	// Jira
	DisplayName *string `json:"displayName,omitempty" xml:"displayName,omitempty"`
	// Specifies whether to enable the extension. If this parameter is not provided, it is restored to the default value true. If this parameter is set to false, the machine stops the extension.
	//
	// example:
	//
	// true
	Enabled *bool `json:"enabled,omitempty" xml:"enabled,omitempty"`
	// The name of the extension. This parameter is optional. If provided, it must be the same as the extensionName in the path.
	//
	// example:
	//
	// jira
	ExtensionName *string `json:"extensionName,omitempty" xml:"extensionName,omitempty"`
	// The connection configuration of the MCP server. This parameter is required when the extension type is mcp. Currently, only HTTP (Streamable HTTP or HTTP+SSE) connections are supported. The protocol version and transport method are automatically identified. This parameter can only contain the url, headers, and auth fields.
	Mcp *UpdateSatelliteExtensionRequestMcp `json:"mcp,omitempty" xml:"mcp,omitempty" type:"Struct"`
	// The mode settings for individual tools. A maximum of 256 items are allowed. This parameter replaces the original list as a whole. The list can include tools that are not in the current tool catalog. If this parameter is not provided, the original list is cleared.
	ToolPolicies []*UpdateSatelliteExtensionRequestToolPolicies `json:"toolPolicies,omitempty" xml:"toolPolicies,omitempty" type:"Repeated"`
	// The type of the extension. This parameter is optional. If provided, it must be the same as the type specified when the extension was created.
	//
	// example:
	//
	// mcp
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s UpdateSatelliteExtensionRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateSatelliteExtensionRequest) GoString() string {
	return s.String()
}

func (s *UpdateSatelliteExtensionRequest) GetDefaultToolMode() *string {
	return s.DefaultToolMode
}

func (s *UpdateSatelliteExtensionRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateSatelliteExtensionRequest) GetDisplayName() *string {
	return s.DisplayName
}

func (s *UpdateSatelliteExtensionRequest) GetEnabled() *bool {
	return s.Enabled
}

func (s *UpdateSatelliteExtensionRequest) GetExtensionName() *string {
	return s.ExtensionName
}

func (s *UpdateSatelliteExtensionRequest) GetMcp() *UpdateSatelliteExtensionRequestMcp {
	return s.Mcp
}

func (s *UpdateSatelliteExtensionRequest) GetToolPolicies() []*UpdateSatelliteExtensionRequestToolPolicies {
	return s.ToolPolicies
}

func (s *UpdateSatelliteExtensionRequest) GetType() *string {
	return s.Type
}

func (s *UpdateSatelliteExtensionRequest) SetDefaultToolMode(v string) *UpdateSatelliteExtensionRequest {
	s.DefaultToolMode = &v
	return s
}

func (s *UpdateSatelliteExtensionRequest) SetDescription(v string) *UpdateSatelliteExtensionRequest {
	s.Description = &v
	return s
}

func (s *UpdateSatelliteExtensionRequest) SetDisplayName(v string) *UpdateSatelliteExtensionRequest {
	s.DisplayName = &v
	return s
}

func (s *UpdateSatelliteExtensionRequest) SetEnabled(v bool) *UpdateSatelliteExtensionRequest {
	s.Enabled = &v
	return s
}

func (s *UpdateSatelliteExtensionRequest) SetExtensionName(v string) *UpdateSatelliteExtensionRequest {
	s.ExtensionName = &v
	return s
}

func (s *UpdateSatelliteExtensionRequest) SetMcp(v *UpdateSatelliteExtensionRequestMcp) *UpdateSatelliteExtensionRequest {
	s.Mcp = v
	return s
}

func (s *UpdateSatelliteExtensionRequest) SetToolPolicies(v []*UpdateSatelliteExtensionRequestToolPolicies) *UpdateSatelliteExtensionRequest {
	s.ToolPolicies = v
	return s
}

func (s *UpdateSatelliteExtensionRequest) SetType(v string) *UpdateSatelliteExtensionRequest {
	s.Type = &v
	return s
}

func (s *UpdateSatelliteExtensionRequest) Validate() error {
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

type UpdateSatelliteExtensionRequestMcp struct {
	// The authentication configuration for accessing the MCP server. If this parameter is not provided or the type is an empty string, no authentication is performed. If this parameter and the Authorization header are configured at the same time, the authentication information generated by this parameter prevails. If this parameter is not provided, the original authentication configuration is cleared.
	Auth *UpdateSatelliteExtensionRequestMcpAuth `json:"auth,omitempty" xml:"auth,omitempty" type:"Struct"`
	// The additional request headers used when connecting to the MCP server. The key is the header name and the value is the header value. The name must conform to the HTTP token syntax, is case-insensitive, and cannot be repeated. A maximum of 16 headers are allowed, excluding Authorization. A single name can be up to 64 bytes in length, and a single value can be up to 4 KiB in length. The total size of the name and value cannot exceed 8 KiB, including Authorization. You cannot set the Host, Content-Length, Content-Type, Accept, Connection, Transfer-Encoding, Mcp-Session-Id, MCP-Protocol-Version, Mcp-Method, and Mcp-Name headers, or headers that start with Mcp-Param-. If this parameter is not provided, the original request headers are cleared.
	//
	// example:
	//
	// {"X-Custom-Header":"example-value"}
	Headers map[string]*string `json:"headers,omitempty" xml:"headers,omitempty"`
	// The URL of the MCP server. This parameter is required when the extension type is mcp. The URL must be an absolute URL that starts with http:// or https:// in lowercase. The URL can be up to 2,048 bytes in length and cannot contain user information (user:pass@) or fragments (#). Credentials must be placed in auth or headers.
	//
	// example:
	//
	// https://mcp.example.com/mcp
	Url *string `json:"url,omitempty" xml:"url,omitempty"`
}

func (s UpdateSatelliteExtensionRequestMcp) String() string {
	return dara.Prettify(s)
}

func (s UpdateSatelliteExtensionRequestMcp) GoString() string {
	return s.String()
}

func (s *UpdateSatelliteExtensionRequestMcp) GetAuth() *UpdateSatelliteExtensionRequestMcpAuth {
	return s.Auth
}

func (s *UpdateSatelliteExtensionRequestMcp) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateSatelliteExtensionRequestMcp) GetUrl() *string {
	return s.Url
}

func (s *UpdateSatelliteExtensionRequestMcp) SetAuth(v *UpdateSatelliteExtensionRequestMcpAuth) *UpdateSatelliteExtensionRequestMcp {
	s.Auth = v
	return s
}

func (s *UpdateSatelliteExtensionRequestMcp) SetHeaders(v map[string]*string) *UpdateSatelliteExtensionRequestMcp {
	s.Headers = v
	return s
}

func (s *UpdateSatelliteExtensionRequestMcp) SetUrl(v string) *UpdateSatelliteExtensionRequestMcp {
	s.Url = &v
	return s
}

func (s *UpdateSatelliteExtensionRequestMcp) Validate() error {
	if s.Auth != nil {
		if err := s.Auth.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateSatelliteExtensionRequestMcpAuth struct {
	// The authentication information. The keys cannot be repeated. If type is bearer, this parameter must contain token. The token cannot be empty or contain only whitespace characters, and cannot contain control characters. The token can include or exclude the Bearer prefix. If type is basic, this parameter must contain username and password. The username cannot be empty and cannot contain colons (:) or control characters. The password cannot be empty or contain only whitespace characters. Other keys do not participate in authentication and are saved and returned as-is.
	//
	// example:
	//
	// {"token":"example-token"}
	KeyInfo map[string]*string `json:"keyInfo,omitempty" xml:"keyInfo,omitempty"`
	// The authentication method. Valid values: bearer and basic. The value is case-insensitive. If the value is an empty string, no authentication is performed, and keyInfo must be empty.
	//
	// example:
	//
	// bearer
	Type *string `json:"type,omitempty" xml:"type,omitempty"`
}

func (s UpdateSatelliteExtensionRequestMcpAuth) String() string {
	return dara.Prettify(s)
}

func (s UpdateSatelliteExtensionRequestMcpAuth) GoString() string {
	return s.String()
}

func (s *UpdateSatelliteExtensionRequestMcpAuth) GetKeyInfo() map[string]*string {
	return s.KeyInfo
}

func (s *UpdateSatelliteExtensionRequestMcpAuth) GetType() *string {
	return s.Type
}

func (s *UpdateSatelliteExtensionRequestMcpAuth) SetKeyInfo(v map[string]*string) *UpdateSatelliteExtensionRequestMcpAuth {
	s.KeyInfo = v
	return s
}

func (s *UpdateSatelliteExtensionRequestMcpAuth) SetType(v string) *UpdateSatelliteExtensionRequestMcpAuth {
	s.Type = &v
	return s
}

func (s *UpdateSatelliteExtensionRequestMcpAuth) Validate() error {
	return dara.Validate(s)
}

type UpdateSatelliteExtensionRequestToolPolicies struct {
	// The mode of the tool. Valid values: auto (automatic execution), hil (manual confirmation required before each execution), and disabled (unavailable).
	//
	// This parameter is required.
	//
	// example:
	//
	// auto
	Mode *string `json:"mode,omitempty" xml:"mode,omitempty"`
	// The name of the tool. The name is obtained from the tool catalog returned by FetchSatelliteExtensionTools. The name cannot be empty, can be up to 256 bytes in length, cannot contain control characters, and cannot be repeated in the list.
	//
	// This parameter is required.
	//
	// example:
	//
	// search_issues
	ToolName *string `json:"toolName,omitempty" xml:"toolName,omitempty"`
}

func (s UpdateSatelliteExtensionRequestToolPolicies) String() string {
	return dara.Prettify(s)
}

func (s UpdateSatelliteExtensionRequestToolPolicies) GoString() string {
	return s.String()
}

func (s *UpdateSatelliteExtensionRequestToolPolicies) GetMode() *string {
	return s.Mode
}

func (s *UpdateSatelliteExtensionRequestToolPolicies) GetToolName() *string {
	return s.ToolName
}

func (s *UpdateSatelliteExtensionRequestToolPolicies) SetMode(v string) *UpdateSatelliteExtensionRequestToolPolicies {
	s.Mode = &v
	return s
}

func (s *UpdateSatelliteExtensionRequestToolPolicies) SetToolName(v string) *UpdateSatelliteExtensionRequestToolPolicies {
	s.ToolName = &v
	return s
}

func (s *UpdateSatelliteExtensionRequestToolPolicies) Validate() error {
	return dara.Validate(s)
}
