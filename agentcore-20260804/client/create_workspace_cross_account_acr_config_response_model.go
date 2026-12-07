// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateWorkspaceCrossAccountAcrConfigResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateWorkspaceCrossAccountAcrConfigResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateWorkspaceCrossAccountAcrConfigResponse
	GetStatusCode() *int32
	SetBody(v *CreateWorkspaceCrossAccountAcrConfigResponseBody) *CreateWorkspaceCrossAccountAcrConfigResponse
	GetBody() *CreateWorkspaceCrossAccountAcrConfigResponseBody
}

type CreateWorkspaceCrossAccountAcrConfigResponse struct {
	Headers    map[string]*string                                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateWorkspaceCrossAccountAcrConfigResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateWorkspaceCrossAccountAcrConfigResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateWorkspaceCrossAccountAcrConfigResponse) GoString() string {
	return s.String()
}

func (s *CreateWorkspaceCrossAccountAcrConfigResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateWorkspaceCrossAccountAcrConfigResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateWorkspaceCrossAccountAcrConfigResponse) GetBody() *CreateWorkspaceCrossAccountAcrConfigResponseBody {
	return s.Body
}

func (s *CreateWorkspaceCrossAccountAcrConfigResponse) SetHeaders(v map[string]*string) *CreateWorkspaceCrossAccountAcrConfigResponse {
	s.Headers = v
	return s
}

func (s *CreateWorkspaceCrossAccountAcrConfigResponse) SetStatusCode(v int32) *CreateWorkspaceCrossAccountAcrConfigResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateWorkspaceCrossAccountAcrConfigResponse) SetBody(v *CreateWorkspaceCrossAccountAcrConfigResponseBody) *CreateWorkspaceCrossAccountAcrConfigResponse {
	s.Body = v
	return s
}

func (s *CreateWorkspaceCrossAccountAcrConfigResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
