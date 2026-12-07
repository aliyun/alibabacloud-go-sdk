// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAgentDirectoryResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateAgentDirectoryResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateAgentDirectoryResponse
	GetStatusCode() *int32
	SetBody(v *CreateAgentDirectoryResponseBody) *CreateAgentDirectoryResponse
	GetBody() *CreateAgentDirectoryResponseBody
}

type CreateAgentDirectoryResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateAgentDirectoryResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateAgentDirectoryResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentDirectoryResponse) GoString() string {
	return s.String()
}

func (s *CreateAgentDirectoryResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateAgentDirectoryResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateAgentDirectoryResponse) GetBody() *CreateAgentDirectoryResponseBody {
	return s.Body
}

func (s *CreateAgentDirectoryResponse) SetHeaders(v map[string]*string) *CreateAgentDirectoryResponse {
	s.Headers = v
	return s
}

func (s *CreateAgentDirectoryResponse) SetStatusCode(v int32) *CreateAgentDirectoryResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateAgentDirectoryResponse) SetBody(v *CreateAgentDirectoryResponseBody) *CreateAgentDirectoryResponse {
	s.Body = v
	return s
}

func (s *CreateAgentDirectoryResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
