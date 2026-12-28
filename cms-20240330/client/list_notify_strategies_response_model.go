// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListNotifyStrategiesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListNotifyStrategiesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListNotifyStrategiesResponse
	GetStatusCode() *int32
	SetBody(v *ListNotifyStrategiesResponseBody) *ListNotifyStrategiesResponse
	GetBody() *ListNotifyStrategiesResponseBody
}

type ListNotifyStrategiesResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListNotifyStrategiesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListNotifyStrategiesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListNotifyStrategiesResponse) GoString() string {
	return s.String()
}

func (s *ListNotifyStrategiesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListNotifyStrategiesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListNotifyStrategiesResponse) GetBody() *ListNotifyStrategiesResponseBody {
	return s.Body
}

func (s *ListNotifyStrategiesResponse) SetHeaders(v map[string]*string) *ListNotifyStrategiesResponse {
	s.Headers = v
	return s
}

func (s *ListNotifyStrategiesResponse) SetStatusCode(v int32) *ListNotifyStrategiesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListNotifyStrategiesResponse) SetBody(v *ListNotifyStrategiesResponseBody) *ListNotifyStrategiesResponse {
	s.Body = v
	return s
}

func (s *ListNotifyStrategiesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
