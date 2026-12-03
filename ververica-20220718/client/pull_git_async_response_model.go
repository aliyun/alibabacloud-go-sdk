// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPullGitAsyncResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *PullGitAsyncResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *PullGitAsyncResponse
	GetStatusCode() *int32
	SetBody(v *PullGitAsyncResponseBody) *PullGitAsyncResponse
	GetBody() *PullGitAsyncResponseBody
}

type PullGitAsyncResponse struct {
	Headers    map[string]*string        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *PullGitAsyncResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s PullGitAsyncResponse) String() string {
	return dara.Prettify(s)
}

func (s PullGitAsyncResponse) GoString() string {
	return s.String()
}

func (s *PullGitAsyncResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *PullGitAsyncResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *PullGitAsyncResponse) GetBody() *PullGitAsyncResponseBody {
	return s.Body
}

func (s *PullGitAsyncResponse) SetHeaders(v map[string]*string) *PullGitAsyncResponse {
	s.Headers = v
	return s
}

func (s *PullGitAsyncResponse) SetStatusCode(v int32) *PullGitAsyncResponse {
	s.StatusCode = &v
	return s
}

func (s *PullGitAsyncResponse) SetBody(v *PullGitAsyncResponseBody) *PullGitAsyncResponse {
	s.Body = v
	return s
}

func (s *PullGitAsyncResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
