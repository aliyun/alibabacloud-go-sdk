// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyUserLoginPolicyOrderRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBusinessChannel(v string) *ModifyUserLoginPolicyOrderRequest
	GetBusinessChannel() *string
	SetPolicyIds(v []*string) *ModifyUserLoginPolicyOrderRequest
	GetPolicyIds() []*string
}

type ModifyUserLoginPolicyOrderRequest struct {
	// The business channel.
	//
	// example:
	//
	// ENTERPRISE
	BusinessChannel *string `json:"BusinessChannel,omitempty" xml:"BusinessChannel,omitempty"`
	// The list of logon policy IDs arranged in the target order.
	PolicyIds []*string `json:"PolicyIds,omitempty" xml:"PolicyIds,omitempty" type:"Repeated"`
}

func (s ModifyUserLoginPolicyOrderRequest) String() string {
	return dara.Prettify(s)
}

func (s ModifyUserLoginPolicyOrderRequest) GoString() string {
	return s.String()
}

func (s *ModifyUserLoginPolicyOrderRequest) GetBusinessChannel() *string {
	return s.BusinessChannel
}

func (s *ModifyUserLoginPolicyOrderRequest) GetPolicyIds() []*string {
	return s.PolicyIds
}

func (s *ModifyUserLoginPolicyOrderRequest) SetBusinessChannel(v string) *ModifyUserLoginPolicyOrderRequest {
	s.BusinessChannel = &v
	return s
}

func (s *ModifyUserLoginPolicyOrderRequest) SetPolicyIds(v []*string) *ModifyUserLoginPolicyOrderRequest {
	s.PolicyIds = v
	return s
}

func (s *ModifyUserLoginPolicyOrderRequest) Validate() error {
	return dara.Validate(s)
}
