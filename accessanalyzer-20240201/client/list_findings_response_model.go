// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListFindingsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListFindingsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListFindingsResponse
	GetStatusCode() *int32
	SetBody(v *ListFindingsResponseBody) *ListFindingsResponse
	GetBody() *ListFindingsResponseBody
}

type ListFindingsResponse struct {
	Headers    map[string]*string        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListFindingsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListFindingsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListFindingsResponse) GoString() string {
	return s.String()
}

func (s *ListFindingsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListFindingsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListFindingsResponse) GetBody() *ListFindingsResponseBody {
	return s.Body
}

func (s *ListFindingsResponse) SetHeaders(v map[string]*string) *ListFindingsResponse {
	s.Headers = v
	return s
}

func (s *ListFindingsResponse) SetStatusCode(v int32) *ListFindingsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListFindingsResponse) SetBody(v *ListFindingsResponseBody) *ListFindingsResponse {
	s.Body = v
	return s
}

func (s *ListFindingsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
