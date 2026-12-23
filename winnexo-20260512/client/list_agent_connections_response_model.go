// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAgentConnectionsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAgentConnectionsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAgentConnectionsResponse
	GetStatusCode() *int32
	SetBody(v *ListAgentConnectionsResponseBody) *ListAgentConnectionsResponse
	GetBody() *ListAgentConnectionsResponseBody
}

type ListAgentConnectionsResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAgentConnectionsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAgentConnectionsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAgentConnectionsResponse) GoString() string {
	return s.String()
}

func (s *ListAgentConnectionsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAgentConnectionsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAgentConnectionsResponse) GetBody() *ListAgentConnectionsResponseBody {
	return s.Body
}

func (s *ListAgentConnectionsResponse) SetHeaders(v map[string]*string) *ListAgentConnectionsResponse {
	s.Headers = v
	return s
}

func (s *ListAgentConnectionsResponse) SetStatusCode(v int32) *ListAgentConnectionsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAgentConnectionsResponse) SetBody(v *ListAgentConnectionsResponseBody) *ListAgentConnectionsResponse {
	s.Body = v
	return s
}

func (s *ListAgentConnectionsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
