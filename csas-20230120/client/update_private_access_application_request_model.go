// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdatePrivateAccessApplicationRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAddressGroups(v []*AddressGroup) *UpdatePrivateAccessApplicationRequest
	GetAddressGroups() []*AddressGroup
	SetAddresses(v []*string) *UpdatePrivateAccessApplicationRequest
	GetAddresses() []*string
	SetApplicationId(v string) *UpdatePrivateAccessApplicationRequest
	GetApplicationId() *string
	SetConfigMode(v string) *UpdatePrivateAccessApplicationRequest
	GetConfigMode() *string
	SetDescription(v string) *UpdatePrivateAccessApplicationRequest
	GetDescription() *string
	SetHealthCheckConfig(v *HealthCheckConfig) *UpdatePrivateAccessApplicationRequest
	GetHealthCheckConfig() *HealthCheckConfig
	SetHealthCheckMode(v string) *UpdatePrivateAccessApplicationRequest
	GetHealthCheckMode() *string
	SetL7Config(v *PAL7Config) *UpdatePrivateAccessApplicationRequest
	GetL7Config() *PAL7Config
	SetL7ProxyDomainAutomaticPrefix(v string) *UpdatePrivateAccessApplicationRequest
	GetL7ProxyDomainAutomaticPrefix() *string
	SetL7ProxyDomainCustom(v string) *UpdatePrivateAccessApplicationRequest
	GetL7ProxyDomainCustom() *string
	SetL7ProxyDomainPrivate(v string) *UpdatePrivateAccessApplicationRequest
	GetL7ProxyDomainPrivate() *string
	SetModifyType(v string) *UpdatePrivateAccessApplicationRequest
	GetModifyType() *string
	SetName(v string) *UpdatePrivateAccessApplicationRequest
	GetName() *string
	SetPortRanges(v []*UpdatePrivateAccessApplicationRequestPortRanges) *UpdatePrivateAccessApplicationRequest
	GetPortRanges() []*UpdatePrivateAccessApplicationRequestPortRanges
	SetPortalDisplay(v *UpdatePrivateAccessApplicationRequestPortalDisplay) *UpdatePrivateAccessApplicationRequest
	GetPortalDisplay() *UpdatePrivateAccessApplicationRequestPortalDisplay
	SetProtocol(v string) *UpdatePrivateAccessApplicationRequest
	GetProtocol() *string
	SetStatus(v string) *UpdatePrivateAccessApplicationRequest
	GetStatus() *string
	SetTagIds(v []*string) *UpdatePrivateAccessApplicationRequest
	GetTagIds() []*string
	SetUnauthorizedAccessConfig(v *PAApplicationUnauthorizedAccessConfig) *UpdatePrivateAccessApplicationRequest
	GetUnauthorizedAccessConfig() *PAApplicationUnauthorizedAccessConfig
}

