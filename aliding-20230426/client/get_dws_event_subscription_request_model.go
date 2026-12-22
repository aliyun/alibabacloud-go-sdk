// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDwsEventSubscriptionRequest interface {
	dara.Model
	String() string
	GoString() string
	SetSubscriptionId(v string) *GetDwsEventSubscriptionRequest
	GetSubscriptionId() *string
}

type GetDwsEventSubscriptionRequest struct {
	// This parameter is required.
	//
	// example:
	//
	// asub_7c8b6e4f574c40acb1be73580cb29041
	SubscriptionId *string `json:"subscriptionId,omitempty" xml:"subscriptionId,omitempty"`
}

func (s GetDwsEventSubscriptionRequest) String() string {
	return dara.Prettify(s)
}

func (s GetDwsEventSubscriptionRequest) GoString() string {
	return s.String()
}

func (s *GetDwsEventSubscriptionRequest) GetSubscriptionId() *string {
	return s.SubscriptionId
}

func (s *GetDwsEventSubscriptionRequest) SetSubscriptionId(v string) *GetDwsEventSubscriptionRequest {
	s.SubscriptionId = &v
	return s
}

func (s *GetDwsEventSubscriptionRequest) Validate() error {
	return dara.Validate(s)
}
