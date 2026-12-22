// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDerivedAtomicIndexResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateDerivedAtomicIndexResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateDerivedAtomicIndexResponse
	GetStatusCode() *int32
	SetBody(v *CreateDerivedAtomicIndexResponseBody) *CreateDerivedAtomicIndexResponse
	GetBody() *CreateDerivedAtomicIndexResponseBody
}

type CreateDerivedAtomicIndexResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateDerivedAtomicIndexResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateDerivedAtomicIndexResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateDerivedAtomicIndexResponse) GoString() string {
	return s.String()
}

func (s *CreateDerivedAtomicIndexResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateDerivedAtomicIndexResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateDerivedAtomicIndexResponse) GetBody() *CreateDerivedAtomicIndexResponseBody {
	return s.Body
}

func (s *CreateDerivedAtomicIndexResponse) SetHeaders(v map[string]*string) *CreateDerivedAtomicIndexResponse {
	s.Headers = v
	return s
}

func (s *CreateDerivedAtomicIndexResponse) SetStatusCode(v int32) *CreateDerivedAtomicIndexResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateDerivedAtomicIndexResponse) SetBody(v *CreateDerivedAtomicIndexResponseBody) *CreateDerivedAtomicIndexResponse {
	s.Body = v
	return s
}

func (s *CreateDerivedAtomicIndexResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
