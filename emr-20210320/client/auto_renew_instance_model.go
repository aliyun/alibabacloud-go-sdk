// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAutoRenewInstance interface {
	dara.Model
	String() string
	GoString() string
	SetAutoRenew(v bool) *AutoRenewInstance
	GetAutoRenew() *bool
	SetAutoRenewDuration(v int32) *AutoRenewInstance
	GetAutoRenewDuration() *int32
	SetAutoRenewDurationUnit(v string) *AutoRenewInstance
	GetAutoRenewDurationUnit() *string
	SetEmrAutoRenewDuration(v int32) *AutoRenewInstance
	GetEmrAutoRenewDuration() *int32
	SetEmrAutoRenewDurationUnit(v string) *AutoRenewInstance
	GetEmrAutoRenewDurationUnit() *string
	SetInstanceId(v string) *AutoRenewInstance
	GetInstanceId() *string
}

type AutoRenewInstance struct {
	// Specifies whether to enable auto-renewal. Valid values:
	//
	// - true: Enabled.
	//
	// - false: Disabled.
	//
	// Default value: false.
	//
	// example:
	//
	// true
	AutoRenew *bool `json:"AutoRenew,omitempty" xml:"AutoRenew,omitempty"`
	// The auto-renewal duration. If AutoRenewDurationUnit is set to Month, valid values are 1, 2, 3, 4, 5, 6, 7, 8, 9, 12, 24, and 36.
	//
	// example:
	//
	// 12
	AutoRenewDuration *int32 `json:"AutoRenewDuration,omitempty" xml:"AutoRenewDuration,omitempty"`
	// The unit of the auto-renewal duration. Valid values:
	//
	// - Month: months.
	//
	// - Year: years.
	//
	// example:
	//
	// Month
	AutoRenewDurationUnit *string `json:"AutoRenewDurationUnit,omitempty" xml:"AutoRenewDurationUnit,omitempty"`
	// The auto-renewal duration for EMR instances. This parameter takes effect only for Hadoop clusters. If EmrAutoRenewDurationUnit is set to Month, valid values are 1, 2, 3, 4, 5, 6, 7, 8, 9, 12, 24, and 36.
	//
	// example:
	//
	// 12
	EmrAutoRenewDuration *int32 `json:"EmrAutoRenewDuration,omitempty" xml:"EmrAutoRenewDuration,omitempty"`
	// The unit of the auto-renewal duration for EMR instances. This parameter takes effect only for Hadoop clusters. Valid values:
	//
	// - Month: months.
	//
	// - Year: years.
	//
	// example:
	//
	// Month
	EmrAutoRenewDurationUnit *string `json:"EmrAutoRenewDurationUnit,omitempty" xml:"EmrAutoRenewDurationUnit,omitempty"`
	// The node ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// i-bp1cudc25w2bfwl5****
	InstanceId *string `json:"InstanceId,omitempty" xml:"InstanceId,omitempty"`
}

func (s AutoRenewInstance) String() string {
	return dara.Prettify(s)
}

func (s AutoRenewInstance) GoString() string {
	return s.String()
}

func (s *AutoRenewInstance) GetAutoRenew() *bool {
	return s.AutoRenew
}

func (s *AutoRenewInstance) GetAutoRenewDuration() *int32 {
	return s.AutoRenewDuration
}

func (s *AutoRenewInstance) GetAutoRenewDurationUnit() *string {
	return s.AutoRenewDurationUnit
}

func (s *AutoRenewInstance) GetEmrAutoRenewDuration() *int32 {
	return s.EmrAutoRenewDuration
}

func (s *AutoRenewInstance) GetEmrAutoRenewDurationUnit() *string {
	return s.EmrAutoRenewDurationUnit
}

func (s *AutoRenewInstance) GetInstanceId() *string {
	return s.InstanceId
}

func (s *AutoRenewInstance) SetAutoRenew(v bool) *AutoRenewInstance {
	s.AutoRenew = &v
	return s
}

func (s *AutoRenewInstance) SetAutoRenewDuration(v int32) *AutoRenewInstance {
	s.AutoRenewDuration = &v
	return s
}

func (s *AutoRenewInstance) SetAutoRenewDurationUnit(v string) *AutoRenewInstance {
	s.AutoRenewDurationUnit = &v
	return s
}

func (s *AutoRenewInstance) SetEmrAutoRenewDuration(v int32) *AutoRenewInstance {
	s.EmrAutoRenewDuration = &v
	return s
}

func (s *AutoRenewInstance) SetEmrAutoRenewDurationUnit(v string) *AutoRenewInstance {
	s.EmrAutoRenewDurationUnit = &v
	return s
}

func (s *AutoRenewInstance) SetInstanceId(v string) *AutoRenewInstance {
	s.InstanceId = &v
	return s
}

func (s *AutoRenewInstance) Validate() error {
	return dara.Validate(s)
}
