// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListWorkspaceFilesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListWorkspaceFilesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListWorkspaceFilesResponse
	GetStatusCode() *int32
	SetBody(v *ListWorkspaceFilesResponseBody) *ListWorkspaceFilesResponse
	GetBody() *ListWorkspaceFilesResponseBody
}

type ListWorkspaceFilesResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListWorkspaceFilesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListWorkspaceFilesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspaceFilesResponse) GoString() string {
	return s.String()
}

func (s *ListWorkspaceFilesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListWorkspaceFilesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListWorkspaceFilesResponse) GetBody() *ListWorkspaceFilesResponseBody {
	return s.Body
}

func (s *ListWorkspaceFilesResponse) SetHeaders(v map[string]*string) *ListWorkspaceFilesResponse {
	s.Headers = v
	return s
}

func (s *ListWorkspaceFilesResponse) SetStatusCode(v int32) *ListWorkspaceFilesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListWorkspaceFilesResponse) SetBody(v *ListWorkspaceFilesResponseBody) *ListWorkspaceFilesResponse {
	s.Body = v
	return s
}

func (s *ListWorkspaceFilesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
