// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetResolveGitConflictResultResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetResolveGitConflictResultResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetResolveGitConflictResultResponse
	GetStatusCode() *int32
	SetBody(v *GetResolveGitConflictResultResponseBody) *GetResolveGitConflictResultResponse
	GetBody() *GetResolveGitConflictResultResponseBody
}

type GetResolveGitConflictResultResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetResolveGitConflictResultResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetResolveGitConflictResultResponse) String() string {
	return dara.Prettify(s)
}

func (s GetResolveGitConflictResultResponse) GoString() string {
	return s.String()
}

func (s *GetResolveGitConflictResultResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetResolveGitConflictResultResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetResolveGitConflictResultResponse) GetBody() *GetResolveGitConflictResultResponseBody {
	return s.Body
}

func (s *GetResolveGitConflictResultResponse) SetHeaders(v map[string]*string) *GetResolveGitConflictResultResponse {
	s.Headers = v
	return s
}

func (s *GetResolveGitConflictResultResponse) SetStatusCode(v int32) *GetResolveGitConflictResultResponse {
	s.StatusCode = &v
	return s
}

func (s *GetResolveGitConflictResultResponse) SetBody(v *GetResolveGitConflictResultResponseBody) *GetResolveGitConflictResultResponse {
	s.Body = v
	return s
}

func (s *GetResolveGitConflictResultResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
