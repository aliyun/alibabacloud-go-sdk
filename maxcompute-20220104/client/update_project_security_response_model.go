// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateProjectSecurityResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateProjectSecurityResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateProjectSecurityResponse
	GetStatusCode() *int32
	SetBody(v *UpdateProjectSecurityResponseBody) *UpdateProjectSecurityResponse
	GetBody() *UpdateProjectSecurityResponseBody
}

type UpdateProjectSecurityResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateProjectSecurityResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateProjectSecurityResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateProjectSecurityResponse) GoString() string {
	return s.String()
}

func (s *UpdateProjectSecurityResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateProjectSecurityResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateProjectSecurityResponse) GetBody() *UpdateProjectSecurityResponseBody {
	return s.Body
}

func (s *UpdateProjectSecurityResponse) SetHeaders(v map[string]*string) *UpdateProjectSecurityResponse {
	s.Headers = v
	return s
}

func (s *UpdateProjectSecurityResponse) SetStatusCode(v int32) *UpdateProjectSecurityResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateProjectSecurityResponse) SetBody(v *UpdateProjectSecurityResponseBody) *UpdateProjectSecurityResponse {
	s.Body = v
	return s
}

func (s *UpdateProjectSecurityResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
