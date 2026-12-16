// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iChangeGatewaySpecResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ChangeGatewaySpecResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ChangeGatewaySpecResponse
	GetStatusCode() *int32
	SetBody(v *ChangeGatewaySpecResponseBody) *ChangeGatewaySpecResponse
	GetBody() *ChangeGatewaySpecResponseBody
}

type ChangeGatewaySpecResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ChangeGatewaySpecResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ChangeGatewaySpecResponse) String() string {
	return dara.Prettify(s)
}

func (s ChangeGatewaySpecResponse) GoString() string {
	return s.String()
}

func (s *ChangeGatewaySpecResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ChangeGatewaySpecResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ChangeGatewaySpecResponse) GetBody() *ChangeGatewaySpecResponseBody {
	return s.Body
}

func (s *ChangeGatewaySpecResponse) SetHeaders(v map[string]*string) *ChangeGatewaySpecResponse {
	s.Headers = v
	return s
}

func (s *ChangeGatewaySpecResponse) SetStatusCode(v int32) *ChangeGatewaySpecResponse {
	s.StatusCode = &v
	return s
}

func (s *ChangeGatewaySpecResponse) SetBody(v *ChangeGatewaySpecResponseBody) *ChangeGatewaySpecResponse {
	s.Body = v
	return s
}

func (s *ChangeGatewaySpecResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
