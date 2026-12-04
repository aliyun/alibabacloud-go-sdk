// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListNetworkLinksResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListNetworkLinksResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListNetworkLinksResponse
	GetStatusCode() *int32
	SetBody(v *ListNetworkLinksResponseBody) *ListNetworkLinksResponse
	GetBody() *ListNetworkLinksResponseBody
}

type ListNetworkLinksResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListNetworkLinksResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListNetworkLinksResponse) String() string {
	return dara.Prettify(s)
}

func (s ListNetworkLinksResponse) GoString() string {
	return s.String()
}

func (s *ListNetworkLinksResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListNetworkLinksResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListNetworkLinksResponse) GetBody() *ListNetworkLinksResponseBody {
	return s.Body
}

func (s *ListNetworkLinksResponse) SetHeaders(v map[string]*string) *ListNetworkLinksResponse {
	s.Headers = v
	return s
}

func (s *ListNetworkLinksResponse) SetStatusCode(v int32) *ListNetworkLinksResponse {
	s.StatusCode = &v
	return s
}

func (s *ListNetworkLinksResponse) SetBody(v *ListNetworkLinksResponseBody) *ListNetworkLinksResponse {
	s.Body = v
	return s
}

func (s *ListNetworkLinksResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