type UpdatePrivateAccessApplicationRequest struct {
	// The application address groups. You can specify this parameter when ConfigMode is set to Precise. You cannot specify this parameter when ConfigMode is an empty string.
	AddressGroups []*AddressGroup `json:"AddressGroups,omitempty" xml:"AddressGroups,omitempty" type:"Repeated"`
	// The addresses of the private access application. You can specify up to 1,000 addresses.
	Addresses []*string `json:"Addresses,omitempty" xml:"Addresses,omitempty" type:"Repeated"`
	// The ID of the private access application. Valid values:
	//
	// - [ListPrivateAccessApplications](~~ListPrivateAccessApplications~~): Queries private access applications.
	//
	// - [CreatePrivateAccessApplication](~~CreatePrivateAccessApplication~~): Creates a private access application.
	//
	// This parameter is required.
	//
	// example:
	//
	// pa-application-e12860ef6c48****
	ApplicationId *string `json:"ApplicationId,omitempty" xml:"ApplicationId,omitempty"`
	// The configuration mode. Valid values:
	//
	// 	- Empty string: the default mode.
	//
	// 	- Precise: the precise mode.
	//
	// example:
	//
	// Precise
	ConfigMode *string `json:"ConfigMode,omitempty" xml:"ConfigMode,omitempty"`
	// The description of the private access application. The description must be 1 to 128 characters in length, and can contain Chinese characters, uppercase and lowercase letters, digits, periods (.), underscores (_), hyphens (-), and spaces.
	//
	// if can be null:
	// true
	//
	// example:
	//
	// This is a private access application
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The health check configuration. This parameter is valid only when HealthCheckMode is set to Continuous. You cannot specify this parameter when HealthCheckMode is set to OnAccess.
	HealthCheckConfig *HealthCheckConfig `json:"HealthCheckConfig,omitempty" xml:"HealthCheckConfig,omitempty"`
	// The health check mode. Valid values:
	//
	// 	- OnAccess: checks upon access without active probing.
	//
	// 	- Continuous: checks continuously and probes periodically based on the configurations in HealthCheckConfig.
	//
	// If this parameter is not specified, the default value is OnAccess. When the application addresses include wildcard domain names or CIDR blocks, or when the number of application addresses exceeds 10, only OnAccess is supported.
	//
	// example:
	//
	// OnAccess
	HealthCheckMode *string `json:"HealthCheckMode,omitempty" xml:"HealthCheckMode,omitempty"`
	// The browser access mode parameter: the Layer 7 application configuration.
	L7Config *PAL7Config `json:"L7Config,omitempty" xml:"L7Config,omitempty"`
	// The browser access mode parameter: the prefix of the mapped proxy domain name. The prefix must be 3 to 20 characters in length, and can contain lowercase letters, digits, and hyphens (-).
	//
	// example:
	//
	// app1-xxx
	L7ProxyDomainAutomaticPrefix *string `json:"L7ProxyDomainAutomaticPrefix,omitempty" xml:"L7ProxyDomainAutomaticPrefix,omitempty"`
	// The browser access mode parameter: the custom proxy domain name.
	//
	// example:
	//
	// app1.example.com
	L7ProxyDomainCustom *string `json:"L7ProxyDomainCustom,omitempty" xml:"L7ProxyDomainCustom,omitempty"`
	// Deprecated
	//
	// The browser access mode parameter: the private proxy domain name.
	//
	// example:
	//
	// app1.example.com
	L7ProxyDomainPrivate *string `json:"L7ProxyDomainPrivate,omitempty" xml:"L7ProxyDomainPrivate,omitempty"`
	// The modification type of the private access application. Valid values:
	//
	// - **Cover*	- (default): overwrites the original addresses, port ranges, and tag IDs with the values of the **Addresses**, **PortRanges**, and **TagIds*	- parameters.
	//
	// - **Append**: appends the values of the **Addresses**, **PortRanges**, and **TagIds*	- parameters to the original addresses, port ranges, and tag IDs.
	//
	// example:
	//
	// Cover
	ModifyType *string `json:"ModifyType,omitempty" xml:"ModifyType,omitempty"`
	// The name of the application.
	//
	// example:
	//
	// private_access_application_name
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The port ranges of the private access application. You can specify up to 65,535 port ranges. Multiple port ranges cannot be duplicate or overlap.
	PortRanges []*UpdatePrivateAccessApplicationRequestPortRanges `json:"PortRanges,omitempty" xml:"PortRanges,omitempty" type:"Repeated"`
	// The display tags of the application portal by client type. If Web is selected, the application must be configured with only one address and one port.
	PortalDisplay *UpdatePrivateAccessApplicationRequestPortalDisplay `json:"PortalDisplay,omitempty" xml:"PortalDisplay,omitempty" type:"Struct"`
	// The protocol of the private access application. Valid values:
	//
	// - **All**: all protocols.
	//
	// - **TCP**
	//
	// - **UDP**
	//
	// example:
	//
	// All
	Protocol *string `json:"Protocol,omitempty" xml:"Protocol,omitempty"`
	// The status of the private access application. Valid values:
	//
	// - **Enabled**: enabled.
	//
	// - **Disabled**: disabled.
	//
	// example:
	//
	// Enabled
	Status *string `json:"Status,omitempty" xml:"Status,omitempty"`
	// The IDs of the private access tags. You can associate up to six custom private access tags with a private access application.
	//
	// if can be null:
	// true
	TagIds []*string `json:"TagIds,omitempty" xml:"TagIds,omitempty" type:"Repeated"`
	// The configuration for unauthorized application access requests.
	UnauthorizedAccessConfig *PAApplicationUnauthorizedAccessConfig `json:"UnauthorizedAccessConfig,omitempty" xml:"UnauthorizedAccessConfig,omitempty"`
}

func (s UpdatePrivateAccessApplicationRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdatePrivateAccessApplicationRequest) GoString() string {
	return s.String()
}

func (s *UpdatePrivateAccessApplicationRequest) GetAddressGroups() []*AddressGroup {
	return s.AddressGroups
}

func (s *UpdatePrivateAccessApplicationRequest) GetAddresses() []*string {
	return s.Addresses
}

func (s *UpdatePrivateAccessApplicationRequest) GetApplicationId() *string {
	return s.ApplicationId
}

func (s *UpdatePrivateAccessApplicationRequest) GetConfigMode() *string {
	return s.ConfigMode
}

func (s *UpdatePrivateAccessApplicationRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdatePrivateAccessApplicationRequest) GetHealthCheckConfig() *HealthCheckConfig {
	return s.HealthCheckConfig
}

func (s *UpdatePrivateAccessApplicationRequest) GetHealthCheckMode() *string {
	return s.HealthCheckMode
}

