// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateSubscriptionAndNotifyStrategyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateSubscriptionAndNotifyStrategyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateSubscriptionAndNotifyStrategyResponse
	GetStatusCode() *int32
	SetBody(v *CreateSubscriptionAndNotifyStrategyResponseBody) *CreateSubscriptionAndNotifyStrategyResponse
	GetBody() *CreateSubscriptionAndNotifyStrategyResponseBody
}

type CreateSubscriptionAndNotifyStrategyResponse struct {
	Headers    map[string]*string                               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateSubscriptionAndNotifyStrategyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateSubscriptionAndNotifyStrategyResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateSubscriptionAndNotifyStrategyResponse) GoString() string {
	return s.String()
}

func (s *CreateSubscriptionAndNotifyStrategyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateSubscriptionAndNotifyStrategyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateSubscriptionAndNotifyStrategyResponse) GetBody() *CreateSubscriptionAndNotifyStrategyResponseBody {
	return s.Body
}

func (s *CreateSubscriptionAndNotifyStrategyResponse) SetHeaders(v map[string]*string) *CreateSubscriptionAndNotifyStrategyResponse {
	s.Headers = v
	return s
}

func (s *CreateSubscriptionAndNotifyStrategyResponse) SetStatusCode(v int32) *CreateSubscriptionAndNotifyStrategyResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateSubscriptionAndNotifyStrategyResponse) SetBody(v *CreateSubscriptionAndNotifyStrategyResponseBody) *CreateSubscriptionAndNotifyStrategyResponse {
	s.Body = v
	return s
}

func (s *CreateSubscriptionAndNotifyStrategyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
