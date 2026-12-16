// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryAppDatabaseRecordsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *QueryAppDatabaseRecordsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *QueryAppDatabaseRecordsResponse
	GetStatusCode() *int32
	SetBody(v *QueryAppDatabaseRecordsResponseBody) *QueryAppDatabaseRecordsResponse
	GetBody() *QueryAppDatabaseRecordsResponseBody
}

type QueryAppDatabaseRecordsResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryAppDatabaseRecordsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryAppDatabaseRecordsResponse) String() string {
	return dara.Prettify(s)
}

func (s QueryAppDatabaseRecordsResponse) GoString() string {
	return s.String()
}

func (s *QueryAppDatabaseRecordsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *QueryAppDatabaseRecordsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *QueryAppDatabaseRecordsResponse) GetBody() *QueryAppDatabaseRecordsResponseBody {
	return s.Body
}

func (s *QueryAppDatabaseRecordsResponse) SetHeaders(v map[string]*string) *QueryAppDatabaseRecordsResponse {
	s.Headers = v
	return s
}

func (s *QueryAppDatabaseRecordsResponse) SetStatusCode(v int32) *QueryAppDatabaseRecordsResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryAppDatabaseRecordsResponse) SetBody(v *QueryAppDatabaseRecordsResponseBody) *QueryAppDatabaseRecordsResponse {
	s.Body = v
	return s
}

func (s *QueryAppDatabaseRecordsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
