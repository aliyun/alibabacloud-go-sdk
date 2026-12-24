// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddDatabaseResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *AddDatabaseResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *AddDatabaseResponse
	GetStatusCode() *int32
	SetBody(v *AddDatabaseResponseBody) *AddDatabaseResponse
	GetBody() *AddDatabaseResponseBody
}

type AddDatabaseResponse struct {
	Headers    map[string]*string       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *AddDatabaseResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s AddDatabaseResponse) String() string {
	return dara.Prettify(s)
}

func (s AddDatabaseResponse) GoString() string {
	return s.String()
}

func (s *AddDatabaseResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *AddDatabaseResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *AddDatabaseResponse) GetBody() *AddDatabaseResponseBody {
	return s.Body
}

func (s *AddDatabaseResponse) SetHeaders(v map[string]*string) *AddDatabaseResponse {
	s.Headers = v
	return s
}

func (s *AddDatabaseResponse) SetStatusCode(v int32) *AddDatabaseResponse {
	s.StatusCode = &v
	return s
}

func (s *AddDatabaseResponse) SetBody(v *AddDatabaseResponseBody) *AddDatabaseResponse {
	s.Body = v
	return s
}

func (s *AddDatabaseResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
