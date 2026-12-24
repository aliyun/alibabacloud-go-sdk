// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSubscriptionAndNotifyStrategyRequest interface {
	dara.Model
	String() string
	GoString() string
	SetUuid(v string) *GetSubscriptionAndNotifyStrategyRequest
	GetUuid() *string
	SetWorkspace(v string) *GetSubscriptionAndNotifyStrategyRequest
	GetWorkspace() *string
}

type GetSubscriptionAndNotifyStrategyRequest struct {
	// The ID of the subscription and notification policy to be queried, which corresponds to the `uuid` field of the policy object.
	//
	// This parameter is required.
	//
	// example:
	//
	// b13a24657c2e4f30a9c85a60d2e4f173
	Uuid *string `json:"uuid,omitempty" xml:"uuid,omitempty"`
	// The identifier of the workspace where the policy resides.
	//
	// This parameter is required.
	//
	// example:
	//
	// ws-1
	Workspace *string `json:"workspace,omitempty" xml:"workspace,omitempty"`
}

func (s GetSubscriptionAndNotifyStrategyRequest) String() string {
	return dara.Prettify(s)
}

func (s GetSubscriptionAndNotifyStrategyRequest) GoString() string {
	return s.String()
}

func (s *GetSubscriptionAndNotifyStrategyRequest) GetUuid() *string {
	return s.Uuid
}

func (s *GetSubscriptionAndNotifyStrategyRequest) GetWorkspace() *string {
	return s.Workspace
}

func (s *GetSubscriptionAndNotifyStrategyRequest) SetUuid(v string) *GetSubscriptionAndNotifyStrategyRequest {
	s.Uuid = &v
	return s
}

func (s *GetSubscriptionAndNotifyStrategyRequest) SetWorkspace(v string) *GetSubscriptionAndNotifyStrategyRequest {
	s.Workspace = &v
	return s
}

func (s *GetSubscriptionAndNotifyStrategyRequest) Validate() error {
	return dara.Validate(s)
}
