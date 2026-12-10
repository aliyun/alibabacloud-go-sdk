// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateManagedCollectorResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateManagedCollectorResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateManagedCollectorResponse
	GetStatusCode() *int32
	SetBody(v *UpdateManagedCollectorResponseBody) *UpdateManagedCollectorResponse
	GetBody() *UpdateManagedCollectorResponseBody
}

type UpdateManagedCollectorResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateManagedCollectorResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateManagedCollectorResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateManagedCollectorResponse) GoString() string {
	return s.String()
}

func (s *UpdateManagedCollectorResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateManagedCollectorResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateManagedCollectorResponse) GetBody() *UpdateManagedCollectorResponseBody {
	return s.Body
}

func (s *UpdateManagedCollectorResponse) SetHeaders(v map[string]*string) *UpdateManagedCollectorResponse {
	s.Headers = v
	return s
}

func (s *UpdateManagedCollectorResponse) SetStatusCode(v int32) *UpdateManagedCollectorResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateManagedCollectorResponse) SetBody(v *UpdateManagedCollectorResponseBody) *UpdateManagedCollectorResponse {
	s.Body = v
	return s
}

func (s *UpdateManagedCollectorResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
