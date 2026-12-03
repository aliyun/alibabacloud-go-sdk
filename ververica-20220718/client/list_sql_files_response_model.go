// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListSqlFilesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListSqlFilesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListSqlFilesResponse
	GetStatusCode() *int32
	SetBody(v *ListSqlFilesResponseBody) *ListSqlFilesResponse
	GetBody() *ListSqlFilesResponseBody
}

type ListSqlFilesResponse struct {
	Headers    map[string]*string        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListSqlFilesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListSqlFilesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListSqlFilesResponse) GoString() string {
	return s.String()
}

func (s *ListSqlFilesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListSqlFilesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListSqlFilesResponse) GetBody() *ListSqlFilesResponseBody {
	return s.Body
}

func (s *ListSqlFilesResponse) SetHeaders(v map[string]*string) *ListSqlFilesResponse {
	s.Headers = v
	return s
}

func (s *ListSqlFilesResponse) SetStatusCode(v int32) *ListSqlFilesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListSqlFilesResponse) SetBody(v *ListSqlFilesResponseBody) *ListSqlFilesResponse {
	s.Body = v
	return s
}

func (s *ListSqlFilesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
