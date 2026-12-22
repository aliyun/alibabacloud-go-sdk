// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAtomicIndexResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateAtomicIndexResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateAtomicIndexResponse
	GetStatusCode() *int32
	SetBody(v *CreateAtomicIndexResponseBody) *CreateAtomicIndexResponse
	GetBody() *CreateAtomicIndexResponseBody
}

type CreateAtomicIndexResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateAtomicIndexResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateAtomicIndexResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateAtomicIndexResponse) GoString() string {
	return s.String()
}

func (s *CreateAtomicIndexResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateAtomicIndexResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateAtomicIndexResponse) GetBody() *CreateAtomicIndexResponseBody {
	return s.Body
}

func (s *CreateAtomicIndexResponse) SetHeaders(v map[string]*string) *CreateAtomicIndexResponse {
	s.Headers = v
	return s
}

func (s *CreateAtomicIndexResponse) SetStatusCode(v int32) *CreateAtomicIndexResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateAtomicIndexResponse) SetBody(v *CreateAtomicIndexResponseBody) *CreateAtomicIndexResponse {
	s.Body = v
	return s
}

func (s *CreateAtomicIndexResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
