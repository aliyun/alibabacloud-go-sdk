// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetDataConnectorResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetDataConnectorResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetDataConnectorResponse
	GetStatusCode() *int32
	SetBody(v *GetDataConnectorResponseBody) *GetDataConnectorResponse
	GetBody() *GetDataConnectorResponseBody
}

type GetDataConnectorResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetDataConnectorResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetDataConnectorResponse) String() string {
	return dara.Prettify(s)
}

func (s GetDataConnectorResponse) GoString() string {
	return s.String()
}

func (s *GetDataConnectorResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetDataConnectorResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetDataConnectorResponse) GetBody() *GetDataConnectorResponseBody {
	return s.Body
}

func (s *GetDataConnectorResponse) SetHeaders(v map[string]*string) *GetDataConnectorResponse {
	s.Headers = v
	return s
}

func (s *GetDataConnectorResponse) SetStatusCode(v int32) *GetDataConnectorResponse {
	s.StatusCode = &v
	return s
}

func (s *GetDataConnectorResponse) SetBody(v *GetDataConnectorResponseBody) *GetDataConnectorResponse {
	s.Body = v
	return s
}

func (s *GetDataConnectorResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
