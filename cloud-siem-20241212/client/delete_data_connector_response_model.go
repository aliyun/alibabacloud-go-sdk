// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteDataConnectorResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteDataConnectorResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteDataConnectorResponse
	GetStatusCode() *int32
	SetBody(v *DeleteDataConnectorResponseBody) *DeleteDataConnectorResponse
	GetBody() *DeleteDataConnectorResponseBody
}

type DeleteDataConnectorResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteDataConnectorResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteDataConnectorResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteDataConnectorResponse) GoString() string {
	return s.String()
}

func (s *DeleteDataConnectorResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteDataConnectorResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteDataConnectorResponse) GetBody() *DeleteDataConnectorResponseBody {
	return s.Body
}

func (s *DeleteDataConnectorResponse) SetHeaders(v map[string]*string) *DeleteDataConnectorResponse {
	s.Headers = v
	return s
}

func (s *DeleteDataConnectorResponse) SetStatusCode(v int32) *DeleteDataConnectorResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteDataConnectorResponse) SetBody(v *DeleteDataConnectorResponseBody) *DeleteDataConnectorResponse {
	s.Body = v
	return s
}

func (s *DeleteDataConnectorResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
