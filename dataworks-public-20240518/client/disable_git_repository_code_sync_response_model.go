// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableGitRepositoryCodeSyncResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DisableGitRepositoryCodeSyncResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DisableGitRepositoryCodeSyncResponse
	GetStatusCode() *int32
	SetBody(v *DisableGitRepositoryCodeSyncResponseBody) *DisableGitRepositoryCodeSyncResponse
	GetBody() *DisableGitRepositoryCodeSyncResponseBody
}

type DisableGitRepositoryCodeSyncResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DisableGitRepositoryCodeSyncResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DisableGitRepositoryCodeSyncResponse) String() string {
	return dara.Prettify(s)
}

func (s DisableGitRepositoryCodeSyncResponse) GoString() string {
	return s.String()
}

func (s *DisableGitRepositoryCodeSyncResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DisableGitRepositoryCodeSyncResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DisableGitRepositoryCodeSyncResponse) GetBody() *DisableGitRepositoryCodeSyncResponseBody {
	return s.Body
}

func (s *DisableGitRepositoryCodeSyncResponse) SetHeaders(v map[string]*string) *DisableGitRepositoryCodeSyncResponse {
	s.Headers = v
	return s
}

func (s *DisableGitRepositoryCodeSyncResponse) SetStatusCode(v int32) *DisableGitRepositoryCodeSyncResponse {
	s.StatusCode = &v
	return s
}

func (s *DisableGitRepositoryCodeSyncResponse) SetBody(v *DisableGitRepositoryCodeSyncResponseBody) *DisableGitRepositoryCodeSyncResponse {
	s.Body = v
	return s
}

func (s *DisableGitRepositoryCodeSyncResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
