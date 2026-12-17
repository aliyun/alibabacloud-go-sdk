// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOpenTrialPackageRequest interface {
	dara.Model
	String() string
	GoString() string
	SetAutoCloseSwitch(v int32) *OpenTrialPackageRequest
	GetAutoCloseSwitch() *int32
}

type OpenTrialPackageRequest struct {
	// Specifies whether to automatically deactivate the trial plan upon expiration. Valid values: 1: Enabled. 0: Disabled. Default value: 1.
	//
	// example:
	//
	// 1
	AutoCloseSwitch *int32 `json:"AutoCloseSwitch,omitempty" xml:"AutoCloseSwitch,omitempty"`
}

func (s OpenTrialPackageRequest) String() string {
	return dara.Prettify(s)
}

func (s OpenTrialPackageRequest) GoString() string {
	return s.String()
}

func (s *OpenTrialPackageRequest) GetAutoCloseSwitch() *int32 {
	return s.AutoCloseSwitch
}

func (s *OpenTrialPackageRequest) SetAutoCloseSwitch(v int32) *OpenTrialPackageRequest {
	s.AutoCloseSwitch = &v
	return s
}

func (s *OpenTrialPackageRequest) Validate() error {
	return dara.Validate(s)
}
