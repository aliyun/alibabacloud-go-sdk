// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateGitMergeRequestResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateGitMergeRequestResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateGitMergeRequestResponse
	GetStatusCode() *int32
	SetBody(v *CreateGitMergeRequestResponseBody) *CreateGitMergeRequestResponse
	GetBody() *CreateGitMergeRequestResponseBody
}

type CreateGitMergeRequestResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateGitMergeRequestResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateGitMergeRequestResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateGitMergeRequestResponse) GoString() string {
	return s.String()
}

func (s *CreateGitMergeRequestResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateGitMergeRequestResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateGitMergeRequestResponse) GetBody() *CreateGitMergeRequestResponseBody {
	return s.Body
}

func (s *CreateGitMergeRequestResponse) SetHeaders(v map[string]*string) *CreateGitMergeRequestResponse {
	s.Headers = v
	return s
}

func (s *CreateGitMergeRequestResponse) SetStatusCode(v int32) *CreateGitMergeRequestResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateGitMergeRequestResponse) SetBody(v *CreateGitMergeRequestResponseBody) *CreateGitMergeRequestResponse {
	s.Body = v
	return s
}

func (s *CreateGitMergeRequestResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
