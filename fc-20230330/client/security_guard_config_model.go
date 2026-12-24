// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSecurityGuardConfig interface {
	dara.Model
	String() string
	GoString() string
	SetEnable(v bool) *SecurityGuardConfig
	GetEnable() *bool
}

type SecurityGuardConfig struct {
	Enable *bool `json:"enable,omitempty" xml:"enable,omitempty"`
}

func (s SecurityGuardConfig) String() string {
	return dara.Prettify(s)
}

func (s SecurityGuardConfig) GoString() string {
	return s.String()
}

func (s *SecurityGuardConfig) GetEnable() *bool {
	return s.Enable
}

func (s *SecurityGuardConfig) SetEnable(v bool) *SecurityGuardConfig {
	s.Enable = &v
	return s
}

func (s *SecurityGuardConfig) Validate() error {
	return dara.Validate(s)
}
