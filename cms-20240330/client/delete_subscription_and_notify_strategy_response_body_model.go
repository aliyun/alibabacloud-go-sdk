// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSubscriptionAndNotifyStrategyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetRequestId(v string) *DeleteSubscriptionAndNotifyStrategyResponseBody
	GetRequestId() *string
	SetSuccess(v bool) *DeleteSubscriptionAndNotifyStrategyResponseBody
	GetSuccess() *bool
	SetUuid(v string) *DeleteSubscriptionAndNotifyStrategyResponseBody
	GetUuid() *string
}

type DeleteSubscriptionAndNotifyStrategyResponseBody struct {
	// Id of the request
	//
	// example:
	//
	// 7C4A2901-2E57-4D16-A864-93F89C07B652
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
	// Indicates whether the deletion operation is successful. A value of `true` indicates success, and a value of `false` indicates failure.
	Success *bool `json:"success,omitempty" xml:"success,omitempty"`
	// The UUID of the deleted subscription and notification policy. If the deletion is successful, the value is the same as the `uuid` request parameter.
	//
	// example:
	//
	// e7a1c9b26d3f4e859ab137cdf60e4d22
	Uuid *string `json:"uuid,omitempty" xml:"uuid,omitempty"`
}

func (s DeleteSubscriptionAndNotifyStrategyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteSubscriptionAndNotifyStrategyResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteSubscriptionAndNotifyStrategyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteSubscriptionAndNotifyStrategyResponseBody) GetSuccess() *bool {
	return s.Success
}

func (s *DeleteSubscriptionAndNotifyStrategyResponseBody) GetUuid() *string {
	return s.Uuid
}

func (s *DeleteSubscriptionAndNotifyStrategyResponseBody) SetRequestId(v string) *DeleteSubscriptionAndNotifyStrategyResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteSubscriptionAndNotifyStrategyResponseBody) SetSuccess(v bool) *DeleteSubscriptionAndNotifyStrategyResponseBody {
	s.Success = &v
	return s
}

func (s *DeleteSubscriptionAndNotifyStrategyResponseBody) SetUuid(v string) *DeleteSubscriptionAndNotifyStrategyResponseBody {
	s.Uuid = &v
	return s
}

func (s *DeleteSubscriptionAndNotifyStrategyResponseBody) Validate() error {
	return dara.Validate(s)
}
