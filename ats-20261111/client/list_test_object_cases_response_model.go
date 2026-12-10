// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTestObjectCasesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListTestObjectCasesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListTestObjectCasesResponse
	GetStatusCode() *int32
	SetBody(v *ListTestObjectCasesResponseBody) *ListTestObjectCasesResponse
	GetBody() *ListTestObjectCasesResponseBody
}

type ListTestObjectCasesResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListTestObjectCasesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListTestObjectCasesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectCasesResponse) GoString() string {
	return s.String()
}

func (s *ListTestObjectCasesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListTestObjectCasesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListTestObjectCasesResponse) GetBody() *ListTestObjectCasesResponseBody {
	return s.Body
}

func (s *ListTestObjectCasesResponse) SetHeaders(v map[string]*string) *ListTestObjectCasesResponse {
	s.Headers = v
	return s
}

func (s *ListTestObjectCasesResponse) SetStatusCode(v int32) *ListTestObjectCasesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListTestObjectCasesResponse) SetBody(v *ListTestObjectCasesResponseBody) *ListTestObjectCasesResponse {
	s.Body = v
	return s
}

func (s *ListTestObjectCasesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
