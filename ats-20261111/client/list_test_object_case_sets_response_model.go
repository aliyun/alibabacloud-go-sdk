// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTestObjectCaseSetsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListTestObjectCaseSetsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListTestObjectCaseSetsResponse
	GetStatusCode() *int32
	SetBody(v *ListTestObjectCaseSetsResponseBody) *ListTestObjectCaseSetsResponse
	GetBody() *ListTestObjectCaseSetsResponseBody
}

type ListTestObjectCaseSetsResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListTestObjectCaseSetsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListTestObjectCaseSetsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListTestObjectCaseSetsResponse) GoString() string {
	return s.String()
}

func (s *ListTestObjectCaseSetsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListTestObjectCaseSetsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListTestObjectCaseSetsResponse) GetBody() *ListTestObjectCaseSetsResponseBody {
	return s.Body
}

func (s *ListTestObjectCaseSetsResponse) SetHeaders(v map[string]*string) *ListTestObjectCaseSetsResponse {
	s.Headers = v
	return s
}

func (s *ListTestObjectCaseSetsResponse) SetStatusCode(v int32) *ListTestObjectCaseSetsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListTestObjectCaseSetsResponse) SetBody(v *ListTestObjectCaseSetsResponseBody) *ListTestObjectCaseSetsResponse {
	s.Body = v
	return s
}

func (s *ListTestObjectCaseSetsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
