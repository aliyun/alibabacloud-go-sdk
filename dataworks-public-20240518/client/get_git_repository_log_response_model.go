// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetGitRepositoryLogResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetGitRepositoryLogResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetGitRepositoryLogResponse
	GetStatusCode() *int32
	SetBody(v *GetGitRepositoryLogResponseBody) *GetGitRepositoryLogResponse
	GetBody() *GetGitRepositoryLogResponseBody
}

type GetGitRepositoryLogResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetGitRepositoryLogResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetGitRepositoryLogResponse) String() string {
	return dara.Prettify(s)
}

func (s GetGitRepositoryLogResponse) GoString() string {
	return s.String()
}

func (s *GetGitRepositoryLogResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetGitRepositoryLogResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetGitRepositoryLogResponse) GetBody() *GetGitRepositoryLogResponseBody {
	return s.Body
}

func (s *GetGitRepositoryLogResponse) SetHeaders(v map[string]*string) *GetGitRepositoryLogResponse {
	s.Headers = v
	return s
}

func (s *GetGitRepositoryLogResponse) SetStatusCode(v int32) *GetGitRepositoryLogResponse {
	s.StatusCode = &v
	return s
}

func (s *GetGitRepositoryLogResponse) SetBody(v *GetGitRepositoryLogResponseBody) *GetGitRepositoryLogResponse {
	s.Body = v
	return s
}

func (s *GetGitRepositoryLogResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
