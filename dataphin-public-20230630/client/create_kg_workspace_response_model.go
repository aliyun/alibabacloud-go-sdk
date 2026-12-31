// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateKgWorkspaceResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateKgWorkspaceResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateKgWorkspaceResponse
	GetStatusCode() *int32
	SetBody(v *CreateKgWorkspaceResponseBody) *CreateKgWorkspaceResponse
	GetBody() *CreateKgWorkspaceResponseBody
}

type CreateKgWorkspaceResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateKgWorkspaceResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateKgWorkspaceResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateKgWorkspaceResponse) GoString() string {
	return s.String()
}

func (s *CreateKgWorkspaceResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateKgWorkspaceResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateKgWorkspaceResponse) GetBody() *CreateKgWorkspaceResponseBody {
	return s.Body
}

func (s *CreateKgWorkspaceResponse) SetHeaders(v map[string]*string) *CreateKgWorkspaceResponse {
	s.Headers = v
	return s
}

func (s *CreateKgWorkspaceResponse) SetStatusCode(v int32) *CreateKgWorkspaceResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateKgWorkspaceResponse) SetBody(v *CreateKgWorkspaceResponseBody) *CreateKgWorkspaceResponse {
	s.Body = v
	return s
}

func (s *CreateKgWorkspaceResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
