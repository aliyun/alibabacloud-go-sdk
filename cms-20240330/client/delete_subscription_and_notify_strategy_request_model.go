// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSubscriptionAndNotifyStrategyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetUuid(v string) *DeleteSubscriptionAndNotifyStrategyRequest
	GetUuid() *string
	SetWorkspace(v string) *DeleteSubscriptionAndNotifyStrategyRequest
	GetWorkspace() *string
}

type DeleteSubscriptionAndNotifyStrategyRequest struct {
	// The UUID of the subscription and notification policy to be deleted. The policy must belong to the workspace specified by workspace. The value cannot be empty and can be up to 64 characters in length. It can contain only letters, digits, underscores (_), and hyphens (-).
	//
	// This parameter is required.
	//
	// example:
	//
	// e7a1c9b26d3f4e859ab137cdf60e4d22
	Uuid *string `json:"uuid,omitempty" xml:"uuid,omitempty"`
	// The identifier of the workspace to which the policy to be deleted belongs. The value can be up to 64 characters in length and can contain only letters, digits, underscores (_), and hyphens (-).
	//
	// This parameter is required.
	//
	// example:
	//
	// test-workspace
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s DeleteSubscriptionAndNotifyStrategyRequest) String() string {
	return dara.Prettify(s)
}

func (s DeleteSubscriptionAndNotifyStrategyRequest) GoString() string {
	return s.String()
}

func (s *DeleteSubscriptionAndNotifyStrategyRequest) GetUuid() *string {
	return s.Uuid
}

func (s *DeleteSubscriptionAndNotifyStrategyRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *DeleteSubscriptionAndNotifyStrategyRequest) SetUuid(v string) *DeleteSubscriptionAndNotifyStrategyRequest {
	s.Uuid = &v
	return s
}

func (s *DeleteSubscriptionAndNotifyStrategyRequest) SetWorkspace(v string) *DeleteSubscriptionAndNotifyStrategyRequest {
	s.Workspace = &v
	return s
}

func (s *DeleteSubscriptionAndNotifyStrategyRequest) Validate() error {
	return dara.Validate(s)
}
