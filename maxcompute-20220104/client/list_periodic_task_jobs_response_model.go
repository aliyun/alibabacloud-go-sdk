// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListPeriodicTaskJobsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListPeriodicTaskJobsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListPeriodicTaskJobsResponse
	GetStatusCode() *int32
	SetBody(v *ListPeriodicTaskJobsResponseBody) *ListPeriodicTaskJobsResponse
	GetBody() *ListPeriodicTaskJobsResponseBody
}

type ListPeriodicTaskJobsResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListPeriodicTaskJobsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListPeriodicTaskJobsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListPeriodicTaskJobsResponse) GoString() string {
	return s.String()
}

func (s *ListPeriodicTaskJobsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListPeriodicTaskJobsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListPeriodicTaskJobsResponse) GetBody() *ListPeriodicTaskJobsResponseBody {
	return s.Body
}

func (s *ListPeriodicTaskJobsResponse) SetHeaders(v map[string]*string) *ListPeriodicTaskJobsResponse {
	s.Headers = v
	return s
}

func (s *ListPeriodicTaskJobsResponse) SetStatusCode(v int32) *ListPeriodicTaskJobsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListPeriodicTaskJobsResponse) SetBody(v *ListPeriodicTaskJobsResponseBody) *ListPeriodicTaskJobsResponse {
	s.Body = v
	return s
}

func (s *ListPeriodicTaskJobsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
