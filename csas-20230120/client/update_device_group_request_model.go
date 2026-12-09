// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateDeviceGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDescription(v string) *UpdateDeviceGroupRequest
	GetDescription() *string
	SetDeviceGroupId(v string) *UpdateDeviceGroupRequest
	GetDeviceGroupId() *string
	SetDynamicOperator(v string) *UpdateDeviceGroupRequest
	GetDynamicOperator() *string
	SetDynamicRule(v *Rule) *UpdateDeviceGroupRequest
	GetDynamicRule() *Rule
	SetName(v string) *UpdateDeviceGroupRequest
	GetName() *string
}

type UpdateDeviceGroupRequest struct {
	// The description of the device tag. If you pass an empty string, the description is cleared. The description can contain Chinese characters, uppercase and lowercase letters, digits, spaces, periods (.), underscores (_), and hyphens (-).
	//
	// example:
	//
	// Test device group description
	Description *string `json:"Description,omitempty" xml:"Description,omitempty"`
	// The ID of the device tag.
	//
	// example:
	//
	// device-group-5191cf830a5e****
	DeviceGroupId *string `json:"DeviceGroupId,omitempty" xml:"DeviceGroupId,omitempty"`
	// Deprecated
	//
	// The operator of the dynamic device group rule.
	//
	// example:
	//
	// AND
	DynamicOperator *string `json:"DynamicOperator,omitempty" xml:"DynamicOperator,omitempty"`
	// The matching rule for the dynamic device tag.
	DynamicRule *Rule `json:"DynamicRule,omitempty" xml:"DynamicRule,omitempty"`
	// The name of the device tag. The name must be 1 to 128 characters in length and can contain Chinese characters, uppercase and lowercase letters, digits, periods (.), underscores (_), and hyphens (-). Spaces are not supported.
	//
	// example:
	//
	// example
	Name *string `json:"Name,omitempty" xml:"Name,omitempty"`
}

func (s UpdateDeviceGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateDeviceGroupRequest) GoString() string {
	return s.String()
}

func (s *UpdateDeviceGroupRequest) GetDescription() *string {
	return s.Description
}

func (s *UpdateDeviceGroupRequest) GetDeviceGroupId() *string {
	return s.DeviceGroupId
}

func (s *UpdateDeviceGroupRequest) GetDynamicOperator() *string {
	return s.DynamicOperator
}

func (s *UpdateDeviceGroupRequest) GetDynamicRule() *Rule {
	return s.DynamicRule
}

func (s *UpdateDeviceGroupRequest) GetName() *string {
	return s.Name
}

func (s *UpdateDeviceGroupRequest) SetDescription(v string) *UpdateDeviceGroupRequest {
	s.Description = &v
	return s
}

func (s *UpdateDeviceGroupRequest) SetDeviceGroupId(v string) *UpdateDeviceGroupRequest {
	s.DeviceGroupId = &v
	return s
}

func (s *UpdateDeviceGroupRequest) SetDynamicOperator(v string) *UpdateDeviceGroupRequest {
	s.DynamicOperator = &v
	return s
}

func (s *UpdateDeviceGroupRequest) SetDynamicRule(v *Rule) *UpdateDeviceGroupRequest {
	s.DynamicRule = v
	return s
}

func (s *UpdateDeviceGroupRequest) SetName(v string) *UpdateDeviceGroupRequest {
	s.Name = &v
	return s
}

func (s *UpdateDeviceGroupRequest) Validate() error {
	if s.DynamicRule != nil {
		if err := s.DynamicRule.Validate(); err != nil {
			return err
		}
	}
	return nil
}