func (s *UpdatePrivateAccessApplicationRequest) GetL7Config() *PAL7Config {
	return s.L7Config
}

func (s *UpdatePrivateAccessApplicationRequest) GetL7ProxyDomainAutomaticPrefix() *string {
	return s.L7ProxyDomainAutomaticPrefix
}

func (s *UpdatePrivateAccessApplicationRequest) GetL7ProxyDomainCustom() *string {
	return s.L7ProxyDomainCustom
}

func (s *UpdatePrivateAccessApplicationRequest) GetL7ProxyDomainPrivate() *string {
	return s.L7ProxyDomainPrivate
}

func (s *UpdatePrivateAccessApplicationRequest) GetModifyType() *string {
	return s.ModifyType
}

func (s *UpdatePrivateAccessApplicationRequest) GetName() *string {
	return s.Name
}

func (s *UpdatePrivateAccessApplicationRequest) GetPortRanges() []*UpdatePrivateAccessApplicationRequestPortRanges {
	return s.PortRanges
}

func (s *UpdatePrivateAccessApplicationRequest) GetPortalDisplay() *UpdatePrivateAccessApplicationRequestPortalDisplay {
	return s.PortalDisplay
}

func (s *UpdatePrivateAccessApplicationRequest) GetProtocol() *string {
	return s.Protocol
}

func (s *UpdatePrivateAccessApplicationRequest) GetStatus() *string {
	return s.Status
}

func (s *UpdatePrivateAccessApplicationRequest) GetTagIds() []*string {
	return s.TagIds
}

func (s *UpdatePrivateAccessApplicationRequest) GetUnauthorizedAccessConfig() *PAApplicationUnauthorizedAccessConfig {
	return s.UnauthorizedAccessConfig
}

func (s *UpdatePrivateAccessApplicationRequest) SetAddressGroups(v []*AddressGroup) *UpdatePrivateAccessApplicationRequest {
	s.AddressGroups = v
	return s
}

func (s *UpdatePrivateAccessApplicationRequest) SetAddresses(v []*string) *UpdatePrivateAccessApplicationRequest {
	s.Addresses = v
	return s
}

func (s *UpdatePrivateAccessApplicationRequest) SetApplicationId(v string) *UpdatePrivateAccessApplicationRequest {
	s.ApplicationId = &v
	return s
}

func (s *UpdatePrivateAccessApplicationRequest) SetConfigMode(v string) *UpdatePrivateAccessApplicationRequest {
	s.ConfigMode = &v
	return s
}

func (s *UpdatePrivateAccessApplicationRequest) SetDescription(v string) *UpdatePrivateAccessApplicationRequest {
	s.Description = &v
	return s
}

func (s *UpdatePrivateAccessApplicationRequest) SetHealthCheckConfig(v *HealthCheckConfig) *UpdatePrivateAccessApplicationRequest {
	s.HealthCheckConfig = v
	return s
}

func (s *UpdatePrivateAccessApplicationRequest) SetHealthCheckMode(v string) *UpdatePrivateAccessApplicationRequest {
	s.HealthCheckMode = &v
	return s
}

func (s *UpdatePrivateAccessApplicationRequest) SetL7Config(v *PAL7Config) *UpdatePrivateAccessApplicationRequest {
	s.L7Config = v
	return s
}

func (s *UpdatePrivateAccessApplicationRequest) SetL7ProxyDomainAutomaticPrefix(v string) *UpdatePrivateAccessApplicationRequest {
	s.L7ProxyDomainAutomaticPrefix = &v
	return s
}

func (s *UpdatePrivateAccessApplicationRequest) SetL7ProxyDomainCustom(v string) *UpdatePrivateAccessApplicationRequest {
	s.L7ProxyDomainCustom = &v
	return s
}

func (s *UpdatePrivateAccessApplicationRequest) SetL7ProxyDomainPrivate(v string) *UpdatePrivateAccessApplicationRequest {
	s.L7ProxyDomainPrivate = &v
	return s
}

func (s *UpdatePrivateAccessApplicationRequest) SetModifyType(v string) *UpdatePrivateAccessApplicationRequest {
	s.ModifyType = &v
	return s
}

func (s *UpdatePrivateAccessApplicationRequest) SetName(v string) *UpdatePrivateAccessApplicationRequest {
	s.Name = &v
	return s
}

func (s *UpdatePrivateAccessApplicationRequest) SetPortRanges(v []*UpdatePrivateAccessApplicationRequestPortRanges) *UpdatePrivateAccessApplicationRequest {
	s.PortRanges = v
	return s
}

func (s *UpdatePrivateAccessApplicationRequest) SetPortalDisplay(v *UpdatePrivateAccessApplicationRequestPortalDisplay) *UpdatePrivateAccessApplicationRequest {
	s.PortalDisplay = v
	return s
}

