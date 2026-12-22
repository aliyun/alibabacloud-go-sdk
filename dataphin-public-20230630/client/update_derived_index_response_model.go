// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateDerivedIndexResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateDerivedIndexResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateDerivedIndexResponse
	GetStatusCode() *int32
	SetBody(v *UpdateDerivedIndexResponseBody) *UpdateDerivedIndexResponse
	GetBody() *UpdateDerivedIndexResponseBody
}

type UpdateDerivedIndexResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateDerivedIndexResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateDerivedIndexResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateDerivedIndexResponse) GoString() string {
	return s.String()
}

func (s *UpdateDerivedIndexResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateDerivedIndexResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateDerivedIndexResponse) GetBody() *UpdateDerivedIndexResponseBody {
	return s.Body
}

func (s *UpdateDerivedIndexResponse) SetHeaders(v map[string]*string) *UpdateDerivedIndexResponse {
	s.Headers = v
	return s
}

func (s *UpdateDerivedIndexResponse) SetStatusCode(v int32) *UpdateDerivedIndexResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateDerivedIndexResponse) SetBody(v *UpdateDerivedIndexResponseBody) *UpdateDerivedIndexResponse {
	s.Body = v
	return s
}

func (s *UpdateDerivedIndexResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
