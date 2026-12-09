// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyDnsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyDnsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyDnsResponse
	GetStatusCode() *int32
	SetBody(v *ModifyDnsResponseBody) *ModifyDnsResponse
	GetBody() *ModifyDnsResponseBody
}

type ModifyDnsResponse struct {
	Headers    map[string]*string     `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                 `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyDnsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyDnsResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyDnsResponse) GoString() string {
	return s.String()
}

func (s *ModifyDnsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyDnsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyDnsResponse) GetBody() *ModifyDnsResponseBody {
	return s.Body
}

func (s *ModifyDnsResponse) SetHeaders(v map[string]*string) *ModifyDnsResponse {
	s.Headers = v
	return s
}

func (s *ModifyDnsResponse) SetStatusCode(v int32) *ModifyDnsResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyDnsResponse) SetBody(v *ModifyDnsResponseBody) *ModifyDnsResponse {
	s.Body = v
	return s
}

func (s *ModifyDnsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
