// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAgentFileUploadResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateAgentFileUploadResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateAgentFileUploadResponse
	GetStatusCode() *int32
	SetBody(v *CreateAgentFileUploadResponseBody) *CreateAgentFileUploadResponse
	GetBody() *CreateAgentFileUploadResponseBody
}

type CreateAgentFileUploadResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateAgentFileUploadResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateAgentFileUploadResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentFileUploadResponse) GoString() string {
	return s.String()
}

func (s *CreateAgentFileUploadResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateAgentFileUploadResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateAgentFileUploadResponse) GetBody() *CreateAgentFileUploadResponseBody {
	return s.Body
}

func (s *CreateAgentFileUploadResponse) SetHeaders(v map[string]*string) *CreateAgentFileUploadResponse {
	s.Headers = v
	return s
}

func (s *CreateAgentFileUploadResponse) SetStatusCode(v int32) *CreateAgentFileUploadResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateAgentFileUploadResponse) SetBody(v *CreateAgentFileUploadResponseBody) *CreateAgentFileUploadResponse {
	s.Body = v
	return s
}

func (s *CreateAgentFileUploadResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
