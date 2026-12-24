// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iConnectDatabaseResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ConnectDatabaseResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ConnectDatabaseResponse
	GetStatusCode() *int32
	SetBody(v *ConnectDatabaseResponseBody) *ConnectDatabaseResponse
	GetBody() *ConnectDatabaseResponseBody
}

type ConnectDatabaseResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ConnectDatabaseResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ConnectDatabaseResponse) String() string {
	return dara.Prettify(s)
}

func (s ConnectDatabaseResponse) GoString() string {
	return s.String()
}

func (s *ConnectDatabaseResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ConnectDatabaseResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ConnectDatabaseResponse) GetBody() *ConnectDatabaseResponseBody {
	return s.Body
}

func (s *ConnectDatabaseResponse) SetHeaders(v map[string]*string) *ConnectDatabaseResponse {
	s.Headers = v
	return s
}

func (s *ConnectDatabaseResponse) SetStatusCode(v int32) *ConnectDatabaseResponse {
	s.StatusCode = &v
	return s
}

func (s *ConnectDatabaseResponse) SetBody(v *ConnectDatabaseResponseBody) *ConnectDatabaseResponse {
	s.Body = v
	return s
}

func (s *ConnectDatabaseResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
