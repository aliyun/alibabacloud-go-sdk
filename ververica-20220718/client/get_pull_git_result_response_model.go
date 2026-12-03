// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPullGitResultResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetPullGitResultResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetPullGitResultResponse
	GetStatusCode() *int32
	SetBody(v *GetPullGitResultResponseBody) *GetPullGitResultResponse
	GetBody() *GetPullGitResultResponseBody
}

type GetPullGitResultResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetPullGitResultResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetPullGitResultResponse) String() string {
	return dara.Prettify(s)
}

func (s GetPullGitResultResponse) GoString() string {
	return s.String()
}

func (s *GetPullGitResultResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetPullGitResultResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetPullGitResultResponse) GetBody() *GetPullGitResultResponseBody {
	return s.Body
}

func (s *GetPullGitResultResponse) SetHeaders(v map[string]*string) *GetPullGitResultResponse {
	s.Headers = v
	return s
}

func (s *GetPullGitResultResponse) SetStatusCode(v int32) *GetPullGitResultResponse {
	s.StatusCode = &v
	return s
}

func (s *GetPullGitResultResponse) SetBody(v *GetPullGitResultResponseBody) *GetPullGitResultResponse {
	s.Body = v
	return s
}

func (s *GetPullGitResultResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
