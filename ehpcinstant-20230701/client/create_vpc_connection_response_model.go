// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateVpcConnectionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateVpcConnectionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateVpcConnectionResponse
	GetStatusCode() *int32
	SetBody(v *CreateVpcConnectionResponseBody) *CreateVpcConnectionResponse
	GetBody() *CreateVpcConnectionResponseBody
}

type CreateVpcConnectionResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateVpcConnectionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateVpcConnectionResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateVpcConnectionResponse) GoString() string {
	return s.String()
}

func (s *CreateVpcConnectionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateVpcConnectionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateVpcConnectionResponse) GetBody() *CreateVpcConnectionResponseBody {
	return s.Body
}

func (s *CreateVpcConnectionResponse) SetHeaders(v map[string]*string) *CreateVpcConnectionResponse {
	s.Headers = v
	return s
}

func (s *CreateVpcConnectionResponse) SetStatusCode(v int32) *CreateVpcConnectionResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateVpcConnectionResponse) SetBody(v *CreateVpcConnectionResponseBody) *CreateVpcConnectionResponse {
	s.Body = v
	return s
}

func (s *CreateVpcConnectionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
