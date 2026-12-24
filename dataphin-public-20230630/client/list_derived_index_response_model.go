// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDerivedIndexResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListDerivedIndexResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListDerivedIndexResponse
	GetStatusCode() *int32
	SetBody(v *ListDerivedIndexResponseBody) *ListDerivedIndexResponse
	GetBody() *ListDerivedIndexResponseBody
}

type ListDerivedIndexResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListDerivedIndexResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListDerivedIndexResponse) String() string {
	return dara.Prettify(s)
}

func (s ListDerivedIndexResponse) GoString() string {
	return s.String()
}

func (s *ListDerivedIndexResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListDerivedIndexResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListDerivedIndexResponse) GetBody() *ListDerivedIndexResponseBody {
	return s.Body
}

func (s *ListDerivedIndexResponse) SetHeaders(v map[string]*string) *ListDerivedIndexResponse {
	s.Headers = v
	return s
}

func (s *ListDerivedIndexResponse) SetStatusCode(v int32) *ListDerivedIndexResponse {
	s.StatusCode = &v
	return s
}

func (s *ListDerivedIndexResponse) SetBody(v *ListDerivedIndexResponseBody) *ListDerivedIndexResponse {
	s.Body = v
	return s
}

func (s *ListDerivedIndexResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
