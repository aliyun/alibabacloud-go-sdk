// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableSubscriptionAndNotifyStrategyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DisableSubscriptionAndNotifyStrategyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DisableSubscriptionAndNotifyStrategyResponse
	GetStatusCode() *int32
	SetBody(v *DisableSubscriptionAndNotifyStrategyResponseBody) *DisableSubscriptionAndNotifyStrategyResponse
	GetBody() *DisableSubscriptionAndNotifyStrategyResponseBody
}

type DisableSubscriptionAndNotifyStrategyResponse struct {
	Headers    map[string]*string                                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DisableSubscriptionAndNotifyStrategyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DisableSubscriptionAndNotifyStrategyResponse) String() string {
	return dara.Prettify(s)
}

func (s DisableSubscriptionAndNotifyStrategyResponse) GoString() string {
	return s.String()
}

func (s *DisableSubscriptionAndNotifyStrategyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DisableSubscriptionAndNotifyStrategyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DisableSubscriptionAndNotifyStrategyResponse) GetBody() *DisableSubscriptionAndNotifyStrategyResponseBody {
	return s.Body
}

func (s *DisableSubscriptionAndNotifyStrategyResponse) SetHeaders(v map[string]*string) *DisableSubscriptionAndNotifyStrategyResponse {
	s.Headers = v
	return s
}

func (s *DisableSubscriptionAndNotifyStrategyResponse) SetStatusCode(v int32) *DisableSubscriptionAndNotifyStrategyResponse {
	s.StatusCode = &v
	return s
}

func (s *DisableSubscriptionAndNotifyStrategyResponse) SetBody(v *DisableSubscriptionAndNotifyStrategyResponseBody) *DisableSubscriptionAndNotifyStrategyResponse {
	s.Body = v
	return s
}

func (s *DisableSubscriptionAndNotifyStrategyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
