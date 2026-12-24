// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetUserDatabasesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetUserDatabasesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetUserDatabasesResponse
	GetStatusCode() *int32
	SetBody(v *GetUserDatabasesResponseBody) *GetUserDatabasesResponse
	GetBody() *GetUserDatabasesResponseBody
}

type GetUserDatabasesResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetUserDatabasesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetUserDatabasesResponse) String() string {
	return dara.Prettify(s)
}

func (s GetUserDatabasesResponse) GoString() string {
	return s.String()
}

func (s *GetUserDatabasesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetUserDatabasesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetUserDatabasesResponse) GetBody() *GetUserDatabasesResponseBody {
	return s.Body
}

func (s *GetUserDatabasesResponse) SetHeaders(v map[string]*string) *GetUserDatabasesResponse {
	s.Headers = v
	return s
}

func (s *GetUserDatabasesResponse) SetStatusCode(v int32) *GetUserDatabasesResponse {
	s.StatusCode = &v
	return s
}

func (s *GetUserDatabasesResponse) SetBody(v *GetUserDatabasesResponseBody) *GetUserDatabasesResponse {
	s.Body = v
	return s
}

func (s *GetUserDatabasesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
