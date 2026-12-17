// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iLeadsProcessRecordsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *LeadsProcessRecordsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *LeadsProcessRecordsResponse
	GetStatusCode() *int32
	SetBody(v *LeadsProcessRecordsResponseBody) *LeadsProcessRecordsResponse
	GetBody() *LeadsProcessRecordsResponseBody
}

type LeadsProcessRecordsResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *LeadsProcessRecordsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s LeadsProcessRecordsResponse) String() string {
	return dara.Prettify(s)
}

func (s LeadsProcessRecordsResponse) GoString() string {
	return s.String()
}

func (s *LeadsProcessRecordsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *LeadsProcessRecordsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *LeadsProcessRecordsResponse) GetBody() *LeadsProcessRecordsResponseBody {
	return s.Body
}

func (s *LeadsProcessRecordsResponse) SetHeaders(v map[string]*string) *LeadsProcessRecordsResponse {
	s.Headers = v
	return s
}

func (s *LeadsProcessRecordsResponse) SetStatusCode(v int32) *LeadsProcessRecordsResponse {
	s.StatusCode = &v
	return s
}

func (s *LeadsProcessRecordsResponse) SetBody(v *LeadsProcessRecordsResponseBody) *LeadsProcessRecordsResponse {
	s.Body = v
	return s
}

func (s *LeadsProcessRecordsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
