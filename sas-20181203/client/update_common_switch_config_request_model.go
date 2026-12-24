// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateCommonSwitchConfigRequest interface {
	dara.Model
	String() string
	GoString() string
	SetResourceDirectoryAccountId(v int64) *UpdateCommonSwitchConfigRequest
	GetResourceDirectoryAccountId() *int64
	SetTargetDefault(v string) *UpdateCommonSwitchConfigRequest
	GetTargetDefault() *string
	SetType(v string) *UpdateCommonSwitchConfigRequest
	GetType() *string
}

type UpdateCommonSwitchConfigRequest struct {
	// The ID of the member accounts in the resource folder (Alibaba Cloud account). You can invoke the [DescribeMonitorAccounts](~~DescribeMonitorAccounts~~) operation to obtain this parameter.
	//
	// example:
	//
	// 1766185894104675
	ResourceDirectoryAccountId *int64 `json:"ResourceDirectoryAccountId,omitempty" xml:"ResourceDirectoryAccountId,omitempty"`
	// Specifies whether the switch takes effect by default. Valid values:
	//
	// - **add**: The switch takes effect by default for newly added servers.
	//
	// - **del**: The switch does not take effect by default for newly added servers.
	//
	// example:
	//
	// add
	TargetDefault *string `json:"TargetDefault,omitempty" xml:"TargetDefault,omitempty"`
	// The general switch type. You can obtain this parameter from the SwitchId response parameter of the [ListClientUserDefineRules](~~ListClientUserDefineRules~~) and [ListSystemClientRules](~~ListSystemClientRules~~) operations.
	//
	// example:
	//
	// USER-DEFINE-RULE-SWITCH-TYPE_190****
	Type *string `json:"Type,omitempty" xml:"Type,omitempty"`
}

func (s UpdateCommonSwitchConfigRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateCommonSwitchConfigRequest) GoString() string {
	return s.String()
}

func (s *UpdateCommonSwitchConfigRequest) GetResourceDirectoryAccountId() *int64 {
	return s.ResourceDirectoryAccountId
}

func (s *UpdateCommonSwitchConfigRequest) GetTargetDefault() *string {
	return s.TargetDefault
}

func (s *UpdateCommonSwitchConfigRequest) GetType() *string {
	return s.Type
}

func (s *UpdateCommonSwitchConfigRequest) SetResourceDirectoryAccountId(v int64) *UpdateCommonSwitchConfigRequest {
	s.ResourceDirectoryAccountId = &v
	return s
}

func (s *UpdateCommonSwitchConfigRequest) SetTargetDefault(v string) *UpdateCommonSwitchConfigRequest {
	s.TargetDefault = &v
	return s
}

func (s *UpdateCommonSwitchConfigRequest) SetType(v string) *UpdateCommonSwitchConfigRequest {
	s.Type = &v
	return s
}

func (s *UpdateCommonSwitchConfigRequest) Validate() error {
	return dara.Validate(s)
}
