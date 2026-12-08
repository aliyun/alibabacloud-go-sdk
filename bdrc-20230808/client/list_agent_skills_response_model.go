// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAgentSkillsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAgentSkillsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAgentSkillsResponse
	GetStatusCode() *int32
	SetBody(v *ListAgentSkillsResponseBody) *ListAgentSkillsResponse
	GetBody() *ListAgentSkillsResponseBody
}

type ListAgentSkillsResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAgentSkillsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAgentSkillsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAgentSkillsResponse) GoString() string {
	return s.String()
}

func (s *ListAgentSkillsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAgentSkillsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAgentSkillsResponse) GetBody() *ListAgentSkillsResponseBody {
	return s.Body
}

func (s *ListAgentSkillsResponse) SetHeaders(v map[string]*string) *ListAgentSkillsResponse {
	s.Headers = v
	return s
}

func (s *ListAgentSkillsResponse) SetStatusCode(v int32) *ListAgentSkillsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAgentSkillsResponse) SetBody(v *ListAgentSkillsResponseBody) *ListAgentSkillsResponse {
	s.Body = v
	return s
}

func (s *ListAgentSkillsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
