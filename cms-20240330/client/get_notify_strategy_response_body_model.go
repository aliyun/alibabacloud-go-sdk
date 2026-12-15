// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetNotifyStrategyResponseBody interface {
	dara.Model
	String() string
	GoString() string
	SetNotifyStrategy(v *NotifyStrategyForView) *GetNotifyStrategyResponseBody
	GetNotifyStrategy() *NotifyStrategyForView
	SetRequestId(v string) *GetNotifyStrategyResponseBody
	GetRequestId() *string
}

type GetNotifyStrategyResponseBody struct {
	// The request body.
	NotifyStrategy *NotifyStrategyForView `json:"notifyStrategy,omitempty" xml:"notifyStrategy,omitempty"`
	// Id of the request
	//
	// example:
	//
	// 0B9377D9-C56B-5C2E-A8A4-************
	RequestId *string `json:"requestId,omitempty" xml:"requestId,omitempty"`
}

func (s GetNotifyStrategyResponseBody) String() string {
	return dara.Prettify(s)
}

func (s GetNotifyStrategyResponseBody) GoString() string {
	return s.String()
}

func (s *GetNotifyStrategyResponseBody) GetNotifyStrategy() *NotifyStrategyForView {
	return s.NotifyStrategy
}

func (s *GetNotifyStrategyResponseBody) GetRequestId() *string {
	return s.RequestId
}

func (s *GetNotifyStrategyResponseBody) SetNotifyStrategy(v *NotifyStrategyForView) *GetNotifyStrategyResponseBody {
	s.NotifyStrategy = v
	return s
}

func (s *GetNotifyStrategyResponseBody) SetRequestId(v string) *GetNotifyStrategyResponseBody {
	s.RequestId = &v
	return s
}

func (s *GetNotifyStrategyResponseBody) Validate() error {
	if s.NotifyStrategy != nil {
		if err := s.NotifyStrategy.Validate(); err != nil {
			return err
		}
	}
	return nil
}
