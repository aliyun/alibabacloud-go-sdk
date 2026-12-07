// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListAssetsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListAssetsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListAssetsResponse
	GetStatusCode() *int32
	SetBody(v *ListAssetsResponseBody) *ListAssetsResponse
	GetBody() *ListAssetsResponseBody
}

type ListAssetsResponse struct {
	Headers    map[string]*string      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListAssetsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListAssetsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListAssetsResponse) GoString() string {
	return s.String()
}

func (s *ListAssetsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListAssetsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListAssetsResponse) GetBody() *ListAssetsResponseBody {
	return s.Body
}

func (s *ListAssetsResponse) SetHeaders(v map[string]*string) *ListAssetsResponse {
	s.Headers = v
	return s
}

func (s *ListAssetsResponse) SetStatusCode(v int32) *ListAssetsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListAssetsResponse) SetBody(v *ListAssetsResponseBody) *ListAssetsResponse {
	s.Body = v
	return s
}

func (s *ListAssetsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
