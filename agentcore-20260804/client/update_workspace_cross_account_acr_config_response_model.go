// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateWorkspaceCrossAccountAcrConfigResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateWorkspaceCrossAccountAcrConfigResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateWorkspaceCrossAccountAcrConfigResponse
	GetStatusCode() *int32
	SetBody(v *UpdateWorkspaceCrossAccountAcrConfigResponseBody) *UpdateWorkspaceCrossAccountAcrConfigResponse
	GetBody() *UpdateWorkspaceCrossAccountAcrConfigResponseBody
}

type UpdateWorkspaceCrossAccountAcrConfigResponse struct {
	Headers    map[string]*string                                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateWorkspaceCrossAccountAcrConfigResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateWorkspaceCrossAccountAcrConfigResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateWorkspaceCrossAccountAcrConfigResponse) GoString() string {
	return s.String()
}

func (s *UpdateWorkspaceCrossAccountAcrConfigResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateWorkspaceCrossAccountAcrConfigResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateWorkspaceCrossAccountAcrConfigResponse) GetBody() *UpdateWorkspaceCrossAccountAcrConfigResponseBody {
	return s.Body
}

func (s *UpdateWorkspaceCrossAccountAcrConfigResponse) SetHeaders(v map[string]*string) *UpdateWorkspaceCrossAccountAcrConfigResponse {
	s.Headers = v
	return s
}

func (s *UpdateWorkspaceCrossAccountAcrConfigResponse) SetStatusCode(v int32) *UpdateWorkspaceCrossAccountAcrConfigResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateWorkspaceCrossAccountAcrConfigResponse) SetBody(v *UpdateWorkspaceCrossAccountAcrConfigResponseBody) *UpdateWorkspaceCrossAccountAcrConfigResponse {
	s.Body = v
	return s
}

func (s *UpdateWorkspaceCrossAccountAcrConfigResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
