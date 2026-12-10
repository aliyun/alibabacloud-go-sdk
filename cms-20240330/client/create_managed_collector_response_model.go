// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateManagedCollectorResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateManagedCollectorResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateManagedCollectorResponse
	GetStatusCode() *int32
	SetBody(v *CreateManagedCollectorResponseBody) *CreateManagedCollectorResponse
	GetBody() *CreateManagedCollectorResponseBody
}

type CreateManagedCollectorResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateManagedCollectorResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateManagedCollectorResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateManagedCollectorResponse) GoString() string {
	return s.String()
}

func (s *CreateManagedCollectorResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateManagedCollectorResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateManagedCollectorResponse) GetBody() *CreateManagedCollectorResponseBody {
	return s.Body
}

func (s *CreateManagedCollectorResponse) SetHeaders(v map[string]*string) *CreateManagedCollectorResponse {
	s.Headers = v
	return s
}

func (s *CreateManagedCollectorResponse) SetStatusCode(v int32) *CreateManagedCollectorResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateManagedCollectorResponse) SetBody(v *CreateManagedCollectorResponseBody) *CreateManagedCollectorResponse {
	s.Body = v
	return s
}

func (s *CreateManagedCollectorResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
