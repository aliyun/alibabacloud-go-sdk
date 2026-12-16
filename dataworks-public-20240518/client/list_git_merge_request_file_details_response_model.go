// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListGitMergeRequestFileDetailsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListGitMergeRequestFileDetailsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListGitMergeRequestFileDetailsResponse
	GetStatusCode() *int32
	SetBody(v *ListGitMergeRequestFileDetailsResponseBody) *ListGitMergeRequestFileDetailsResponse
	GetBody() *ListGitMergeRequestFileDetailsResponseBody
}

type ListGitMergeRequestFileDetailsResponse struct {
	Headers    map[string]*string                          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListGitMergeRequestFileDetailsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListGitMergeRequestFileDetailsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListGitMergeRequestFileDetailsResponse) GoString() string {
	return s.String()
}

func (s *ListGitMergeRequestFileDetailsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListGitMergeRequestFileDetailsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListGitMergeRequestFileDetailsResponse) GetBody() *ListGitMergeRequestFileDetailsResponseBody {
	return s.Body
}

func (s *ListGitMergeRequestFileDetailsResponse) SetHeaders(v map[string]*string) *ListGitMergeRequestFileDetailsResponse {
	s.Headers = v
	return s
}

func (s *ListGitMergeRequestFileDetailsResponse) SetStatusCode(v int32) *ListGitMergeRequestFileDetailsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListGitMergeRequestFileDetailsResponse) SetBody(v *ListGitMergeRequestFileDetailsResponseBody) *ListGitMergeRequestFileDetailsResponse {
	s.Body = v
	return s
}

func (s *ListGitMergeRequestFileDetailsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
