// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iPushGitAsyncResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *PushGitAsyncResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *PushGitAsyncResponse
	GetStatusCode() *int32
	SetBody(v *PushGitAsyncResponseBody) *PushGitAsyncResponse
	GetBody() *PushGitAsyncResponseBody
}

type PushGitAsyncResponse struct {
	Headers    map[string]*string        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *PushGitAsyncResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s PushGitAsyncResponse) String() string {
	return dara.Prettify(s)
}

func (s PushGitAsyncResponse) GoString() string {
	return s.String()
}

func (s *PushGitAsyncResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *PushGitAsyncResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *PushGitAsyncResponse) GetBody() *PushGitAsyncResponseBody {
	return s.Body
}

func (s *PushGitAsyncResponse) SetHeaders(v map[string]*string) *PushGitAsyncResponse {
	s.Headers = v
	return s
}

func (s *PushGitAsyncResponse) SetStatusCode(v int32) *PushGitAsyncResponse {
	s.StatusCode = &v
	return s
}

func (s *PushGitAsyncResponse) SetBody(v *PushGitAsyncResponseBody) *PushGitAsyncResponse {
	s.Body = v
	return s
}

func (s *PushGitAsyncResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
