// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iNonBlockingScheduleConfig interface {
	dara.Model
	String() string
	GoString() string
	SetEnabled(v bool) *NonBlockingScheduleConfig
	GetEnabled() *bool
	SetEnabledBy(v string) *NonBlockingScheduleConfig
	GetEnabledBy() *string
}

type NonBlockingScheduleConfig struct {
	// example:
	//
	// true
	Enabled *bool `json:"Enabled,omitempty" xml:"Enabled,omitempty"`
	// example:
	//
	// quota12344
	EnabledBy *string `json:"EnabledBy,omitempty" xml:"EnabledBy,omitempty"`
}

func (s NonBlockingScheduleConfig) String() string {
	return dara.Prettify(s)
}

func (s NonBlockingScheduleConfig) GoString() string {
	return s.String()
}

func (s *NonBlockingScheduleConfig) GetEnabled() *bool {
	return s.Enabled
}

func (s *NonBlockingScheduleConfig) GetEnabledBy() *string {
	return s.EnabledBy
}

func (s *NonBlockingScheduleConfig) SetEnabled(v bool) *NonBlockingScheduleConfig {
	s.Enabled = &v
	return s
}

func (s *NonBlockingScheduleConfig) SetEnabledBy(v string) *NonBlockingScheduleConfig {
	s.EnabledBy = &v
	return s
}

func (s *NonBlockingScheduleConfig) Validate() error {
	return dara.Validate(s)
}
