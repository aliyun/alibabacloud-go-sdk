// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSubscriptionAndNotifyStrategyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetBody(v *SubscriptionAndNotifyStrategyForModify) *CreateSubscriptionAndNotifyStrategyRequest
	GetBody() *SubscriptionAndNotifyStrategyForModify
	SetWorkspace(v string) *CreateSubscriptionAndNotifyStrategyRequest
	GetWorkspace() *string
}

type CreateSubscriptionAndNotifyStrategyRequest struct {
	// The JSON configuration for creating the subscription and notification policy. `notifyStrategy` is used to configure the notification policy, and `subscription` is used to configure the associated primary subscription.
	Body *SubscriptionAndNotifyStrategyForModify `json:"body,omitempty" xml:"body,omitempty"`
	// The identifier of the workspace where the subscription and notification policy is to be created. Only letters, digits, underscores (`_`), and hyphens (`-`) are supported. The maximum length is 64 characters.
	//
	// This parameter is required.
	//
	// example:
	//
	// test-workspace
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s CreateSubscriptionAndNotifyStrategyRequest) String() string {
	return dara.Prettify(s)
}

func (s CreateSubscriptionAndNotifyStrategyRequest) GoString() string {
	return s.String()
}

func (s *CreateSubscriptionAndNotifyStrategyRequest) GetBody() *SubscriptionAndNotifyStrategyForModify {
	return s.Body
}

func (s *CreateSubscriptionAndNotifyStrategyRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *CreateSubscriptionAndNotifyStrategyRequest) SetBody(v *SubscriptionAndNotifyStrategyForModify) *CreateSubscriptionAndNotifyStrategyRequest {
	s.Body = v
	return s
}

func (s *CreateSubscriptionAndNotifyStrategyRequest) SetWorkspace(v string) *CreateSubscriptionAndNotifyStrategyRequest {
	s.Workspace = &v
	return s
}

func (s *CreateSubscriptionAndNotifyStrategyRequest) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
