// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAutoClusterSuggestionByProjectResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAutoClusterSuggestionByProjectResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAutoClusterSuggestionByProjectResponse
	GetStatusCode() *int32
	SetBody(v *ListAutoClusterSuggestionByProjectResponseBody) *ListAutoClusterSuggestionByProjectResponse
	GetBody() *ListAutoClusterSuggestionByProjectResponseBody
}

type ListAutoClusterSuggestionByProjectResponse struct {
	Headers    map[string]*string                              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAutoClusterSuggestionByProjectResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAutoClusterSuggestionByProjectResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAutoClusterSuggestionByProjectResponse) GoString() string {
	return s.String()
}

func (s *ListAutoClusterSuggestionByProjectResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAutoClusterSuggestionByProjectResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAutoClusterSuggestionByProjectResponse) GetBody() *ListAutoClusterSuggestionByProjectResponseBody {
	return s.Body
}

func (s *ListAutoClusterSuggestionByProjectResponse) SetHeaders(v map[string]*string) *ListAutoClusterSuggestionByProjectResponse {
	s.Headers = v
	return s
}

func (s *ListAutoClusterSuggestionByProjectResponse) SetStatusCode(v int32) *ListAutoClusterSuggestionByProjectResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAutoClusterSuggestionByProjectResponse) SetBody(v *ListAutoClusterSuggestionByProjectResponseBody) *ListAutoClusterSuggestionByProjectResponse {
	s.Body = v
	return s
}

func (s *ListAutoClusterSuggestionByProjectResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
