// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateModelRequestRateLimitResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateModelRequestRateLimitResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateModelRequestRateLimitResponse
	GetStatusCode() *int32
	SetBody(v *UpdateModelRequestRateLimitResponseBody) *UpdateModelRequestRateLimitResponse
	GetBody() *UpdateModelRequestRateLimitResponseBody
}

type UpdateModelRequestRateLimitResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateModelRequestRateLimitResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateModelRequestRateLimitResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateModelRequestRateLimitResponse) GoString() string {
	return s.String()
}

func (s *UpdateModelRequestRateLimitResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateModelRequestRateLimitResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateModelRequestRateLimitResponse) GetBody() *UpdateModelRequestRateLimitResponseBody {
	return s.Body
}

func (s *UpdateModelRequestRateLimitResponse) SetHeaders(v map[string]*string) *UpdateModelRequestRateLimitResponse {
	s.Headers = v
	return s
}

func (s *UpdateModelRequestRateLimitResponse) SetStatusCode(v int32) *UpdateModelRequestRateLimitResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateModelRequestRateLimitResponse) SetBody(v *UpdateModelRequestRateLimitResponseBody) *UpdateModelRequestRateLimitResponse {
	s.Body = v
	return s
}

func (s *UpdateModelRequestRateLimitResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
