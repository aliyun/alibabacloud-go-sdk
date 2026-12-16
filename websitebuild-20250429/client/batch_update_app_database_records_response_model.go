// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchUpdateAppDatabaseRecordsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *BatchUpdateAppDatabaseRecordsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *BatchUpdateAppDatabaseRecordsResponse
	GetStatusCode() *int32
	SetBody(v *BatchUpdateAppDatabaseRecordsResponseBody) *BatchUpdateAppDatabaseRecordsResponse
	GetBody() *BatchUpdateAppDatabaseRecordsResponseBody
}

type BatchUpdateAppDatabaseRecordsResponse struct {
	Headers    map[string]*string                         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *BatchUpdateAppDatabaseRecordsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s BatchUpdateAppDatabaseRecordsResponse) String() string {
	return dara.Prettify(s)
}

func (s BatchUpdateAppDatabaseRecordsResponse) GoString() string {
	return s.String()
}

func (s *BatchUpdateAppDatabaseRecordsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *BatchUpdateAppDatabaseRecordsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *BatchUpdateAppDatabaseRecordsResponse) GetBody() *BatchUpdateAppDatabaseRecordsResponseBody {
	return s.Body
}

func (s *BatchUpdateAppDatabaseRecordsResponse) SetHeaders(v map[string]*string) *BatchUpdateAppDatabaseRecordsResponse {
	s.Headers = v
	return s
}

func (s *BatchUpdateAppDatabaseRecordsResponse) SetStatusCode(v int32) *BatchUpdateAppDatabaseRecordsResponse {
	s.StatusCode = &v
	return s
}

func (s *BatchUpdateAppDatabaseRecordsResponse) SetBody(v *BatchUpdateAppDatabaseRecordsResponseBody) *BatchUpdateAppDatabaseRecordsResponse {
	s.Body = v
	return s
}

func (s *BatchUpdateAppDatabaseRecordsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
