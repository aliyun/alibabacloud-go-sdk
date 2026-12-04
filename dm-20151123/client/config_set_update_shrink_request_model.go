// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iConfigSetUpdateShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *ConfigSetUpdateShrinkRequest
	GetDescription() *string
	SetId(v string) *ConfigSetUpdateShrinkRequest
	GetId() *string
	SetIpPoolId(v string) *ConfigSetUpdateShrinkRequest
	GetIpPoolId() *string
	SetIsPublicChannelBackoff(v bool) *ConfigSetUpdateShrinkRequest
	GetIsPublicChannelBackoff() *bool
	SetName(v string) *ConfigSetUpdateShrinkRequest
	GetName() *string
	SetValidationOptionShrink(v string) *ConfigSetUpdateShrinkRequest
	GetValidationOptionShrink() *string
}

type ConfigSetUpdateShrinkRequest struct {
	// The description of the configuration set. The description can be up to 50 characters in length.
	//
	// example:
	//
	// This is a sample configuration set
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the configuration set. This parameter is required.
	//
	// example:
	//
	// a3xxxfee-f95e-459c-a15e-fd5xxxxxx1ba
	Id *string `json:"Id,omitempty" xml:"Id,omitempty"`
	// The ID of the associated IP pool. This parameter is optional.
	//
	// example:
	//
	// 55xxxcff-ff22-4c00-854b-8997xxxxxx3a
	IpPoolId *string `json:"IpPoolId,omitempty" xml:"IpPoolId,omitempty"`
	// Specifies whether to fall back to the public channel for sending when an issue occurs with the associated dedicated IP pool.
	//
	// - true: Falls back. The system excludes dedicated IPs that are throttled or blacklisted by the destination mailbox provider during each delivery attempt, and prioritizes other available IPs in the pool. If all IPs in the pool are throttled or blacklisted by the provider, the system automatically switches to the public channel to ensure delivery success. The system automatically resumes using dedicated IPs after the throttling or blacklisting is lifted.
	//
	// - false: Does not fall back. The system uses only the associated dedicated IP pool for sending. If IPs in the pool are throttled or blacklisted, the system continues to use them, which may cause delivery failures or delays, but ensures that the sending IPs are always your dedicated IPs.
	//
	// example:
	//
	// true
	IsPublicChannelBackoff *bool `json:"IsPublicChannelBackoff,omitempty" xml:"IsPublicChannelBackoff,omitempty"`
	// The name of the configuration set. This parameter is required. The name can be up to 50 characters in length and must be unique.
	//
	// example:
	//
	// demo-config
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The options for the email address validation feature.
	ValidationOptionShrink *string `json:"ValidationOption,omitempty" xml:"ValidationOption,omitempty"`
}

func (s ConfigSetUpdateShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ConfigSetUpdateShrinkRequest) GoString() string {
	return s.String()
}

func (s *ConfigSetUpdateShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *ConfigSetUpdateShrinkRequest) GetId() *string {
	return s.Id
}

func (s *ConfigSetUpdateShrinkRequest) GetIpPoolId() *string {
	return s.IpPoolId
}

func (s *ConfigSetUpdateShrinkRequest) GetIsPublicChannelBackoff() *bool {
	return s.IsPublicChannelBackoff
}

func (s *ConfigSetUpdateShrinkRequest) GetName() *string {
	return s.Name
}

func (s *ConfigSetUpdateShrinkRequest) GetValidationOptionShrink() *string {
	return s.ValidationOptionShrink
}

func (s *ConfigSetUpdateShrinkRequest) SetDescription(v string) *ConfigSetUpdateShrinkRequest {
	s.Description = &v
	return s
}

func (s *ConfigSetUpdateShrinkRequest) SetId(v string) *ConfigSetUpdateShrinkRequest {
	s.Id = &v
	return s
}

func (s *ConfigSetUpdateShrinkRequest) SetIpPoolId(v string) *ConfigSetUpdateShrinkRequest {
	s.IpPoolId = &v
	return s
}

func (s *ConfigSetUpdateShrinkRequest) SetIsPublicChannelBackoff(v bool) *ConfigSetUpdateShrinkRequest {
	s.IsPublicChannelBackoff = &v
	return s
}

func (s *ConfigSetUpdateShrinkRequest) SetName(v string) *ConfigSetUpdateShrinkRequest {
	s.Name = &v
	return s
}

func (s *ConfigSetUpdateShrinkRequest) SetValidationOptionShrink(v string) *ConfigSetUpdateShrinkRequest {
	s.ValidationOptionShrink = &v
	return s
}

func (s *ConfigSetUpdateShrinkRequest) Validate() error {
	return dara.Validate(s)
}
