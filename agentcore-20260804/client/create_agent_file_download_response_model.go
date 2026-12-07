// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAgentFileDownloadResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateAgentFileDownloadResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateAgentFileDownloadResponse
	GetStatusCode() *int32
	SetBody(v *CreateAgentFileDownloadResponseBody) *CreateAgentFileDownloadResponse
	GetBody() *CreateAgentFileDownloadResponseBody
}

type CreateAgentFileDownloadResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateAgentFileDownloadResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateAgentFileDownloadResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateAgentFileDownloadResponse) GoString() string {
	return s.String()
}

func (s *CreateAgentFileDownloadResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateAgentFileDownloadResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateAgentFileDownloadResponse) GetBody() *CreateAgentFileDownloadResponseBody {
	return s.Body
}

func (s *CreateAgentFileDownloadResponse) SetHeaders(v map[string]*string) *CreateAgentFileDownloadResponse {
	s.Headers = v
	return s
}

func (s *CreateAgentFileDownloadResponse) SetStatusCode(v int32) *CreateAgentFileDownloadResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateAgentFileDownloadResponse) SetBody(v *CreateAgentFileDownloadResponseBody) *CreateAgentFileDownloadResponse {
	s.Body = v
	return s
}

func (s *CreateAgentFileDownloadResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
