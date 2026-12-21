// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateModelConcurrencyLimitResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateModelConcurrencyLimitResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateModelConcurrencyLimitResponse
	GetStatusCode() *int32
	SetBody(v *UpdateModelConcurrencyLimitResponseBody) *UpdateModelConcurrencyLimitResponse
	GetBody() *UpdateModelConcurrencyLimitResponseBody
}

type UpdateModelConcurrencyLimitResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateModelConcurrencyLimitResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateModelConcurrencyLimitResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateModelConcurrencyLimitResponse) GoString() string {
	return s.String()
}

func (s *UpdateModelConcurrencyLimitResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateModelConcurrencyLimitResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateModelConcurrencyLimitResponse) GetBody() *UpdateModelConcurrencyLimitResponseBody {
	return s.Body
}

func (s *UpdateModelConcurrencyLimitResponse) SetHeaders(v map[string]*string) *UpdateModelConcurrencyLimitResponse {
	s.Headers = v
	return s
}

func (s *UpdateModelConcurrencyLimitResponse) SetStatusCode(v int32) *UpdateModelConcurrencyLimitResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateModelConcurrencyLimitResponse) SetBody(v *UpdateModelConcurrencyLimitResponseBody) *UpdateModelConcurrencyLimitResponse {
	s.Body = v
	return s
}

func (s *UpdateModelConcurrencyLimitResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
