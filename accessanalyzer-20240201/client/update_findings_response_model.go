// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateFindingsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateFindingsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateFindingsResponse
	GetStatusCode() *int32
	SetBody(v *UpdateFindingsResponseBody) *UpdateFindingsResponse
	GetBody() *UpdateFindingsResponseBody
}

type UpdateFindingsResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateFindingsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateFindingsResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateFindingsResponse) GoString() string {
	return s.String()
}

func (s *UpdateFindingsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateFindingsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateFindingsResponse) GetBody() *UpdateFindingsResponseBody {
	return s.Body
}

func (s *UpdateFindingsResponse) SetHeaders(v map[string]*string) *UpdateFindingsResponse {
	s.Headers = v
	return s
}

func (s *UpdateFindingsResponse) SetStatusCode(v int32) *UpdateFindingsResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateFindingsResponse) SetBody(v *UpdateFindingsResponseBody) *UpdateFindingsResponse {
	s.Body = v
	return s
}

func (s *UpdateFindingsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
