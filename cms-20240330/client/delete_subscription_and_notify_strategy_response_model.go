// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteSubscriptionAndNotifyStrategyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteSubscriptionAndNotifyStrategyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteSubscriptionAndNotifyStrategyResponse
	GetStatusCode() *int32
	SetBody(v *DeleteSubscriptionAndNotifyStrategyResponseBody) *DeleteSubscriptionAndNotifyStrategyResponse
	GetBody() *DeleteSubscriptionAndNotifyStrategyResponseBody
}

type DeleteSubscriptionAndNotifyStrategyResponse struct {
	Headers    map[string]*string                               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteSubscriptionAndNotifyStrategyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteSubscriptionAndNotifyStrategyResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteSubscriptionAndNotifyStrategyResponse) GoString() string {
	return s.String()
}

func (s *DeleteSubscriptionAndNotifyStrategyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteSubscriptionAndNotifyStrategyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteSubscriptionAndNotifyStrategyResponse) GetBody() *DeleteSubscriptionAndNotifyStrategyResponseBody {
	return s.Body
}

func (s *DeleteSubscriptionAndNotifyStrategyResponse) SetHeaders(v map[string]*string) *DeleteSubscriptionAndNotifyStrategyResponse {
	s.Headers = v
	return s
}

func (s *DeleteSubscriptionAndNotifyStrategyResponse) SetStatusCode(v int32) *DeleteSubscriptionAndNotifyStrategyResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteSubscriptionAndNotifyStrategyResponse) SetBody(v *DeleteSubscriptionAndNotifyStrategyResponseBody) *DeleteSubscriptionAndNotifyStrategyResponse {
	s.Body = v
	return s
}

func (s *DeleteSubscriptionAndNotifyStrategyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
