// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListWorkspaceAddonReleasesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListWorkspaceAddonReleasesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListWorkspaceAddonReleasesResponse
	GetStatusCode() *int32
	SetBody(v *ListWorkspaceAddonReleasesResponseBody) *ListWorkspaceAddonReleasesResponse
	GetBody() *ListWorkspaceAddonReleasesResponseBody
}

type ListWorkspaceAddonReleasesResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListWorkspaceAddonReleasesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListWorkspaceAddonReleasesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspaceAddonReleasesResponse) GoString() string {
	return s.String()
}

func (s *ListWorkspaceAddonReleasesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListWorkspaceAddonReleasesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListWorkspaceAddonReleasesResponse) GetBody() *ListWorkspaceAddonReleasesResponseBody {
	return s.Body
}

func (s *ListWorkspaceAddonReleasesResponse) SetHeaders(v map[string]*string) *ListWorkspaceAddonReleasesResponse {
	s.Headers = v
	return s
}

func (s *ListWorkspaceAddonReleasesResponse) SetStatusCode(v int32) *ListWorkspaceAddonReleasesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListWorkspaceAddonReleasesResponse) SetBody(v *ListWorkspaceAddonReleasesResponseBody) *ListWorkspaceAddonReleasesResponse {
	s.Body = v
	return s
}

func (s *ListWorkspaceAddonReleasesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
