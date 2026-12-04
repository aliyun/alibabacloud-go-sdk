// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAutoClusterSuggestionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAutoClusterSuggestionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAutoClusterSuggestionResponse
	GetStatusCode() *int32
	SetBody(v *ListAutoClusterSuggestionResponseBody) *ListAutoClusterSuggestionResponse
	GetBody() *ListAutoClusterSuggestionResponseBody
}

type ListAutoClusterSuggestionResponse struct {
	Headers    map[string]*string                     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAutoClusterSuggestionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAutoClusterSuggestionResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAutoClusterSuggestionResponse) GoString() string {
	return s.String()
}

func (s *ListAutoClusterSuggestionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAutoClusterSuggestionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAutoClusterSuggestionResponse) GetBody() *ListAutoClusterSuggestionResponseBody {
	return s.Body
}

func (s *ListAutoClusterSuggestionResponse) SetHeaders(v map[string]*string) *ListAutoClusterSuggestionResponse {
	s.Headers = v
	return s
}

func (s *ListAutoClusterSuggestionResponse) SetStatusCode(v int32) *ListAutoClusterSuggestionResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAutoClusterSuggestionResponse) SetBody(v *ListAutoClusterSuggestionResponseBody) *ListAutoClusterSuggestionResponse {
	s.Body = v
	return s
}

func (s *ListAutoClusterSuggestionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
