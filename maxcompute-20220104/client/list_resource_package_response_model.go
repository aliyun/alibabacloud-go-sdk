// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListResourcePackageResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListResourcePackageResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListResourcePackageResponse
	GetStatusCode() *int32
	SetBody(v *ListResourcePackageResponseBody) *ListResourcePackageResponse
	GetBody() *ListResourcePackageResponseBody
}

type ListResourcePackageResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListResourcePackageResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListResourcePackageResponse) String() string {
	return dara.Prettify(s)
}

func (s ListResourcePackageResponse) GoString() string {
	return s.String()
}

func (s *ListResourcePackageResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListResourcePackageResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListResourcePackageResponse) GetBody() *ListResourcePackageResponseBody {
	return s.Body
}

func (s *ListResourcePackageResponse) SetHeaders(v map[string]*string) *ListResourcePackageResponse {
	s.Headers = v
	return s
}

func (s *ListResourcePackageResponse) SetStatusCode(v int32) *ListResourcePackageResponse {
	s.StatusCode = &v
	return s
}

func (s *ListResourcePackageResponse) SetBody(v *ListResourcePackageResponseBody) *ListResourcePackageResponse {
	s.Body = v
	return s
}

func (s *ListResourcePackageResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
