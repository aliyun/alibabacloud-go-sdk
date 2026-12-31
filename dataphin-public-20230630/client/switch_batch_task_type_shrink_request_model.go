// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSwitchBatchTaskTypeShrinkRequest interface {
	dara.Model
	String() string
	GoString() string
	SetOpTenantId(v int64) *SwitchBatchTaskTypeShrinkRequest
	GetOpTenantId() *int64
	SetOpUserId(v string) *SwitchBatchTaskTypeShrinkRequest
	GetOpUserId() *string
	SetSwitchCommandShrink(v string) *SwitchBatchTaskTypeShrinkRequest
	GetSwitchCommandShrink() *string
}

type SwitchBatchTaskTypeShrinkRequest struct {
	// The tenant ID.
	//
	// This parameter is required.
	//
	// example:
	//
	// 30001011
	OpTenantId *int64 `json:"OpTenantId,omitempty" xml:"OpTenantId,omitempty"`
	// The ID of the operator.
	//
	// example:
	//
	// 30001011
	OpUserId *string `json:"OpUserId,omitempty" xml:"OpUserId,omitempty"`
	// The command to switch the offline task type.
	SwitchCommandShrink *string `json:"SwitchCommand,omitempty" xml:"SwitchCommand,omitempty"`
}

func (s SwitchBatchTaskTypeShrinkRequest) String() string {
	return dara.Prettify(s)
}

func (s SwitchBatchTaskTypeShrinkRequest) GoString() string {
	return s.String()
}

func (s *SwitchBatchTaskTypeShrinkRequest) GetOpTenantId() *int64 {
	return s.OpTenantId
}

func (s *SwitchBatchTaskTypeShrinkRequest) GetOpUserId() *string {
	return s.OpUserId
}

func (s *SwitchBatchTaskTypeShrinkRequest) GetSwitchCommandShrink() *string {
	return s.SwitchCommandShrink
}

func (s *SwitchBatchTaskTypeShrinkRequest) SetOpTenantId(v int64) *SwitchBatchTaskTypeShrinkRequest {
	s.OpTenantId = &v
	return s
}

func (s *SwitchBatchTaskTypeShrinkRequest) SetOpUserId(v string) *SwitchBatchTaskTypeShrinkRequest {
	s.OpUserId = &v
	return s
}

func (s *SwitchBatchTaskTypeShrinkRequest) SetSwitchCommandShrink(v string) *SwitchBatchTaskTypeShrinkRequest {
	s.SwitchCommandShrink = &v
	return s
}

func (s *SwitchBatchTaskTypeShrinkRequest) Validate() error {
	return dara.Validate(s)
}
