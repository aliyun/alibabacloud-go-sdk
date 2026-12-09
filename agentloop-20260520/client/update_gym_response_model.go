// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateGymResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateGymResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateGymResponse
	GetStatusCode() *int32
	SetBody(v *UpdateGymResponseBody) *UpdateGymResponse
	GetBody() *UpdateGymResponseBody
}

type UpdateGymResponse struct {
	Headers    map[string]*string     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateGymResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateGymResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateGymResponse) GoString() string {
	return s.String()
}

func (s *UpdateGymResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateGymResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateGymResponse) GetBody() *UpdateGymResponseBody {
	return s.Body
}

func (s *UpdateGymResponse) SetHeaders(v map[string]*string) *UpdateGymResponse {
	s.Headers = v
	return s
}

func (s *UpdateGymResponse) SetStatusCode(v int32) *UpdateGymResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateGymResponse) SetBody(v *UpdateGymResponseBody) *UpdateGymResponse {
	s.Body = v
	return s
}

func (s *UpdateGymResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
