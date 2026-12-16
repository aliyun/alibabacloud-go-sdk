// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAgentModelsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAgentModelsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAgentModelsResponse
	GetStatusCode() *int32
	SetBody(v *ListAgentModelsResponseBody) *ListAgentModelsResponse
	GetBody() *ListAgentModelsResponseBody
}

type ListAgentModelsResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAgentModelsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAgentModelsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAgentModelsResponse) GoString() string {
	return s.String()
}

func (s *ListAgentModelsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAgentModelsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAgentModelsResponse) GetBody() *ListAgentModelsResponseBody {
	return s.Body
}

func (s *ListAgentModelsResponse) SetHeaders(v map[string]*string) *ListAgentModelsResponse {
	s.Headers = v
	return s
}

func (s *ListAgentModelsResponse) SetStatusCode(v int32) *ListAgentModelsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAgentModelsResponse) SetBody(v *ListAgentModelsResponseBody) *ListAgentModelsResponse {
	s.Body = v
	return s
}

func (s *ListAgentModelsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
