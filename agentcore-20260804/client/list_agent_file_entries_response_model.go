// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAgentFileEntriesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAgentFileEntriesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAgentFileEntriesResponse
	GetStatusCode() *int32
	SetBody(v *ListAgentFileEntriesResponseBody) *ListAgentFileEntriesResponse
	GetBody() *ListAgentFileEntriesResponseBody
}

type ListAgentFileEntriesResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAgentFileEntriesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAgentFileEntriesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAgentFileEntriesResponse) GoString() string {
	return s.String()
}

func (s *ListAgentFileEntriesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAgentFileEntriesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAgentFileEntriesResponse) GetBody() *ListAgentFileEntriesResponseBody {
	return s.Body
}

func (s *ListAgentFileEntriesResponse) SetHeaders(v map[string]*string) *ListAgentFileEntriesResponse {
	s.Headers = v
	return s
}

func (s *ListAgentFileEntriesResponse) SetStatusCode(v int32) *ListAgentFileEntriesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAgentFileEntriesResponse) SetBody(v *ListAgentFileEntriesResponseBody) *ListAgentFileEntriesResponse {
	s.Body = v
	return s
}

func (s *ListAgentFileEntriesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
