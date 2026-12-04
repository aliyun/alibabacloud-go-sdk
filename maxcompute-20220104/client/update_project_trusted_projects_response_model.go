// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateProjectTrustedProjectsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateProjectTrustedProjectsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateProjectTrustedProjectsResponse
	GetStatusCode() *int32
	SetBody(v *UpdateProjectTrustedProjectsResponseBody) *UpdateProjectTrustedProjectsResponse
	GetBody() *UpdateProjectTrustedProjectsResponseBody
}

type UpdateProjectTrustedProjectsResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateProjectTrustedProjectsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateProjectTrustedProjectsResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateProjectTrustedProjectsResponse) GoString() string {
	return s.String()
}

func (s *UpdateProjectTrustedProjectsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateProjectTrustedProjectsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateProjectTrustedProjectsResponse) GetBody() *UpdateProjectTrustedProjectsResponseBody {
	return s.Body
}

func (s *UpdateProjectTrustedProjectsResponse) SetHeaders(v map[string]*string) *UpdateProjectTrustedProjectsResponse {
	s.Headers = v
	return s
}

func (s *UpdateProjectTrustedProjectsResponse) SetStatusCode(v int32) *UpdateProjectTrustedProjectsResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateProjectTrustedProjectsResponse) SetBody(v *UpdateProjectTrustedProjectsResponseBody) *UpdateProjectTrustedProjectsResponse {
	s.Body = v
	return s
}

func (s *UpdateProjectTrustedProjectsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
