// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAgentFileTaskResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAgentFileTaskResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAgentFileTaskResponse
	GetStatusCode() *int32
	SetBody(v *GetAgentFileTaskResponseBody) *GetAgentFileTaskResponse
	GetBody() *GetAgentFileTaskResponseBody
}

type GetAgentFileTaskResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAgentFileTaskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAgentFileTaskResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAgentFileTaskResponse) GoString() string {
	return s.String()
}

func (s *GetAgentFileTaskResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAgentFileTaskResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAgentFileTaskResponse) GetBody() *GetAgentFileTaskResponseBody {
	return s.Body
}

func (s *GetAgentFileTaskResponse) SetHeaders(v map[string]*string) *GetAgentFileTaskResponse {
	s.Headers = v
	return s
}

func (s *GetAgentFileTaskResponse) SetStatusCode(v int32) *GetAgentFileTaskResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAgentFileTaskResponse) SetBody(v *GetAgentFileTaskResponseBody) *GetAgentFileTaskResponse {
	s.Body = v
	return s
}

func (s *GetAgentFileTaskResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
