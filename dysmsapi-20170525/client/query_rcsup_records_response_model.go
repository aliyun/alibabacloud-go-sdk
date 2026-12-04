// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryRCSUpRecordsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *QueryRCSUpRecordsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *QueryRCSUpRecordsResponse
	GetStatusCode() *int32
	SetBody(v *QueryRCSUpRecordsResponseBody) *QueryRCSUpRecordsResponse
	GetBody() *QueryRCSUpRecordsResponseBody
}

type QueryRCSUpRecordsResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryRCSUpRecordsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryRCSUpRecordsResponse) String() string {
	return dara.Prettify(s)
}

func (s QueryRCSUpRecordsResponse) GoString() string {
	return s.String()
}

func (s *QueryRCSUpRecordsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *QueryRCSUpRecordsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *QueryRCSUpRecordsResponse) GetBody() *QueryRCSUpRecordsResponseBody {
	return s.Body
}

func (s *QueryRCSUpRecordsResponse) SetHeaders(v map[string]*string) *QueryRCSUpRecordsResponse {
	s.Headers = v
	return s
}

func (s *QueryRCSUpRecordsResponse) SetStatusCode(v int32) *QueryRCSUpRecordsResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryRCSUpRecordsResponse) SetBody(v *QueryRCSUpRecordsResponseBody) *QueryRCSUpRecordsResponse {
	s.Body = v
	return s
}

func (s *QueryRCSUpRecordsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
