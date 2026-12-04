// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSwitchToPrimaryInstanceRequest interface {
	dara.Model
	String() string
	GoString() string
	SetDBInstanceId(v string) *SwitchToPrimaryInstanceRequest
	GetDBInstanceId() *string
	SetEffectiveTime(v string) *SwitchToPrimaryInstanceRequest
	GetEffectiveTime() *string
	SetForceSwitch(v bool) *SwitchToPrimaryInstanceRequest
	GetForceSwitch() *bool
}

type SwitchToPrimaryInstanceRequest struct {
	// The instance ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// rd-7xv8f2zcia0e4****
	DBInstanceId *string `json:"DBInstanceId,omitempty" xml:"DBInstanceId,omitempty"`
	// The effective period. Valid values:
	//
	// 	- **Immediate**: Execute immediately.
	//
	// 	- **MaintainTime**: Execute within the maintenance window.
	//
	// Default value: **Immediate**.
	//
	// example:
	//
	// Immediate
	EffectiveTime *string `json:"EffectiveTime,omitempty" xml:"EffectiveTime,omitempty"`
	// The switchover method. Valid values:
	//
	// **true**: forcible switchover.
	//
	// **false**: normal switchover.
	//
	// example:
	//
	// false
	ForceSwitch *bool `json:"ForceSwitch,omitempty" xml:"ForceSwitch,omitempty"`
}

func (s SwitchToPrimaryInstanceRequest) String() string {
	return dara.Prettify(s)
}

func (s SwitchToPrimaryInstanceRequest) GoString() string {
	return s.String()
}

func (s *SwitchToPrimaryInstanceRequest) GetDBInstanceId() *string {
	return s.DBInstanceId
}

func (s *SwitchToPrimaryInstanceRequest) GetEffectiveTime() *string {
	return s.EffectiveTime
}

func (s *SwitchToPrimaryInstanceRequest) GetForceSwitch() *bool {
	return s.ForceSwitch
}

func (s *SwitchToPrimaryInstanceRequest) SetDBInstanceId(v string) *SwitchToPrimaryInstanceRequest {
	s.DBInstanceId = &v
	return s
}

func (s *SwitchToPrimaryInstanceRequest) SetEffectiveTime(v string) *SwitchToPrimaryInstanceRequest {
	s.EffectiveTime = &v
	return s
}

func (s *SwitchToPrimaryInstanceRequest) SetForceSwitch(v bool) *SwitchToPrimaryInstanceRequest {
	s.ForceSwitch = &v
	return s
}

func (s *SwitchToPrimaryInstanceRequest) Validate() error {
	return dara.Validate(s)
}
