// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAggregateAppDatabaseRecordsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *AggregateAppDatabaseRecordsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *AggregateAppDatabaseRecordsResponse
	GetStatusCode() *int32
	SetBody(v *AggregateAppDatabaseRecordsResponseBody) *AggregateAppDatabaseRecordsResponse
	GetBody() *AggregateAppDatabaseRecordsResponseBody
}

type AggregateAppDatabaseRecordsResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *AggregateAppDatabaseRecordsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s AggregateAppDatabaseRecordsResponse) String() string {
	return dara.Prettify(s)
}

func (s AggregateAppDatabaseRecordsResponse) GoString() string {
	return s.String()
}

func (s *AggregateAppDatabaseRecordsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *AggregateAppDatabaseRecordsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *AggregateAppDatabaseRecordsResponse) GetBody() *AggregateAppDatabaseRecordsResponseBody {
	return s.Body
}

func (s *AggregateAppDatabaseRecordsResponse) SetHeaders(v map[string]*string) *AggregateAppDatabaseRecordsResponse {
	s.Headers = v
	return s
}

func (s *AggregateAppDatabaseRecordsResponse) SetStatusCode(v int32) *AggregateAppDatabaseRecordsResponse {
	s.StatusCode = &v
	return s
}

func (s *AggregateAppDatabaseRecordsResponse) SetBody(v *AggregateAppDatabaseRecordsResponseBody) *AggregateAppDatabaseRecordsResponse {
	s.Body = v
	return s
}

func (s *AggregateAppDatabaseRecordsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
