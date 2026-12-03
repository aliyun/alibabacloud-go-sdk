// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetPushGitResultResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetPushGitResultResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetPushGitResultResponse
	GetStatusCode() *int32
	SetBody(v *GetPushGitResultResponseBody) *GetPushGitResultResponse
	GetBody() *GetPushGitResultResponseBody
}

type GetPushGitResultResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetPushGitResultResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetPushGitResultResponse) String() string {
	return dara.Prettify(s)
}

func (s GetPushGitResultResponse) GoString() string {
	return s.String()
}

func (s *GetPushGitResultResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetPushGitResultResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetPushGitResultResponse) GetBody() *GetPushGitResultResponseBody {
	return s.Body
}

func (s *GetPushGitResultResponse) SetHeaders(v map[string]*string) *GetPushGitResultResponse {
	s.Headers = v
	return s
}

func (s *GetPushGitResultResponse) SetStatusCode(v int32) *GetPushGitResultResponse {
	s.StatusCode = &v
	return s
}

func (s *GetPushGitResultResponse) SetBody(v *GetPushGitResultResponseBody) *GetPushGitResultResponse {
	s.Body = v
	return s
}

func (s *GetPushGitResultResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
