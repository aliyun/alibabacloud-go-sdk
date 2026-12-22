// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUnsubscribeDwsEventResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UnsubscribeDwsEventResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UnsubscribeDwsEventResponse
	GetStatusCode() *int32
	SetBody(v *UnsubscribeDwsEventResponseBody) *UnsubscribeDwsEventResponse
	GetBody() *UnsubscribeDwsEventResponseBody
}

type UnsubscribeDwsEventResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UnsubscribeDwsEventResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UnsubscribeDwsEventResponse) String() string {
	return dara.Prettify(s)
}

func (s UnsubscribeDwsEventResponse) GoString() string {
	return s.String()
}

func (s *UnsubscribeDwsEventResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UnsubscribeDwsEventResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UnsubscribeDwsEventResponse) GetBody() *UnsubscribeDwsEventResponseBody {
	return s.Body
}

func (s *UnsubscribeDwsEventResponse) SetHeaders(v map[string]*string) *UnsubscribeDwsEventResponse {
	s.Headers = v
	return s
}

func (s *UnsubscribeDwsEventResponse) SetStatusCode(v int32) *UnsubscribeDwsEventResponse {
	s.StatusCode = &v
	return s
}

func (s *UnsubscribeDwsEventResponse) SetBody(v *UnsubscribeDwsEventResponseBody) *UnsubscribeDwsEventResponse {
	s.Body = v
	return s
}

func (s *UnsubscribeDwsEventResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
