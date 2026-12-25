// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSubscriptionAndNotifyStrategyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *SubscriptionAndNotifyStrategyForModify) *UpdateSubscriptionAndNotifyStrategyRequest
	GetBody() *SubscriptionAndNotifyStrategyForModify
	SetWorkspace(v string) *UpdateSubscriptionAndNotifyStrategyRequest
	GetWorkspace() *string
}

type UpdateSubscriptionAndNotifyStrategyRequest struct {
	// The update content of the subscription and notification policy. The uuid field specifies the target policy, and the version field is used to verify the policy version. You can specify the basic information, subscription configuration, or notification configuration to be modified.
	Body *SubscriptionAndNotifyStrategyForModify `json:"body,omitempty" xml:"body,omitempty"`
	// The identifier of the workspace to which the subscription and notification policy to be updated belongs.
	//
	// This parameter is required.
	//
	// example:
	//
	// default-cms-1234567890123456-cn-hangzhou
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s UpdateSubscriptionAndNotifyStrategyRequest) String() string {
	return dara.Prettify(s)
}

func (s UpdateSubscriptionAndNotifyStrategyRequest) GoString() string {
	return s.String()
}

func (s *UpdateSubscriptionAndNotifyStrategyRequest) GetBody() *SubscriptionAndNotifyStrategyForModify {
	return s.Body
}

func (s *UpdateSubscriptionAndNotifyStrategyRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *UpdateSubscriptionAndNotifyStrategyRequest) SetBody(v *SubscriptionAndNotifyStrategyForModify) *UpdateSubscriptionAndNotifyStrategyRequest {
	s.Body = v
	return s
}

func (s *UpdateSubscriptionAndNotifyStrategyRequest) SetWorkspace(v string) *UpdateSubscriptionAndNotifyStrategyRequest {
	s.Workspace = &v
	return s
}

func (s *UpdateSubscriptionAndNotifyStrategyRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
