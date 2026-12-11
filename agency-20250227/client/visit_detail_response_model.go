// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iVisitDetailResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *VisitDetailResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *VisitDetailResponse
	GetStatusCode() *int32
	SetBody(v *VisitDetailResponseBody) *VisitDetailResponse
	GetBody() *VisitDetailResponseBody
}

type VisitDetailResponse struct {
	Headers    map[string]*string       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *VisitDetailResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s VisitDetailResponse) String() string {
	return dara.Prettify(s)
}

func (s VisitDetailResponse) GoString() string {
	return s.String()
}

func (s *VisitDetailResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *VisitDetailResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *VisitDetailResponse) GetBody() *VisitDetailResponseBody {
	return s.Body
}

func (s *VisitDetailResponse) SetHeaders(v map[string]*string) *VisitDetailResponse {
	s.Headers = v
	return s
}

func (s *VisitDetailResponse) SetStatusCode(v int32) *VisitDetailResponse {
	s.StatusCode = &v
	return s
}

func (s *VisitDetailResponse) SetBody(v *VisitDetailResponseBody) *VisitDetailResponse {
	s.Body = v
	return s
}

func (s *VisitDetailResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
