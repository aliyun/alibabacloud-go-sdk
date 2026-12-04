// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAgentUsageConversationsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAgentUsageConversationsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAgentUsageConversationsResponse
	GetStatusCode() *int32
	SetBody(v *ListAgentUsageConversationsResponseBody) *ListAgentUsageConversationsResponse
	GetBody() *ListAgentUsageConversationsResponseBody
}

type ListAgentUsageConversationsResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAgentUsageConversationsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAgentUsageConversationsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAgentUsageConversationsResponse) GoString() string {
	return s.String()
}

func (s *ListAgentUsageConversationsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAgentUsageConversationsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAgentUsageConversationsResponse) GetBody() *ListAgentUsageConversationsResponseBody {
	return s.Body
}

func (s *ListAgentUsageConversationsResponse) SetHeaders(v map[string]*string) *ListAgentUsageConversationsResponse {
	s.Headers = v
	return s
}

func (s *ListAgentUsageConversationsResponse) SetStatusCode(v int32) *ListAgentUsageConversationsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAgentUsageConversationsResponse) SetBody(v *ListAgentUsageConversationsResponseBody) *ListAgentUsageConversationsResponse {
	s.Body = v
	return s
}

func (s *ListAgentUsageConversationsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
