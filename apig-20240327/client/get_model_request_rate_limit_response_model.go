// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetModelRequestRateLimitResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetModelRequestRateLimitResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetModelRequestRateLimitResponse
	GetStatusCode() *int32
	SetBody(v *GetModelRequestRateLimitResponseBody) *GetModelRequestRateLimitResponse
	GetBody() *GetModelRequestRateLimitResponseBody
}

type GetModelRequestRateLimitResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetModelRequestRateLimitResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetModelRequestRateLimitResponse) String() string {
	return dara.Prettify(s)
}

func (s GetModelRequestRateLimitResponse) GoString() string {
	return s.String()
}

func (s *GetModelRequestRateLimitResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetModelRequestRateLimitResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetModelRequestRateLimitResponse) GetBody() *GetModelRequestRateLimitResponseBody {
	return s.Body
}

func (s *GetModelRequestRateLimitResponse) SetHeaders(v map[string]*string) *GetModelRequestRateLimitResponse {
	s.Headers = v
	return s
}

func (s *GetModelRequestRateLimitResponse) SetStatusCode(v int32) *GetModelRequestRateLimitResponse {
	s.StatusCode = &v
	return s
}

func (s *GetModelRequestRateLimitResponse) SetBody(v *GetModelRequestRateLimitResponseBody) *GetModelRequestRateLimitResponse {
	s.Body = v
	return s
}

func (s *GetModelRequestRateLimitResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
