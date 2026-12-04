// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAgentUsageMessagesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAgentUsageMessagesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAgentUsageMessagesResponse
	GetStatusCode() *int32
	SetBody(v *ListAgentUsageMessagesResponseBody) *ListAgentUsageMessagesResponse
	GetBody() *ListAgentUsageMessagesResponseBody
}

type ListAgentUsageMessagesResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAgentUsageMessagesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAgentUsageMessagesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAgentUsageMessagesResponse) GoString() string {
	return s.String()
}

func (s *ListAgentUsageMessagesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAgentUsageMessagesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAgentUsageMessagesResponse) GetBody() *ListAgentUsageMessagesResponseBody {
	return s.Body
}

func (s *ListAgentUsageMessagesResponse) SetHeaders(v map[string]*string) *ListAgentUsageMessagesResponse {
	s.Headers = v
	return s
}

func (s *ListAgentUsageMessagesResponse) SetStatusCode(v int32) *ListAgentUsageMessagesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAgentUsageMessagesResponse) SetBody(v *ListAgentUsageMessagesResponseBody) *ListAgentUsageMessagesResponse {
	s.Body = v
	return s
}

func (s *ListAgentUsageMessagesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
