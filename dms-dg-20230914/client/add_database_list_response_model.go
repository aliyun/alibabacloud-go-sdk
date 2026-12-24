// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddDatabaseListResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *AddDatabaseListResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *AddDatabaseListResponse
	GetStatusCode() *int32
	SetBody(v *AddDatabaseListResponseBody) *AddDatabaseListResponse
	GetBody() *AddDatabaseListResponseBody
}

type AddDatabaseListResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *AddDatabaseListResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s AddDatabaseListResponse) String() string {
	return dara.Prettify(s)
}

func (s AddDatabaseListResponse) GoString() string {
	return s.String()
}

func (s *AddDatabaseListResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *AddDatabaseListResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *AddDatabaseListResponse) GetBody() *AddDatabaseListResponseBody {
	return s.Body
}

func (s *AddDatabaseListResponse) SetHeaders(v map[string]*string) *AddDatabaseListResponse {
	s.Headers = v
	return s
}

func (s *AddDatabaseListResponse) SetStatusCode(v int32) *AddDatabaseListResponse {
	s.StatusCode = &v
	return s
}

func (s *AddDatabaseListResponse) SetBody(v *AddDatabaseListResponseBody) *AddDatabaseListResponse {
	s.Body = v
	return s
}

func (s *AddDatabaseListResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
