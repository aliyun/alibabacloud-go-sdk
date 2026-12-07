// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListWorkspaceCrossAccountAcrConfigsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListWorkspaceCrossAccountAcrConfigsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListWorkspaceCrossAccountAcrConfigsResponse
	GetStatusCode() *int32
	SetBody(v *ListWorkspaceCrossAccountAcrConfigsResponseBody) *ListWorkspaceCrossAccountAcrConfigsResponse
	GetBody() *ListWorkspaceCrossAccountAcrConfigsResponseBody
}

type ListWorkspaceCrossAccountAcrConfigsResponse struct {
	Headers    map[string]*string                               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListWorkspaceCrossAccountAcrConfigsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListWorkspaceCrossAccountAcrConfigsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListWorkspaceCrossAccountAcrConfigsResponse) GoString() string {
	return s.String()
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponse) GetBody() *ListWorkspaceCrossAccountAcrConfigsResponseBody {
	return s.Body
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponse) SetHeaders(v map[string]*string) *ListWorkspaceCrossAccountAcrConfigsResponse {
	s.Headers = v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponse) SetStatusCode(v int32) *ListWorkspaceCrossAccountAcrConfigsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponse) SetBody(v *ListWorkspaceCrossAccountAcrConfigsResponseBody) *ListWorkspaceCrossAccountAcrConfigsResponse {
	s.Body = v
	return s
}

func (s *ListWorkspaceCrossAccountAcrConfigsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
