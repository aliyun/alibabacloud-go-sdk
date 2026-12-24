// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAiAgentRegistrationsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAiAgentRegistrationsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAiAgentRegistrationsResponse
	GetStatusCode() *int32
	SetBody(v *ListAiAgentRegistrationsResponseBody) *ListAiAgentRegistrationsResponse
	GetBody() *ListAiAgentRegistrationsResponseBody
}

type ListAiAgentRegistrationsResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAiAgentRegistrationsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAiAgentRegistrationsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAiAgentRegistrationsResponse) GoString() string {
	return s.String()
}

func (s *ListAiAgentRegistrationsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAiAgentRegistrationsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAiAgentRegistrationsResponse) GetBody() *ListAiAgentRegistrationsResponseBody {
	return s.Body
}

func (s *ListAiAgentRegistrationsResponse) SetHeaders(v map[string]*string) *ListAiAgentRegistrationsResponse {
	s.Headers = v
	return s
}

func (s *ListAiAgentRegistrationsResponse) SetStatusCode(v int32) *ListAiAgentRegistrationsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAiAgentRegistrationsResponse) SetBody(v *ListAiAgentRegistrationsResponseBody) *ListAiAgentRegistrationsResponse {
	s.Body = v
	return s
}

func (s *ListAiAgentRegistrationsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
