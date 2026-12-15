// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDataConnectorResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateDataConnectorResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateDataConnectorResponse
	GetStatusCode() *int32
	SetBody(v *CreateDataConnectorResponseBody) *CreateDataConnectorResponse
	GetBody() *CreateDataConnectorResponseBody
}

type CreateDataConnectorResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateDataConnectorResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateDataConnectorResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateDataConnectorResponse) GoString() string {
	return s.String()
}

func (s *CreateDataConnectorResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateDataConnectorResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateDataConnectorResponse) GetBody() *CreateDataConnectorResponseBody {
	return s.Body
}

func (s *CreateDataConnectorResponse) SetHeaders(v map[string]*string) *CreateDataConnectorResponse {
	s.Headers = v
	return s
}

func (s *CreateDataConnectorResponse) SetStatusCode(v int32) *CreateDataConnectorResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateDataConnectorResponse) SetBody(v *CreateDataConnectorResponseBody) *CreateDataConnectorResponse {
	s.Body = v
	return s
}

func (s *CreateDataConnectorResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
