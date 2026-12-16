// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListGitMergeRequestResultsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListGitMergeRequestResultsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListGitMergeRequestResultsResponse
	GetStatusCode() *int32
	SetBody(v *ListGitMergeRequestResultsResponseBody) *ListGitMergeRequestResultsResponse
	GetBody() *ListGitMergeRequestResultsResponseBody
}

type ListGitMergeRequestResultsResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListGitMergeRequestResultsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListGitMergeRequestResultsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListGitMergeRequestResultsResponse) GoString() string {
	return s.String()
}

func (s *ListGitMergeRequestResultsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListGitMergeRequestResultsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListGitMergeRequestResultsResponse) GetBody() *ListGitMergeRequestResultsResponseBody {
	return s.Body
}

func (s *ListGitMergeRequestResultsResponse) SetHeaders(v map[string]*string) *ListGitMergeRequestResultsResponse {
	s.Headers = v
	return s
}

func (s *ListGitMergeRequestResultsResponse) SetStatusCode(v int32) *ListGitMergeRequestResultsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListGitMergeRequestResultsResponse) SetBody(v *ListGitMergeRequestResultsResponseBody) *ListGitMergeRequestResultsResponse {
	s.Body = v
	return s
}

func (s *ListGitMergeRequestResultsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
