// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSupportedRegionsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListSupportedRegionsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListSupportedRegionsResponse
	GetStatusCode() *int32
	SetBody(v *ListSupportedRegionsResponseBody) *ListSupportedRegionsResponse
	GetBody() *ListSupportedRegionsResponseBody
}

type ListSupportedRegionsResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListSupportedRegionsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListSupportedRegionsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListSupportedRegionsResponse) GoString() string {
	return s.String()
}

func (s *ListSupportedRegionsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListSupportedRegionsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListSupportedRegionsResponse) GetBody() *ListSupportedRegionsResponseBody {
	return s.Body
}

func (s *ListSupportedRegionsResponse) SetHeaders(v map[string]*string) *ListSupportedRegionsResponse {
	s.Headers = v
	return s
}

func (s *ListSupportedRegionsResponse) SetStatusCode(v int32) *ListSupportedRegionsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListSupportedRegionsResponse) SetBody(v *ListSupportedRegionsResponseBody) *ListSupportedRegionsResponse {
	s.Body = v
	return s
}

func (s *ListSupportedRegionsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
