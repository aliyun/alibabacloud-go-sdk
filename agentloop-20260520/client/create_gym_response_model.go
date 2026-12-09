// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateGymResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateGymResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateGymResponse
	GetStatusCode() *int32
	SetBody(v *CreateGymResponseBody) *CreateGymResponse
	GetBody() *CreateGymResponseBody
}

type CreateGymResponse struct {
	Headers    map[string]*string     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateGymResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateGymResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateGymResponse) GoString() string {
	return s.String()
}

func (s *CreateGymResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateGymResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateGymResponse) GetBody() *CreateGymResponseBody {
	return s.Body
}

func (s *CreateGymResponse) SetHeaders(v map[string]*string) *CreateGymResponse {
	s.Headers = v
	return s
}

func (s *CreateGymResponse) SetStatusCode(v int32) *CreateGymResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateGymResponse) SetBody(v *CreateGymResponseBody) *CreateGymResponse {
	s.Body = v
	return s
}

func (s *CreateGymResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
