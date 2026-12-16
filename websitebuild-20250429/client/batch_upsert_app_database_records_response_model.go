// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchUpsertAppDatabaseRecordsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *BatchUpsertAppDatabaseRecordsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *BatchUpsertAppDatabaseRecordsResponse
	GetStatusCode() *int32
	SetBody(v *BatchUpsertAppDatabaseRecordsResponseBody) *BatchUpsertAppDatabaseRecordsResponse
	GetBody() *BatchUpsertAppDatabaseRecordsResponseBody
}

type BatchUpsertAppDatabaseRecordsResponse struct {
	Headers    map[string]*string                         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *BatchUpsertAppDatabaseRecordsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s BatchUpsertAppDatabaseRecordsResponse) String() string {
	return dara.Prettify(s)
}

func (s BatchUpsertAppDatabaseRecordsResponse) GoString() string {
	return s.String()
}

func (s *BatchUpsertAppDatabaseRecordsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *BatchUpsertAppDatabaseRecordsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *BatchUpsertAppDatabaseRecordsResponse) GetBody() *BatchUpsertAppDatabaseRecordsResponseBody {
	return s.Body
}

func (s *BatchUpsertAppDatabaseRecordsResponse) SetHeaders(v map[string]*string) *BatchUpsertAppDatabaseRecordsResponse {
	s.Headers = v
	return s
}

func (s *BatchUpsertAppDatabaseRecordsResponse) SetStatusCode(v int32) *BatchUpsertAppDatabaseRecordsResponse {
	s.StatusCode = &v
	return s
}

func (s *BatchUpsertAppDatabaseRecordsResponse) SetBody(v *BatchUpsertAppDatabaseRecordsResponseBody) *BatchUpsertAppDatabaseRecordsResponse {
	s.Body = v
	return s
}

func (s *BatchUpsertAppDatabaseRecordsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
