// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubscribeDwsEventResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SubscribeDwsEventResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SubscribeDwsEventResponse
	GetStatusCode() *int32
	SetBody(v *SubscribeDwsEventResponseBody) *SubscribeDwsEventResponse
	GetBody() *SubscribeDwsEventResponseBody
}

type SubscribeDwsEventResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SubscribeDwsEventResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SubscribeDwsEventResponse) String() string {
	return dara.Prettify(s)
}

func (s SubscribeDwsEventResponse) GoString() string {
	return s.String()
}

func (s *SubscribeDwsEventResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SubscribeDwsEventResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SubscribeDwsEventResponse) GetBody() *SubscribeDwsEventResponseBody {
	return s.Body
}

func (s *SubscribeDwsEventResponse) SetHeaders(v map[string]*string) *SubscribeDwsEventResponse {
	s.Headers = v
	return s
}

func (s *SubscribeDwsEventResponse) SetStatusCode(v int32) *SubscribeDwsEventResponse {
	s.StatusCode = &v
	return s
}

func (s *SubscribeDwsEventResponse) SetBody(v *SubscribeDwsEventResponseBody) *SubscribeDwsEventResponse {
	s.Body = v
	return s
}

func (s *SubscribeDwsEventResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
