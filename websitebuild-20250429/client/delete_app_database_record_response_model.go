// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAppDatabaseRecordResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteAppDatabaseRecordResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteAppDatabaseRecordResponse
	GetStatusCode() *int32
	SetBody(v *DeleteAppDatabaseRecordResponseBody) *DeleteAppDatabaseRecordResponse
	GetBody() *DeleteAppDatabaseRecordResponseBody
}

type DeleteAppDatabaseRecordResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteAppDatabaseRecordResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteAppDatabaseRecordResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteAppDatabaseRecordResponse) GoString() string {
	return s.String()
}

func (s *DeleteAppDatabaseRecordResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteAppDatabaseRecordResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteAppDatabaseRecordResponse) GetBody() *DeleteAppDatabaseRecordResponseBody {
	return s.Body
}

func (s *DeleteAppDatabaseRecordResponse) SetHeaders(v map[string]*string) *DeleteAppDatabaseRecordResponse {
	s.Headers = v
	return s
}

func (s *DeleteAppDatabaseRecordResponse) SetStatusCode(v int32) *DeleteAppDatabaseRecordResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteAppDatabaseRecordResponse) SetBody(v *DeleteAppDatabaseRecordResponseBody) *DeleteAppDatabaseRecordResponse {
	s.Body = v
	return s
}

func (s *DeleteAppDatabaseRecordResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
