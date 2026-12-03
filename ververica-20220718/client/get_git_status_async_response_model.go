// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetGitStatusAsyncResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetGitStatusAsyncResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetGitStatusAsyncResponse
	GetStatusCode() *int32
	SetBody(v *GetGitStatusAsyncResponseBody) *GetGitStatusAsyncResponse
	GetBody() *GetGitStatusAsyncResponseBody
}

type GetGitStatusAsyncResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetGitStatusAsyncResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetGitStatusAsyncResponse) String() string {
	return dara.Prettify(s)
}

func (s GetGitStatusAsyncResponse) GoString() string {
	return s.String()
}

func (s *GetGitStatusAsyncResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetGitStatusAsyncResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetGitStatusAsyncResponse) GetBody() *GetGitStatusAsyncResponseBody {
	return s.Body
}

func (s *GetGitStatusAsyncResponse) SetHeaders(v map[string]*string) *GetGitStatusAsyncResponse {
	s.Headers = v
	return s
}

func (s *GetGitStatusAsyncResponse) SetStatusCode(v int32) *GetGitStatusAsyncResponse {
	s.StatusCode = &v
	return s
}

func (s *GetGitStatusAsyncResponse) SetBody(v *GetGitStatusAsyncResponseBody) *GetGitStatusAsyncResponse {
	s.Body = v
	return s
}

func (s *GetGitStatusAsyncResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
