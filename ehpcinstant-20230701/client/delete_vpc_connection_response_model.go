// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteVpcConnectionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteVpcConnectionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteVpcConnectionResponse
	GetStatusCode() *int32
	SetBody(v *DeleteVpcConnectionResponseBody) *DeleteVpcConnectionResponse
	GetBody() *DeleteVpcConnectionResponseBody
}

type DeleteVpcConnectionResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteVpcConnectionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteVpcConnectionResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteVpcConnectionResponse) GoString() string {
	return s.String()
}

func (s *DeleteVpcConnectionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteVpcConnectionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteVpcConnectionResponse) GetBody() *DeleteVpcConnectionResponseBody {
	return s.Body
}

func (s *DeleteVpcConnectionResponse) SetHeaders(v map[string]*string) *DeleteVpcConnectionResponse {
	s.Headers = v
	return s
}

func (s *DeleteVpcConnectionResponse) SetStatusCode(v int32) *DeleteVpcConnectionResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteVpcConnectionResponse) SetBody(v *DeleteVpcConnectionResponseBody) *DeleteVpcConnectionResponse {
	s.Body = v
	return s
}

func (s *DeleteVpcConnectionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
