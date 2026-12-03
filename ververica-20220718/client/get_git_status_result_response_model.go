// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetGitStatusResultResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetGitStatusResultResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetGitStatusResultResponse
	GetStatusCode() *int32
	SetBody(v *GetGitStatusResultResponseBody) *GetGitStatusResultResponse
	GetBody() *GetGitStatusResultResponseBody
}

type GetGitStatusResultResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetGitStatusResultResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetGitStatusResultResponse) String() string {
	return dara.Prettify(s)
}

func (s GetGitStatusResultResponse) GoString() string {
	return s.String()
}

func (s *GetGitStatusResultResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetGitStatusResultResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetGitStatusResultResponse) GetBody() *GetGitStatusResultResponseBody {
	return s.Body
}

func (s *GetGitStatusResultResponse) SetHeaders(v map[string]*string) *GetGitStatusResultResponse {
	s.Headers = v
	return s
}

func (s *GetGitStatusResultResponse) SetStatusCode(v int32) *GetGitStatusResultResponse {
	s.StatusCode = &v
	return s
}

func (s *GetGitStatusResultResponse) SetBody(v *GetGitStatusResultResponseBody) *GetGitStatusResultResponse {
	s.Body = v
	return s
}

func (s *GetGitStatusResultResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
