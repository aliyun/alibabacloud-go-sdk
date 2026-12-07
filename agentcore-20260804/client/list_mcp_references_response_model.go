// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListMcpReferencesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListMcpReferencesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListMcpReferencesResponse
	GetStatusCode() *int32
	SetBody(v *ListMcpReferencesResponseBody) *ListMcpReferencesResponse
	GetBody() *ListMcpReferencesResponseBody
}

type ListMcpReferencesResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListMcpReferencesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListMcpReferencesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListMcpReferencesResponse) GoString() string {
	return s.String()
}

func (s *ListMcpReferencesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListMcpReferencesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListMcpReferencesResponse) GetBody() *ListMcpReferencesResponseBody {
	return s.Body
}

func (s *ListMcpReferencesResponse) SetHeaders(v map[string]*string) *ListMcpReferencesResponse {
	s.Headers = v
	return s
}

func (s *ListMcpReferencesResponse) SetStatusCode(v int32) *ListMcpReferencesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListMcpReferencesResponse) SetBody(v *ListMcpReferencesResponseBody) *ListMcpReferencesResponse {
	s.Body = v
	return s
}

func (s *ListMcpReferencesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
