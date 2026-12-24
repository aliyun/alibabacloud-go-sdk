// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMockSystemEventResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *MockSystemEventResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *MockSystemEventResponse
	GetStatusCode() *int32
	SetBody(v *MockSystemEventResponseBody) *MockSystemEventResponse
	GetBody() *MockSystemEventResponseBody
}

type MockSystemEventResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *MockSystemEventResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s MockSystemEventResponse) String() string {
	return dara.Prettify(s)
}

func (s MockSystemEventResponse) GoString() string {
	return s.String()
}

func (s *MockSystemEventResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *MockSystemEventResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *MockSystemEventResponse) GetBody() *MockSystemEventResponseBody {
	return s.Body
}

func (s *MockSystemEventResponse) SetHeaders(v map[string]*string) *MockSystemEventResponse {
	s.Headers = v
	return s
}

func (s *MockSystemEventResponse) SetStatusCode(v int32) *MockSystemEventResponse {
	s.StatusCode = &v
	return s
}

func (s *MockSystemEventResponse) SetBody(v *MockSystemEventResponseBody) *MockSystemEventResponse {
	s.Body = v
	return s
}

func (s *MockSystemEventResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
