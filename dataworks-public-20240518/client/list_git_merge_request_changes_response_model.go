// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListGitMergeRequestChangesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListGitMergeRequestChangesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListGitMergeRequestChangesResponse
	GetStatusCode() *int32
	SetBody(v *ListGitMergeRequestChangesResponseBody) *ListGitMergeRequestChangesResponse
	GetBody() *ListGitMergeRequestChangesResponseBody
}

type ListGitMergeRequestChangesResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListGitMergeRequestChangesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListGitMergeRequestChangesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListGitMergeRequestChangesResponse) GoString() string {
	return s.String()
}

func (s *ListGitMergeRequestChangesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListGitMergeRequestChangesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListGitMergeRequestChangesResponse) GetBody() *ListGitMergeRequestChangesResponseBody {
	return s.Body
}

func (s *ListGitMergeRequestChangesResponse) SetHeaders(v map[string]*string) *ListGitMergeRequestChangesResponse {
	s.Headers = v
	return s
}

func (s *ListGitMergeRequestChangesResponse) SetStatusCode(v int32) *ListGitMergeRequestChangesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListGitMergeRequestChangesResponse) SetBody(v *ListGitMergeRequestChangesResponseBody) *ListGitMergeRequestChangesResponse {
	s.Body = v
	return s
}

func (s *ListGitMergeRequestChangesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
