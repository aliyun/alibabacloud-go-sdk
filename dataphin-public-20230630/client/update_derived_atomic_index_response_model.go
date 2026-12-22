// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateDerivedAtomicIndexResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateDerivedAtomicIndexResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateDerivedAtomicIndexResponse
	GetStatusCode() *int32
	SetBody(v *UpdateDerivedAtomicIndexResponseBody) *UpdateDerivedAtomicIndexResponse
	GetBody() *UpdateDerivedAtomicIndexResponseBody
}

type UpdateDerivedAtomicIndexResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateDerivedAtomicIndexResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateDerivedAtomicIndexResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateDerivedAtomicIndexResponse) GoString() string {
	return s.String()
}

func (s *UpdateDerivedAtomicIndexResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateDerivedAtomicIndexResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateDerivedAtomicIndexResponse) GetBody() *UpdateDerivedAtomicIndexResponseBody {
	return s.Body
}

func (s *UpdateDerivedAtomicIndexResponse) SetHeaders(v map[string]*string) *UpdateDerivedAtomicIndexResponse {
	s.Headers = v
	return s
}

func (s *UpdateDerivedAtomicIndexResponse) SetStatusCode(v int32) *UpdateDerivedAtomicIndexResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateDerivedAtomicIndexResponse) SetBody(v *UpdateDerivedAtomicIndexResponseBody) *UpdateDerivedAtomicIndexResponse {
	s.Body = v
	return s
}

func (s *UpdateDerivedAtomicIndexResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
