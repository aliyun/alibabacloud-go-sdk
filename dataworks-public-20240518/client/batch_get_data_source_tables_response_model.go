// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iBatchGetDataSourceTablesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *BatchGetDataSourceTablesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *BatchGetDataSourceTablesResponse
	GetStatusCode() *int32
	SetBody(v *BatchGetDataSourceTablesResponseBody) *BatchGetDataSourceTablesResponse
	GetBody() *BatchGetDataSourceTablesResponseBody
}

type BatchGetDataSourceTablesResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *BatchGetDataSourceTablesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s BatchGetDataSourceTablesResponse) String() string {
	return dara.Prettify(s)
}

func (s BatchGetDataSourceTablesResponse) GoString() string {
	return s.String()
}

func (s *BatchGetDataSourceTablesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *BatchGetDataSourceTablesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *BatchGetDataSourceTablesResponse) GetBody() *BatchGetDataSourceTablesResponseBody {
	return s.Body
}

func (s *BatchGetDataSourceTablesResponse) SetHeaders(v map[string]*string) *BatchGetDataSourceTablesResponse {
	s.Headers = v
	return s
}

func (s *BatchGetDataSourceTablesResponse) SetStatusCode(v int32) *BatchGetDataSourceTablesResponse {
	s.StatusCode = &v
	return s
}

func (s *BatchGetDataSourceTablesResponse) SetBody(v *BatchGetDataSourceTablesResponseBody) *BatchGetDataSourceTablesResponse {
	s.Body = v
	return s
}

func (s *BatchGetDataSourceTablesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
