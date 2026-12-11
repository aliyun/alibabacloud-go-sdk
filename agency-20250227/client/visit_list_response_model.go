// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iVisitListResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *VisitListResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *VisitListResponse
	GetStatusCode() *int32
	SetBody(v *VisitListResponseBody) *VisitListResponse
	GetBody() *VisitListResponseBody
}

type VisitListResponse struct {
	Headers    map[string]*string     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *VisitListResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s VisitListResponse) String() string {
	return dara.Prettify(s)
}

func (s VisitListResponse) GoString() string {
	return s.String()
}

func (s *VisitListResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *VisitListResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *VisitListResponse) GetBody() *VisitListResponseBody {
	return s.Body
}

func (s *VisitListResponse) SetHeaders(v map[string]*string) *VisitListResponse {
	s.Headers = v
	return s
}

func (s *VisitListResponse) SetStatusCode(v int32) *VisitListResponse {
	s.StatusCode = &v
	return s
}

func (s *VisitListResponse) SetBody(v *VisitListResponseBody) *VisitListResponse {
	s.Body = v
	return s
}

func (s *VisitListResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
