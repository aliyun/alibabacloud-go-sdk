// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteNotifyStrategyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetNotifyStrategyId(v string) *DeleteNotifyStrategyResponseBody
	GetNotifyStrategyId() *string
	SetRequestId(v string) *DeleteNotifyStrategyResponseBody
	GetRequestId() *string
}

type DeleteNotifyStrategyResponseBody struct {
	// The ID of the notification policy returned upon successful deletion. The value is the same as the notifyStrategyId request parameter.
	//
	// example:
	//
	// 5c3a1e8078364b4f9d11c9a2e041b782
	NotifyStrategyId *string `json:"notifyStrategyId,omitempty" xml:"notifyStrategyId,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 01A1CF20-34D7-1C52-9B6E-42C7E5A83D10
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s DeleteNotifyStrategyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s DeleteNotifyStrategyResponseBody) GoString() string {
	return s.String()
}

func (s *DeleteNotifyStrategyResponseBody) GetNotifyStrategyId() *string {
	return s.NotifyStrategyId
}

func (s *DeleteNotifyStrategyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *DeleteNotifyStrategyResponseBody) SetNotifyStrategyId(v string) *DeleteNotifyStrategyResponseBody {
	s.NotifyStrategyId = &v
	return s
}

func (s *DeleteNotifyStrategyResponseBody) SetRequestId(v string) *DeleteNotifyStrategyResponseBody {
	s.RequestId = &v
	return s
}

func (s *DeleteNotifyStrategyResponseBody) Validate() error {
	return dara.Validate(s)
}
