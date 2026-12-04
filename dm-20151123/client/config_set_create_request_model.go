// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iConfigSetCreateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *ConfigSetCreateRequest
	GetDescription() *string
	SetIpPoolId(v string) *ConfigSetCreateRequest
	GetIpPoolId() *string
	SetIsPublicChannelBackoff(v bool) *ConfigSetCreateRequest
	GetIsPublicChannelBackoff() *bool
	SetName(v string) *ConfigSetCreateRequest
	GetName() *string
	SetValidationOption(v *ConfigSetCreateRequestValidationOption) *ConfigSetCreateRequest
	GetValidationOption() *ConfigSetCreateRequestValidationOption
}

type ConfigSetCreateRequest struct {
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
	ValidationOption *ConfigSetCreateRequestValidationOption `json:"ValidationOption,omitempty" xml:"ValidationOption,omitempty" type:"Struct"`
}

func (s ConfigSetCreateRequest) String() string {
	return dara.Prettify(s)
}

func (s ConfigSetCreateRequest) GoString() string {
	return s.String()
}

func (s *ConfigSetCreateRequest) GetDescription() *string {
	return s.Description
}

func (s *ConfigSetCreateRequest) GetIpPoolId() *string {
	return s.IpPoolId
}

func (s *ConfigSetCreateRequest) GetIsPublicChannelBackoff() *bool {
	return s.IsPublicChannelBackoff
}

func (s *ConfigSetCreateRequest) GetName() *string {
	return s.Name
}

func (s *ConfigSetCreateRequest) GetValidationOption() *ConfigSetCreateRequestValidationOption {
	return s.ValidationOption
}

func (s *ConfigSetCreateRequest) SetDescription(v string) *ConfigSetCreateRequest {
	s.Description = &v
	return s
}

func (s *ConfigSetCreateRequest) SetIpPoolId(v string) *ConfigSetCreateRequest {
	s.IpPoolId = &v
	return s
}

func (s *ConfigSetCreateRequest) SetIsPublicChannelBackoff(v bool) *ConfigSetCreateRequest {
	s.IsPublicChannelBackoff = &v
	return s
}

func (s *ConfigSetCreateRequest) SetName(v string) *ConfigSetCreateRequest {
	s.Name = &v
	return s
}

func (s *ConfigSetCreateRequest) SetValidationOption(v *ConfigSetCreateRequestValidationOption) *ConfigSetCreateRequest {
	s.ValidationOption = v
	return s
}

func (s *ConfigSetCreateRequest) Validate() error {
	if s.ValidationOption != nil {
		if err := s.ValidationOption.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ConfigSetCreateRequestValidationOption struct {
	// Specifies whether to enable the email address validation feature.
	//
	// - true: Enables the feature. This is equivalent to the BASIC_ONLY mode of the ValidateEmail operation.
	//
	// - false: Disables the feature.
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
	// The list of primary validation statuses for recipient addresses to block. The system pre-validates recipient addresses before sending emails. Emails with a primary validation status in this list are rejected.
	ForbiddenStatusList []*string `json:"ForbiddenStatusList,omitempty" xml:"ForbiddenStatusList,omitempty" type:"Repeated"`
	// The list of sub-validation statuses for recipient addresses to block. This list provides finer-grained blocking control than the primary status list. It takes effect as a union with ForbiddenStatusList. An email is blocked if its status matches any value in either list.
	ForbiddenSubStatusList []*string `json:"ForbiddenSubStatusList,omitempty" xml:"ForbiddenSubStatusList,omitempty" type:"Repeated"`
}

func (s ConfigSetCreateRequestValidationOption) String() string {
	return dara.Prettify(s)
}

func (s ConfigSetCreateRequestValidationOption) GoString() string {
	return s.String()
}

func (s *ConfigSetCreateRequestValidationOption) GetEnabled() *bool {
	return s.Enabled
}

func (s *ConfigSetCreateRequestValidationOption) GetForbiddenStatusList() []*string {
	return s.ForbiddenStatusList
}

func (s *ConfigSetCreateRequestValidationOption) GetForbiddenSubStatusList() []*string {
	return s.ForbiddenSubStatusList
}

func (s *ConfigSetCreateRequestValidationOption) SetEnabled(v bool) *ConfigSetCreateRequestValidationOption {
	s.Enabled = &v
	return s
}

func (s *ConfigSetCreateRequestValidationOption) SetForbiddenStatusList(v []*string) *ConfigSetCreateRequestValidationOption {
	s.ForbiddenStatusList = v
	return s
}

func (s *ConfigSetCreateRequestValidationOption) SetForbiddenSubStatusList(v []*string) *ConfigSetCreateRequestValidationOption {
	s.ForbiddenSubStatusList = v
	return s
}

func (s *ConfigSetCreateRequestValidationOption) Validate() error {
	return dara.Validate(s)
}
