// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDatabaseAccessPointResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListDatabaseAccessPointResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListDatabaseAccessPointResponse
	GetStatusCode() *int32
	SetBody(v *ListDatabaseAccessPointResponseBody) *ListDatabaseAccessPointResponse
	GetBody() *ListDatabaseAccessPointResponseBody
}

type ListDatabaseAccessPointResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListDatabaseAccessPointResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListDatabaseAccessPointResponse) String() string {
	return dara.Prettify(s)
}

func (s ListDatabaseAccessPointResponse) GoString() string {
	return s.String()
}

func (s *ListDatabaseAccessPointResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListDatabaseAccessPointResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListDatabaseAccessPointResponse) GetBody() *ListDatabaseAccessPointResponseBody {
	return s.Body
}

func (s *ListDatabaseAccessPointResponse) SetHeaders(v map[string]*string) *ListDatabaseAccessPointResponse {
	s.Headers = v
	return s
}

func (s *ListDatabaseAccessPointResponse) SetStatusCode(v int32) *ListDatabaseAccessPointResponse {
	s.StatusCode = &v
	return s
}

func (s *ListDatabaseAccessPointResponse) SetBody(v *ListDatabaseAccessPointResponseBody) *ListDatabaseAccessPointResponse {
	s.Body = v
	return s
}

func (s *ListDatabaseAccessPointResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
