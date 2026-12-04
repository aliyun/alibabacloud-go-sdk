// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateProjectStatusResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateProjectStatusResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateProjectStatusResponse
	GetStatusCode() *int32
	SetBody(v *UpdateProjectStatusResponseBody) *UpdateProjectStatusResponse
	GetBody() *UpdateProjectStatusResponseBody
}

type UpdateProjectStatusResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateProjectStatusResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateProjectStatusResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateProjectStatusResponse) GoString() string {
	return s.String()
}

func (s *UpdateProjectStatusResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateProjectStatusResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateProjectStatusResponse) GetBody() *UpdateProjectStatusResponseBody {
	return s.Body
}

func (s *UpdateProjectStatusResponse) SetHeaders(v map[string]*string) *UpdateProjectStatusResponse {
	s.Headers = v
	return s
}

func (s *UpdateProjectStatusResponse) SetStatusCode(v int32) *UpdateProjectStatusResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateProjectStatusResponse) SetBody(v *UpdateProjectStatusResponseBody) *UpdateProjectStatusResponse {
	s.Body = v
	return s
}

func (s *UpdateProjectStatusResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
