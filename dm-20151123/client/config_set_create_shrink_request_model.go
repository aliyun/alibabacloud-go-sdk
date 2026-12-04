// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iConfigSetCreateShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *ConfigSetCreateShrinkRequest
	GetDescription() *string
	SetIpPoolId(v string) *ConfigSetCreateShrinkRequest
	GetIpPoolId() *string
	SetIsPublicChannelBackoff(v bool) *ConfigSetCreateShrinkRequest
	GetIsPublicChannelBackoff() *bool
	SetName(v string) *ConfigSetCreateShrinkRequest
	GetName() *string
	SetValidationOptionShrink(v string) *ConfigSetCreateShrinkRequest
	GetValidationOptionShrink() *string
}

type ConfigSetCreateShrinkRequest struct {
	// The description of the configuration set. The description can be up to 50 characters in length.
	//
	// example:
	//
	// This is a sample configuration set
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the associated IP pool. This parameter is optional.
	//
	// example:
	//
	// 55xxxcff-ff22-4c00-854b-899xxxxxxe3a
	IpPoolId *string `json:"IpPoolId,omitempty" xml:"IpPoolId,omitempty"`
	// Specifies whether to fall back to the public channel when an issue occurs with the associated dedicated IP pool.
	//
	// - true: Falls back to the public channel. During each delivery attempt, the system excludes dedicated IPs that are throttled or blacklisted by the target mailbox provider and prioritizes other available IPs in the pool. If all IPs in the pool are throttled or blacklisted by the mailbox provider, the system automatically uses the public channel to ensure the delivery success rate. The system automatically resumes using dedicated IPs after the throttling or blacklisting is lifted.
	//
	// - false: Does not fall back to the public channel. The system uses only the associated dedicated IP pool. If IPs in the pool are throttled or blacklisted, the system continues to use them, which may cause delivery failures or delays but ensures that the sender IP is always your dedicated IP.
	IsPublicChannelBackoff *bool `json:"IsPublicChannelBackoff,omitempty" xml:"IsPublicChannelBackoff,omitempty"`
	// The name of the configuration set. This parameter is required. The name can be up to 50 characters in length and must be unique.
	//
	// example:
	//
	// demo-config
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
	// The options for the email address validation feature.
	//
	// if can be null:
	// false
	ValidationOptionShrink *string `json:"ValidationOption,omitempty" xml:"ValidationOption,omitempty"`
}

func (s ConfigSetCreateShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s ConfigSetCreateShrinkRequest) GoString() string {
	return s.String()
}

func (s *ConfigSetCreateShrinkRequest) GetDescription() *string {
	return s.Description
}

func (s *ConfigSetCreateShrinkRequest) GetIpPoolId() *string {
	return s.IpPoolId
}

func (s *ConfigSetCreateShrinkRequest) GetIsPublicChannelBackoff() *bool {
	return s.IsPublicChannelBackoff
}

func (s *ConfigSetCreateShrinkRequest) GetName() *string {
	return s.Name
}

func (s *ConfigSetCreateShrinkRequest) GetValidationOptionShrink() *string {
	return s.ValidationOptionShrink
}

func (s *ConfigSetCreateShrinkRequest) SetDescription(v string) *ConfigSetCreateShrinkRequest {
	s.Description = &v
	return s
}

func (s *ConfigSetCreateShrinkRequest) SetIpPoolId(v string) *ConfigSetCreateShrinkRequest {
	s.IpPoolId = &v
	return s
}

func (s *ConfigSetCreateShrinkRequest) SetIsPublicChannelBackoff(v bool) *ConfigSetCreateShrinkRequest {
	s.IsPublicChannelBackoff = &v
	return s
}

func (s *ConfigSetCreateShrinkRequest) SetName(v string) *ConfigSetCreateShrinkRequest {
	s.Name = &v
	return s
}

func (s *ConfigSetCreateShrinkRequest) SetValidationOptionShrink(v string) *ConfigSetCreateShrinkRequest {
	s.ValidationOptionShrink = &v
	return s
}

func (s *ConfigSetCreateShrinkRequest) Validate() error {
	return dara.Validate(s)
}
