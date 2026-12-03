// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iResolveGitConflictAsyncResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ResolveGitConflictAsyncResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ResolveGitConflictAsyncResponse
	GetStatusCode() *int32
	SetBody(v *ResolveGitConflictAsyncResponseBody) *ResolveGitConflictAsyncResponse
	GetBody() *ResolveGitConflictAsyncResponseBody
}

type ResolveGitConflictAsyncResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ResolveGitConflictAsyncResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ResolveGitConflictAsyncResponse) String() string {
	return dara.Prettify(s)
}

func (s ResolveGitConflictAsyncResponse) GoString() string {
	return s.String()
}

func (s *ResolveGitConflictAsyncResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ResolveGitConflictAsyncResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ResolveGitConflictAsyncResponse) GetBody() *ResolveGitConflictAsyncResponseBody {
	return s.Body
}

func (s *ResolveGitConflictAsyncResponse) SetHeaders(v map[string]*string) *ResolveGitConflictAsyncResponse {
	s.Headers = v
	return s
}

func (s *ResolveGitConflictAsyncResponse) SetStatusCode(v int32) *ResolveGitConflictAsyncResponse {
	s.StatusCode = &v
	return s
}

func (s *ResolveGitConflictAsyncResponse) SetBody(v *ResolveGitConflictAsyncResponseBody) *ResolveGitConflictAsyncResponse {
	s.Body = v
	return s
}

func (s *ResolveGitConflictAsyncResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
