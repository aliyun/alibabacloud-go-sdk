// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetGitMergeRequestResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetGitMergeRequestResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetGitMergeRequestResponse
	GetStatusCode() *int32
	SetBody(v *GetGitMergeRequestResponseBody) *GetGitMergeRequestResponse
	GetBody() *GetGitMergeRequestResponseBody
}

type GetGitMergeRequestResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetGitMergeRequestResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetGitMergeRequestResponse) String() string {
	return dara.Prettify(s)
}

func (s GetGitMergeRequestResponse) GoString() string {
	return s.String()
}

func (s *GetGitMergeRequestResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetGitMergeRequestResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetGitMergeRequestResponse) GetBody() *GetGitMergeRequestResponseBody {
	return s.Body
}

func (s *GetGitMergeRequestResponse) SetHeaders(v map[string]*string) *GetGitMergeRequestResponse {
	s.Headers = v
	return s
}

func (s *GetGitMergeRequestResponse) SetStatusCode(v int32) *GetGitMergeRequestResponse {
	s.StatusCode = &v
	return s
}

func (s *GetGitMergeRequestResponse) SetBody(v *GetGitMergeRequestResponseBody) *GetGitMergeRequestResponse {
	s.Body = v
	return s
}

func (s *GetGitMergeRequestResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
