// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteGitRepositoryResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteGitRepositoryResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteGitRepositoryResponse
	GetStatusCode() *int32
	SetBody(v *DeleteGitRepositoryResponseBody) *DeleteGitRepositoryResponse
	GetBody() *DeleteGitRepositoryResponseBody
}

type DeleteGitRepositoryResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteGitRepositoryResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteGitRepositoryResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteGitRepositoryResponse) GoString() string {
	return s.String()
}

func (s *DeleteGitRepositoryResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteGitRepositoryResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteGitRepositoryResponse) GetBody() *DeleteGitRepositoryResponseBody {
	return s.Body
}

func (s *DeleteGitRepositoryResponse) SetHeaders(v map[string]*string) *DeleteGitRepositoryResponse {
	s.Headers = v
	return s
}

func (s *DeleteGitRepositoryResponse) SetStatusCode(v int32) *DeleteGitRepositoryResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteGitRepositoryResponse) SetBody(v *DeleteGitRepositoryResponseBody) *DeleteGitRepositoryResponse {
	s.Body = v
	return s
}

func (s *DeleteGitRepositoryResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
