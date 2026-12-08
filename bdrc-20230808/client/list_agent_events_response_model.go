// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAgentEventsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAgentEventsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAgentEventsResponse
	GetStatusCode() *int32
	SetBody(v *ListAgentEventsResponseBody) *ListAgentEventsResponse
	GetBody() *ListAgentEventsResponseBody
}

type ListAgentEventsResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAgentEventsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAgentEventsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAgentEventsResponse) GoString() string {
	return s.String()
}

func (s *ListAgentEventsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAgentEventsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAgentEventsResponse) GetBody() *ListAgentEventsResponseBody {
	return s.Body
}

func (s *ListAgentEventsResponse) SetHeaders(v map[string]*string) *ListAgentEventsResponse {
	s.Headers = v
	return s
}

func (s *ListAgentEventsResponse) SetStatusCode(v int32) *ListAgentEventsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAgentEventsResponse) SetBody(v *ListAgentEventsResponseBody) *ListAgentEventsResponse {
	s.Body = v
	return s
}

func (s *ListAgentEventsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
