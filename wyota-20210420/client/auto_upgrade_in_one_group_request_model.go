// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAutoUpgradeInOneGroupRequest interface {
	dara.Model
	String() string
	GoString() string
	SetMainBizType(v string) *AutoUpgradeInOneGroupRequest
	GetMainBizType() *string
	SetTerminalGroupId(v string) *AutoUpgradeInOneGroupRequest
	GetTerminalGroupId() *string
	SetWakeUpByAgw(v bool) *AutoUpgradeInOneGroupRequest
	GetWakeUpByAgw() *bool
}

type AutoUpgradeInOneGroupRequest struct {
	// The main business type.
	//
	// example:
	//
	// enterprise
	MainBizType *string `json:"MainBizType,omitempty" xml:"MainBizType,omitempty"`
	// The ID of the group.
	//
	// example:
	//
	// tg-example
	TerminalGroupId *string `json:"TerminalGroupId,omitempty" xml:"TerminalGroupId,omitempty"`
	// Specifies whether to wake up terminals by using the Wuying gateway.
	WakeUpByAgw *bool `json:"WakeUpByAgw,omitempty" xml:"WakeUpByAgw,omitempty"`
}

func (s AutoUpgradeInOneGroupRequest) String() string {
	return dara.Prettify(s)
}

func (s AutoUpgradeInOneGroupRequest) GoString() string {
	return s.String()
}

func (s *AutoUpgradeInOneGroupRequest) GetMainBizType() *string {
	return s.MainBizType
}

func (s *AutoUpgradeInOneGroupRequest) GetTerminalGroupId() *string {
	return s.TerminalGroupId
}

func (s *AutoUpgradeInOneGroupRequest) GetWakeUpByAgw() *bool {
	return s.WakeUpByAgw
}

func (s *AutoUpgradeInOneGroupRequest) SetMainBizType(v string) *AutoUpgradeInOneGroupRequest {
	s.MainBizType = &v
	return s
}

func (s *AutoUpgradeInOneGroupRequest) SetTerminalGroupId(v string) *AutoUpgradeInOneGroupRequest {
	s.TerminalGroupId = &v
	return s
}

func (s *AutoUpgradeInOneGroupRequest) SetWakeUpByAgw(v bool) *AutoUpgradeInOneGroupRequest {
	s.WakeUpByAgw = &v
	return s
}

func (s *AutoUpgradeInOneGroupRequest) Validate() error {
	return dara.Validate(s)
}
