// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iConfigSetUpdateRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *ConfigSetUpdateRequest
	GetDescription() *string
	SetId(v string) *ConfigSetUpdateRequest
	GetId() *string
	SetIpPoolId(v string) *ConfigSetUpdateRequest
	GetIpPoolId() *string
	SetIsPublicChannelBackoff(v bool) *ConfigSetUpdateRequest
	GetIsPublicChannelBackoff() *bool
	SetName(v string) *ConfigSetUpdateRequest
	GetName() *string
	SetValidationOption(v *ConfigSetUpdateRequestValidationOption) *ConfigSetUpdateRequest
	GetValidationOption() *ConfigSetUpdateRequestValidationOption
}

type ConfigSetUpdateRequest struct {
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
	ValidationOption *ConfigSetUpdateRequestValidationOption `json:"ValidationOption,omitempty" xml:"ValidationOption,omitempty" type:"Struct"`
}

func (s ConfigSetUpdateRequest) String() string {
	return dara.Prettify(s)
}

func (s ConfigSetUpdateRequest) GoString() string {
	return s.String()
}

func (s *ConfigSetUpdateRequest) GetDescription() *string {
	return s.Description
}

func (s *ConfigSetUpdateRequest) GetId() *string {
	return s.Id
}

func (s *ConfigSetUpdateRequest) GetIpPoolId() *string {
	return s.IpPoolId
}

func (s *ConfigSetUpdateRequest) GetIsPublicChannelBackoff() *bool {
	return s.IsPublicChannelBackoff
}

func (s *ConfigSetUpdateRequest) GetName() *string {
	return s.Name
}

func (s *ConfigSetUpdateRequest) GetValidationOption() *ConfigSetUpdateRequestValidationOption {
	return s.ValidationOption
}

func (s *ConfigSetUpdateRequest) SetDescription(v string) *ConfigSetUpdateRequest {
	s.Description = &v
	return s
}

func (s *ConfigSetUpdateRequest) SetId(v string) *ConfigSetUpdateRequest {
	s.Id = &v
	return s
}

func (s *ConfigSetUpdateRequest) SetIpPoolId(v string) *ConfigSetUpdateRequest {
	s.IpPoolId = &v
	return s
}

func (s *ConfigSetUpdateRequest) SetIsPublicChannelBackoff(v bool) *ConfigSetUpdateRequest {
	s.IsPublicChannelBackoff = &v
	return s
}

func (s *ConfigSetUpdateRequest) SetName(v string) *ConfigSetUpdateRequest {
	s.Name = &v
	return s
}

func (s *ConfigSetUpdateRequest) SetValidationOption(v *ConfigSetUpdateRequestValidationOption) *ConfigSetUpdateRequest {
	s.ValidationOption = v
	return s
}

func (s *ConfigSetUpdateRequest) Validate() error {
	if s.ValidationOption != nil {
		if err := s.ValidationOption.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type ConfigSetUpdateRequestValidationOption struct {
	// Specifies whether to enable the email address validation feature.
	//
	// - true: Enabled. This corresponds to the BASIC_ONLY mode of the ValidateEmail operation.
	//
	// - false: Disabled.
	//
	// example:
	//
	// true
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
	// The list of primary validation statuses for recipient addresses that need to be blocked. The system pre-validates recipient addresses before sending. Emails whose primary validation status matches any status in this list will be rejected.
	ForbiddenStatusList []*string `json:"ForbiddenStatusList,omitempty" xml:"ForbiddenStatusList,omitempty" type:"Repeated"`
	// The list of sub-statuses for recipient address validation that need to be blocked. This provides more fine-grained blocking control than primary statuses and takes effect as a union with ForbiddenStatusList. An email is blocked if it matches any status in either list.
	ForbiddenSubStatusList []*string `json:"ForbiddenSubStatusList,omitempty" xml:"ForbiddenSubStatusList,omitempty" type:"Repeated"`
}

func (s ConfigSetUpdateRequestValidationOption) String() string {
	return dara.Prettify(s)
}

func (s ConfigSetUpdateRequestValidationOption) GoString() string {
	return s.String()
}

func (s *ConfigSetUpdateRequestValidationOption) GetEnabled() *bool {
	return s.Enabled
}

func (s *ConfigSetUpdateRequestValidationOption) GetForbiddenStatusList() []*string {
	return s.ForbiddenStatusList
}

func (s *ConfigSetUpdateRequestValidationOption) GetForbiddenSubStatusList() []*string {
	return s.ForbiddenSubStatusList
}

func (s *ConfigSetUpdateRequestValidationOption) SetEnabled(v bool) *ConfigSetUpdateRequestValidationOption {
	s.Enabled = &v
	return s
}

func (s *ConfigSetUpdateRequestValidationOption) SetForbiddenStatusList(v []*string) *ConfigSetUpdateRequestValidationOption {
	s.ForbiddenStatusList = v
	return s
}

func (s *ConfigSetUpdateRequestValidationOption) SetForbiddenSubStatusList(v []*string) *ConfigSetUpdateRequestValidationOption {
	s.ForbiddenSubStatusList = v
	return s
}

func (s *ConfigSetUpdateRequestValidationOption) Validate() error {
	return dara.Validate(s)
}
