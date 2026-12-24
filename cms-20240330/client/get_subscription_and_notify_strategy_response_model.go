// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetSubscriptionAndNotifyStrategyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetSubscriptionAndNotifyStrategyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetSubscriptionAndNotifyStrategyResponse
	GetStatusCode() *int32
	SetBody(v *GetSubscriptionAndNotifyStrategyResponseBody) *GetSubscriptionAndNotifyStrategyResponse
	GetBody() *GetSubscriptionAndNotifyStrategyResponseBody
}

type GetSubscriptionAndNotifyStrategyResponse struct {
	Headers    map[string]*string                            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetSubscriptionAndNotifyStrategyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetSubscriptionAndNotifyStrategyResponse) String() string {
	return dara.Prettify(s)
}

func (s GetSubscriptionAndNotifyStrategyResponse) GoString() string {
	return s.String()
}

func (s *GetSubscriptionAndNotifyStrategyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetSubscriptionAndNotifyStrategyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetSubscriptionAndNotifyStrategyResponse) GetBody() *GetSubscriptionAndNotifyStrategyResponseBody {
	return s.Body
}

func (s *GetSubscriptionAndNotifyStrategyResponse) SetHeaders(v map[string]*string) *GetSubscriptionAndNotifyStrategyResponse {
	s.Headers = v
	return s
}

func (s *GetSubscriptionAndNotifyStrategyResponse) SetStatusCode(v int32) *GetSubscriptionAndNotifyStrategyResponse {
	s.StatusCode = &v
	return s
}

func (s *GetSubscriptionAndNotifyStrategyResponse) SetBody(v *GetSubscriptionAndNotifyStrategyResponseBody) *GetSubscriptionAndNotifyStrategyResponse {
	s.Body = v
	return s
}

func (s *GetSubscriptionAndNotifyStrategyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
