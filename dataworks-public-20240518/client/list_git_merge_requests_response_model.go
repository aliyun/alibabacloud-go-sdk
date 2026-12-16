// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListGitMergeRequestsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListGitMergeRequestsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListGitMergeRequestsResponse
	GetStatusCode() *int32
	SetBody(v *ListGitMergeRequestsResponseBody) *ListGitMergeRequestsResponse
	GetBody() *ListGitMergeRequestsResponseBody
}

type ListGitMergeRequestsResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListGitMergeRequestsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListGitMergeRequestsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListGitMergeRequestsResponse) GoString() string {
	return s.String()
}

func (s *ListGitMergeRequestsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListGitMergeRequestsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListGitMergeRequestsResponse) GetBody() *ListGitMergeRequestsResponseBody {
	return s.Body
}

func (s *ListGitMergeRequestsResponse) SetHeaders(v map[string]*string) *ListGitMergeRequestsResponse {
	s.Headers = v
	return s
}

func (s *ListGitMergeRequestsResponse) SetStatusCode(v int32) *ListGitMergeRequestsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListGitMergeRequestsResponse) SetBody(v *ListGitMergeRequestsResponseBody) *ListGitMergeRequestsResponse {
	s.Body = v
	return s
}

func (s *ListGitMergeRequestsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
