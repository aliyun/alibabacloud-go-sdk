// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryRCSSendRecordsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *QueryRCSSendRecordsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *QueryRCSSendRecordsResponse
	GetStatusCode() *int32
	SetBody(v *QueryRCSSendRecordsResponseBody) *QueryRCSSendRecordsResponse
	GetBody() *QueryRCSSendRecordsResponseBody
}

type QueryRCSSendRecordsResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryRCSSendRecordsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryRCSSendRecordsResponse) String() string {
	return dara.Prettify(s)
}

func (s QueryRCSSendRecordsResponse) GoString() string {
	return s.String()
}

func (s *QueryRCSSendRecordsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *QueryRCSSendRecordsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *QueryRCSSendRecordsResponse) GetBody() *QueryRCSSendRecordsResponseBody {
	return s.Body
}

func (s *QueryRCSSendRecordsResponse) SetHeaders(v map[string]*string) *QueryRCSSendRecordsResponse {
	s.Headers = v
	return s
}

func (s *QueryRCSSendRecordsResponse) SetStatusCode(v int32) *QueryRCSSendRecordsResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryRCSSendRecordsResponse) SetBody(v *QueryRCSSendRecordsResponseBody) *QueryRCSSendRecordsResponse {
	s.Body = v
	return s
}

func (s *QueryRCSSendRecordsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
