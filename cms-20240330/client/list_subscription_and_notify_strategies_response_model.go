// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSubscriptionAndNotifyStrategiesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListSubscriptionAndNotifyStrategiesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListSubscriptionAndNotifyStrategiesResponse
	GetStatusCode() *int32
	SetBody(v *ListSubscriptionAndNotifyStrategiesResponseBody) *ListSubscriptionAndNotifyStrategiesResponse
	GetBody() *ListSubscriptionAndNotifyStrategiesResponseBody
}

type ListSubscriptionAndNotifyStrategiesResponse struct {
	Headers    map[string]*string                               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListSubscriptionAndNotifyStrategiesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListSubscriptionAndNotifyStrategiesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListSubscriptionAndNotifyStrategiesResponse) GoString() string {
	return s.String()
}

func (s *ListSubscriptionAndNotifyStrategiesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListSubscriptionAndNotifyStrategiesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListSubscriptionAndNotifyStrategiesResponse) GetBody() *ListSubscriptionAndNotifyStrategiesResponseBody {
	return s.Body
}

func (s *ListSubscriptionAndNotifyStrategiesResponse) SetHeaders(v map[string]*string) *ListSubscriptionAndNotifyStrategiesResponse {
	s.Headers = v
	return s
}

func (s *ListSubscriptionAndNotifyStrategiesResponse) SetStatusCode(v int32) *ListSubscriptionAndNotifyStrategiesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListSubscriptionAndNotifyStrategiesResponse) SetBody(v *ListSubscriptionAndNotifyStrategiesResponseBody) *ListSubscriptionAndNotifyStrategiesResponse {
	s.Body = v
	return s
}

func (s *ListSubscriptionAndNotifyStrategiesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
