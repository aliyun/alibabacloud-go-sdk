// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateNotifyStrategyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetNotifyStrategyId(v string) *CreateNotifyStrategyResponseBody
	GetNotifyStrategyId() *string
	SetRequestId(v string) *CreateNotifyStrategyResponseBody
	GetRequestId() *string
}

type CreateNotifyStrategyResponseBody struct {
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
	// 0CEC5375-C554-562B-A65F-***
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s CreateNotifyStrategyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s CreateNotifyStrategyResponseBody) GoString() string {
	return s.String()
}

func (s *CreateNotifyStrategyResponseBody) GetNotifyStrategyId() *string {
	return s.NotifyStrategyId
}

func (s *CreateNotifyStrategyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *CreateNotifyStrategyResponseBody) SetNotifyStrategyId(v string) *CreateNotifyStrategyResponseBody {
	s.NotifyStrategyId = &v
	return s
}

func (s *CreateNotifyStrategyResponseBody) SetRequestId(v string) *CreateNotifyStrategyResponseBody {
	s.RequestId = &v
	return s
}

func (s *CreateNotifyStrategyResponseBody) Validate() error {
	return dara.Validate(s)
}
