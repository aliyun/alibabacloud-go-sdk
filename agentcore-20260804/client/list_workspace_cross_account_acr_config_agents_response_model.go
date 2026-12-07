// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListWorkspaceCrossAccountAcrConfigAgentsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListWorkspaceCrossAccountAcrConfigAgentsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListWorkspaceCrossAccountAcrConfigAgentsResponse
	GetStatusCode() *int32
	SetBody(v *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody) *ListWorkspaceCrossAccountAcrConfigAgentsResponse
	GetBody() *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody
}

type ListWorkspaceCrossAccountAcrConfigAgentsResponse struct {
	Headers    map[string]*string                                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListWorkspaceCrossAccountAcrConfigAgentsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspaceCrossAccountAcrConfigAgentsResponse) GoString() string {
	return s.String()
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponse) GetBody() *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody {
	return s.Body
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponse) SetHeaders(v map[string]*string) *ListWorkspaceCrossAccountAcrConfigAgentsResponse {
	s.Headers = v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponse) SetStatusCode(v int32) *ListWorkspaceCrossAccountAcrConfigAgentsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponse) SetBody(v *ListWorkspaceCrossAccountAcrConfigAgentsResponseBody) *ListWorkspaceCrossAccountAcrConfigAgentsResponse {
	s.Body = v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigAgentsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
