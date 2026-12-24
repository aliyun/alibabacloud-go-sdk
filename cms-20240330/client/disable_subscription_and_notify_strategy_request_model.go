// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableSubscriptionAndNotifyStrategyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetWorkspace(v string) *DisableSubscriptionAndNotifyStrategyRequest
	GetWorkspace() *string
}

type DisableSubscriptionAndNotifyStrategyRequest struct {
	// The identifier of the workspace to which the policies to be disabled belong. The identifier can be up to 64 characters in length and can contain letters, digits, underscores (_), and hyphens (-).
	//
	// This parameter is required.
	//
	// example:
	//
	// test-workspace
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s DisableSubscriptionAndNotifyStrategyRequest) String() string {
	return dara.Prettify(s)
}

func (s DisableSubscriptionAndNotifyStrategyRequest) GoString() string {
	return s.String()
}

func (s *DisableSubscriptionAndNotifyStrategyRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *DisableSubscriptionAndNotifyStrategyRequest) SetWorkspace(v string) *DisableSubscriptionAndNotifyStrategyRequest {
	s.Workspace = &v
	return s
}

func (s *DisableSubscriptionAndNotifyStrategyRequest) Validate() error {
	return dara.Validate(s)
}