func (s *UpdatePrivateAccessApplicationRequest) SetProtocol(v string) *UpdatePrivateAccessApplicationRequest {
	s.Protocol = &v
	return s
}

func (s *UpdatePrivateAccessApplicationRequest) SetStatus(v string) *UpdatePrivateAccessApplicationRequest {
	s.Status = &v
	return s
}

func (s *UpdatePrivateAccessApplicationRequest) SetTagIds(v []*string) *UpdatePrivateAccessApplicationRequest {
	s.TagIds = v
	return s
}

func (s *UpdatePrivateAccessApplicationRequest) SetUnauthorizedAccessConfig(v *PAApplicationUnauthorizedAccessConfig) *UpdatePrivateAccessApplicationRequest {
	s.UnauthorizedAccessConfig = v
	return s
}

func (s *UpdatePrivateAccessApplicationRequest) Validate() error {
	if s.AddressGroups != nil {
		for _, item := range s.AddressGroups {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.HealthCheckConfig != nil {
		if err := s.HealthCheckConfig.Validate(); err != nil {
			return err
		}
	}
	if s.L7Config != nil {
		if err := s.L7Config.Validate(); err != nil {
			return err
		}
	}
	if s.PortRanges != nil {
		for _, item := range s.PortRanges {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
		}
	}
	if s.PortalDisplay != nil {
		if err := s.PortalDisplay.Validate(); err != nil {
			return err
		}
	}
	if s.UnauthorizedAccessConfig != nil {
		if err := s.UnauthorizedAccessConfig.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdatePrivateAccessApplicationRequestPortRanges struct {
	// The start port. The value must be less than or equal to the end port.
	//
	// example:
	//
	// 80
	Begin *int32 `json:"Begin,omitempty" xml:"Begin,omitempty"`
	// The end port. The value must be greater than or equal to the start port.
	//
	// example:
	//
	// 81
	End *int32 `json:"End,omitempty" xml:"End,omitempty"`
}

func (s UpdatePrivateAccessApplicationRequestPortRanges) String() string {
	return dara.Prettify(s)
}

func (s UpdatePrivateAccessApplicationRequestPortRanges) GoString() string {
	return s.String()
}

func (s *UpdatePrivateAccessApplicationRequestPortRanges) GetBegin() *int32 {
	return s.Begin
}

func (s *UpdatePrivateAccessApplicationRequestPortRanges) GetEnd() *int32 {
	return s.End
}

func (s *UpdatePrivateAccessApplicationRequestPortRanges) SetBegin(v int32) *UpdatePrivateAccessApplicationRequestPortRanges {
	s.Begin = &v
	return s
}

func (s *UpdatePrivateAccessApplicationRequestPortRanges) SetEnd(v int32) *UpdatePrivateAccessApplicationRequestPortRanges {
	s.End = &v
	return s
}

func (s *UpdatePrivateAccessApplicationRequestPortRanges) Validate() error {
	return dara.Validate(s)
}

type UpdatePrivateAccessApplicationRequestPortalDisplay struct {
	// Specifies whether to display the application on the desktop client portal.
	Client *bool `json:"Client,omitempty" xml:"Client,omitempty"`
	// Specifies whether to display the application on the mobile client portal.
	Mobile *bool `json:"Mobile,omitempty" xml:"Mobile,omitempty"`
	// Specifies whether to display the application on the web portal.
	Web *bool `json:"Web,omitempty" xml:"Web,omitempty"`
}

func (s UpdatePrivateAccessApplicationRequestPortalDisplay) String() string {
	return dara.Prettify(s)
}

func (s UpdatePrivateAccessApplicationRequestPortalDisplay) GoString() string {
	return s.String()
}

func (s *UpdatePrivateAccessApplicationRequestPortalDisplay) GetClient() *bool {
	return s.Client
}

func (s *UpdatePrivateAccessApplicationRequestPortalDisplay) GetMobile() *bool {
	return s.Mobile
}

func (s *UpdatePrivateAccessApplicationRequestPortalDisplay) GetWeb() *bool {
	return s.Web
}

func (s *UpdatePrivateAccessApplicationRequestPortalDisplay) SetClient(v bool) *UpdatePrivateAccessApplicationRequestPortalDisplay {
	s.Client = &v
	return s
}

func (s *UpdatePrivateAccessApplicationRequestPortalDisplay) SetMobile(v bool) *UpdatePrivateAccessApplicationRequestPortalDisplay {
	s.Mobile = &v
	return s
}

func (s *UpdatePrivateAccessApplicationRequestPortalDisplay) SetWeb(v bool) *UpdatePrivateAccessApplicationRequestPortalDisplay {
	s.Web = &v
	return s
}

func (s *UpdatePrivateAccessApplicationRequestPortalDisplay) Validate() error {
	return dara.Validate(s)
}
