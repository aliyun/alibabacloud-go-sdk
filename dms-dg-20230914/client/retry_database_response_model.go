// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRetryDatabaseResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RetryDatabaseResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RetryDatabaseResponse
	GetStatusCode() *int32
	SetBody(v *RetryDatabaseResponseBody) *RetryDatabaseResponse
	GetBody() *RetryDatabaseResponseBody
}

type RetryDatabaseResponse struct {
	Headers    map[string]*string         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RetryDatabaseResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RetryDatabaseResponse) String() string {
	return dara.Prettify(s)
}

func (s RetryDatabaseResponse) GoString() string {
	return s.String()
}

func (s *RetryDatabaseResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RetryDatabaseResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RetryDatabaseResponse) GetBody() *RetryDatabaseResponseBody {
	return s.Body
}

func (s *RetryDatabaseResponse) SetHeaders(v map[string]*string) *RetryDatabaseResponse {
	s.Headers = v
	return s
}

func (s *RetryDatabaseResponse) SetStatusCode(v int32) *RetryDatabaseResponse {
	s.StatusCode = &v
	return s
}

func (s *RetryDatabaseResponse) SetBody(v *RetryDatabaseResponseBody) *RetryDatabaseResponse {
	s.Body = v
	return s
}

func (s *RetryDatabaseResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
