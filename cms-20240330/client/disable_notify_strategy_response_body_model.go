// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableNotifyStrategyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetNotifyStrategyId(v string) *DisableNotifyStrategyResponseBody
	GetNotifyStrategyId() *string
	SetRequestId(v string) *DisableNotifyStrategyResponseBody
	GetRequestId() *string
}

type DisableNotifyStrategyResponseBody struct {
	// The UUID of the notification policy.
	//
	// example:
	//
	// 12312-31-23-123-1-23123
	NotifyStrategyId *string `json:"notifyStrategyId,omitempty" xml:"notifyStrategyId,omitempty"`
	// The request ID.
	//
	// example:
	//
	// 0CEC5375-C554-562B-A65F-*****
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s DisableNotifyStrategyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DisableNotifyStrategyResponseBody) GoString() string {
	return s.String()
}

func (s *DisableNotifyStrategyResponseBody) GetNotifyStrategyId() *string {
	return s.NotifyStrategyId
}

func (s *DisableNotifyStrategyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DisableNotifyStrategyResponseBody) SetNotifyStrategyId(v string) *DisableNotifyStrategyResponseBody {
	s.NotifyStrategyId = &v
	return s
}

func (s *DisableNotifyStrategyResponseBody) SetRequestId(v string) *DisableNotifyStrategyResponseBody {
	s.RequestId = &v
	return s
}

func (s *DisableNotifyStrategyResponseBody) Validate() error {
	return dara.Validate(s)
}
