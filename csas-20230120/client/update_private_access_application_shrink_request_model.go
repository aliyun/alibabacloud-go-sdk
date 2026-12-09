// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdatePrivateAccessApplicationShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAddressGroups(v []*AddressGroup) *UpdatePrivateAccessApplicationShrinkRequest
	GetAddressGroups() []*AddressGroup
	SetAddresses(v []*string) *UpdatePrivateAccessApplicationShrinkRequest
	GetAddresses() []*string
	SetApplicationId(v string) *UpdatePrivateAccessApplicationShrinkRequest
	GetApplicationId() *string
	SetConfigMode(v string) *UpdatePrivateAccessApplicationShrinkRequest
	GetConfigMode() *string
	SetDescription(v string) *UpdatePrivateAccessApplicationShrinkRequest
	GetDescription() *string
	SetHealthCheckConfigShrink(v string) *UpdatePrivateAccessApplicationShrinkRequest
	GetHealthCheckConfigShrink() *string
	SetHealthCheckMode(v string) *UpdatePrivateAccessApplicationShrinkRequest
	GetHealthCheckMode() *string
	SetL7ConfigShrink(v string) *UpdatePrivateAccessApplicationShrinkRequest
	GetL7ConfigShrink() *string
	SetL7ProxyDomainAutomaticPrefix(v string) *UpdatePrivateAccessApplicationShrinkRequest
	GetL7ProxyDomainAutomaticPrefix() *string
	SetL7ProxyDomainCustom(v string) *UpdatePrivateAccessApplicationShrinkRequest
	GetL7ProxyDomainCustom() *string
	SetL7ProxyDomainPrivate(v string) *UpdatePrivateAccessApplicationShrinkRequest
	GetL7ProxyDomainPrivate() *string
	SetModifyType(v string) *UpdatePrivateAccessApplicationShrinkRequest
	GetModifyType() *string
	SetName(v string) *UpdatePrivateAccessApplicationShrinkRequest
	GetName() *string
	SetPortRanges(v []*UpdatePrivateAccessApplicationShrinkRequestPortRanges) *UpdatePrivateAccessApplicationShrinkRequest
	GetPortRanges() []*UpdatePrivateAccessApplicationShrinkRequestPortRanges
	SetPortalDisplayShrink(v string) *UpdatePrivateAccessApplicationShrinkRequest
	GetPortalDisplayShrink() *string
	SetProtocol(v string) *UpdatePrivateAccessApplicationShrinkRequest
	GetProtocol() *string
	SetStatus(v string) *UpdatePrivateAccessApplicationShrinkRequest
	GetStatus() *string
	SetTagIds(v []*string) *UpdatePrivateAccessApplicationShrinkRequest
	GetTagIds() []*string
	SetUnauthorizedAccessConfigShrink(v string) *UpdatePrivateAccessApplicationShrinkRequest
	GetUnauthorizedAccessConfigShrink() *string
}

type UpdatePrivateAccessApplicationShrinkRequest struct {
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
	HealthCheckConfigShrink *string `json:"HealthCheckConfig,omitempty" xml:"HealthCheckConfig,omitempty"`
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
	L7ConfigShrink *string `json:"L7Config,omitempty" xml:"L7Config,omitempty"`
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
	PortRanges []*UpdatePrivateAccessApplicationShrinkRequestPortRanges `json:"PortRanges,omitempty" xml:"PortRanges,omitempty" type:"Repeated"`
	// The display tags of the application portal by client type. If Web is selected, the application must be configured with only one address and one port.
	PortalDisplayShrink *string `json:"PortalDisplay,omitempty" xml:"PortalDisplay,omitempty"`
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
	UnauthorizedAccessConfigShrink *string `json:"UnauthorizedAccessConfig,omitempty" xml:"UnauthorizedAccessConfig,omitempty"`
}

func (s UpdatePrivateAccessApplicationShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdatePrivateAccessApplicationShrinkRequest) GoString() string {
	return s.String()
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) GetAddressGroups() []*AddressGroup {
	return s.AddressGroups
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) GetAddresses() []*string {
	return s.Addresses
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) GetApplicationId() *string {
	return s.ApplicationId
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) GetConfigMode() *string {
	return s.ConfigMode
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) GetHealthCheckConfigShrink() *string {
	return s.HealthCheckConfigShrink
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) GetHealthCheckMode() *string {
	return s.HealthCheckMode
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) GetL7ConfigShrink() *string {
	return s.L7ConfigShrink
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) GetL7ProxyDomainAutomaticPrefix() *string {
	return s.L7ProxyDomainAutomaticPrefix
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) GetL7ProxyDomainCustom() *string {
	return s.L7ProxyDomainCustom
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) GetL7ProxyDomainPrivate() *string {
	return s.L7ProxyDomainPrivate
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) GetModifyType() *string {
	return s.ModifyType
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) GetName() *string {
	return s.Name
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) GetPortRanges() []*UpdatePrivateAccessApplicationShrinkRequestPortRanges {
	return s.PortRanges
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) GetPortalDisplayShrink() *string {
	return s.PortalDisplayShrink
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) GetProtocol() *string {
	return s.Protocol
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) GetStatus() *string {
	return s.Status
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) GetTagIds() []*string {
	return s.TagIds
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) GetUnauthorizedAccessConfigShrink() *string {
	return s.UnauthorizedAccessConfigShrink
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) SetAddressGroups(v []*AddressGroup) *UpdatePrivateAccessApplicationShrinkRequest {
	s.AddressGroups = v
	return s
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) SetAddresses(v []*string) *UpdatePrivateAccessApplicationShrinkRequest {
	s.Addresses = v
	return s
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) SetApplicationId(v string) *UpdatePrivateAccessApplicationShrinkRequest {
	s.ApplicationId = &v
	return s
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) SetConfigMode(v string) *UpdatePrivateAccessApplicationShrinkRequest {
	s.ConfigMode = &v
	return s
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) SetDescription(v string) *UpdatePrivateAccessApplicationShrinkRequest {
	s.Description = &v
	return s
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) SetHealthCheckConfigShrink(v string) *UpdatePrivateAccessApplicationShrinkRequest {
	s.HealthCheckConfigShrink = &v
	return s
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) SetHealthCheckMode(v string) *UpdatePrivateAccessApplicationShrinkRequest {
	s.HealthCheckMode = &v
	return s
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) SetL7ConfigShrink(v string) *UpdatePrivateAccessApplicationShrinkRequest {
	s.L7ConfigShrink = &v
	return s
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) SetL7ProxyDomainAutomaticPrefix(v string) *UpdatePrivateAccessApplicationShrinkRequest {
	s.L7ProxyDomainAutomaticPrefix = &v
	return s
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) SetL7ProxyDomainCustom(v string) *UpdatePrivateAccessApplicationShrinkRequest {
	s.L7ProxyDomainCustom = &v
	return s
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) SetL7ProxyDomainPrivate(v string) *UpdatePrivateAccessApplicationShrinkRequest {
	s.L7ProxyDomainPrivate = &v
	return s
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) SetModifyType(v string) *UpdatePrivateAccessApplicationShrinkRequest {
	s.ModifyType = &v
	return s
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) SetName(v string) *UpdatePrivateAccessApplicationShrinkRequest {
	s.Name = &v
	return s
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) SetPortRanges(v []*UpdatePrivateAccessApplicationShrinkRequestPortRanges) *UpdatePrivateAccessApplicationShrinkRequest {
	s.PortRanges = v
	return s
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) SetPortalDisplayShrink(v string) *UpdatePrivateAccessApplicationShrinkRequest {
	s.PortalDisplayShrink = &v
	return s
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) SetProtocol(v string) *UpdatePrivateAccessApplicationShrinkRequest {
	s.Protocol = &v
	return s
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) SetStatus(v string) *UpdatePrivateAccessApplicationShrinkRequest {
	s.Status = &v
	return s
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) SetTagIds(v []*string) *UpdatePrivateAccessApplicationShrinkRequest {
	s.TagIds = v
	return s
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) SetUnauthorizedAccessConfigShrink(v string) *UpdatePrivateAccessApplicationShrinkRequest {
	s.UnauthorizedAccessConfigShrink = &v
	return s
}

func (s *UpdatePrivateAccessApplicationShrinkRequest) Validate() error {
	if s.AddressGroups != nil {
		for _, item := range s.AddressGroups {
			if item != nil {
				if err := item.Validate(); err != nil {
					return err
				}
			}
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
	return nil
}

type UpdatePrivateAccessApplicationShrinkRequestPortRanges struct {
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

func (s UpdatePrivateAccessApplicationShrinkRequestPortRanges) String() string {
	return dara.Prettify(s)
}

func (s UpdatePrivateAccessApplicationShrinkRequestPortRanges) GoString() string {
	return s.String()
}

func (s *UpdatePrivateAccessApplicationShrinkRequestPortRanges) GetBegin() *int32 {
	return s.Begin
}

func (s *UpdatePrivateAccessApplicationShrinkRequestPortRanges) GetEnd() *int32 {
	return s.End
}

func (s *UpdatePrivateAccessApplicationShrinkRequestPortRanges) SetBegin(v int32) *UpdatePrivateAccessApplicationShrinkRequestPortRanges {
	s.Begin = &v
	return s
}

func (s *UpdatePrivateAccessApplicationShrinkRequestPortRanges) SetEnd(v int32) *UpdatePrivateAccessApplicationShrinkRequestPortRanges {
	s.End = &v
	return s
}

func (s *UpdatePrivateAccessApplicationShrinkRequestPortRanges) Validate() error {
	return dara.Validate(s)
}
