// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateGitRepositoryResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateGitRepositoryResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateGitRepositoryResponse
	GetStatusCode() *int32
	SetBody(v *UpdateGitRepositoryResponseBody) *UpdateGitRepositoryResponse
	GetBody() *UpdateGitRepositoryResponseBody
}

type UpdateGitRepositoryResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateGitRepositoryResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateGitRepositoryResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateGitRepositoryResponse) GoString() string {
	return s.String()
}

func (s *UpdateGitRepositoryResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateGitRepositoryResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateGitRepositoryResponse) GetBody() *UpdateGitRepositoryResponseBody {
	return s.Body
}

func (s *UpdateGitRepositoryResponse) SetHeaders(v map[string]*string) *UpdateGitRepositoryResponse {
	s.Headers = v
	return s
}

func (s *UpdateGitRepositoryResponse) SetStatusCode(v int32) *UpdateGitRepositoryResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateGitRepositoryResponse) SetBody(v *UpdateGitRepositoryResponseBody) *UpdateGitRepositoryResponse {
	s.Body = v
	return s
}

func (s *UpdateGitRepositoryResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
