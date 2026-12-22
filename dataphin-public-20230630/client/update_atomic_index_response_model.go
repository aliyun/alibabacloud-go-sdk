// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAtomicIndexResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateAtomicIndexResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateAtomicIndexResponse
	GetStatusCode() *int32
	SetBody(v *UpdateAtomicIndexResponseBody) *UpdateAtomicIndexResponse
	GetBody() *UpdateAtomicIndexResponseBody
}

type UpdateAtomicIndexResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateAtomicIndexResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateAtomicIndexResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateAtomicIndexResponse) GoString() string {
	return s.String()
}

func (s *UpdateAtomicIndexResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateAtomicIndexResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateAtomicIndexResponse) GetBody() *UpdateAtomicIndexResponseBody {
	return s.Body
}

func (s *UpdateAtomicIndexResponse) SetHeaders(v map[string]*string) *UpdateAtomicIndexResponse {
	s.Headers = v
	return s
}

func (s *UpdateAtomicIndexResponse) SetStatusCode(v int32) *UpdateAtomicIndexResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateAtomicIndexResponse) SetBody(v *UpdateAtomicIndexResponseBody) *UpdateAtomicIndexResponse {
	s.Body = v
	return s
}

func (s *UpdateAtomicIndexResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
