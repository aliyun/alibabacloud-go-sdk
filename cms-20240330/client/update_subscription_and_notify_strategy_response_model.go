// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateSubscriptionAndNotifyStrategyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateSubscriptionAndNotifyStrategyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateSubscriptionAndNotifyStrategyResponse
	GetStatusCode() *int32
	SetBody(v *UpdateSubscriptionAndNotifyStrategyResponseBody) *UpdateSubscriptionAndNotifyStrategyResponse
	GetBody() *UpdateSubscriptionAndNotifyStrategyResponseBody
}

type UpdateSubscriptionAndNotifyStrategyResponse struct {
	Headers    map[string]*string                               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateSubscriptionAndNotifyStrategyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateSubscriptionAndNotifyStrategyResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateSubscriptionAndNotifyStrategyResponse) GoString() string {
	return s.String()
}

func (s *UpdateSubscriptionAndNotifyStrategyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateSubscriptionAndNotifyStrategyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateSubscriptionAndNotifyStrategyResponse) GetBody() *UpdateSubscriptionAndNotifyStrategyResponseBody {
	return s.Body
}

func (s *UpdateSubscriptionAndNotifyStrategyResponse) SetHeaders(v map[string]*string) *UpdateSubscriptionAndNotifyStrategyResponse {
	s.Headers = v
	return s
}

func (s *UpdateSubscriptionAndNotifyStrategyResponse) SetStatusCode(v int32) *UpdateSubscriptionAndNotifyStrategyResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateSubscriptionAndNotifyStrategyResponse) SetBody(v *UpdateSubscriptionAndNotifyStrategyResponseBody) *UpdateSubscriptionAndNotifyStrategyResponse {
	s.Body = v
	return s
}

func (s *UpdateSubscriptionAndNotifyStrategyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
