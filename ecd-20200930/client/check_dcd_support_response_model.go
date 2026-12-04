// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckDcdSupportResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CheckDcdSupportResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CheckDcdSupportResponse
	GetStatusCode() *int32
	SetBody(v *CheckDcdSupportResponseBody) *CheckDcdSupportResponse
	GetBody() *CheckDcdSupportResponseBody
}

type CheckDcdSupportResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CheckDcdSupportResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CheckDcdSupportResponse) String() string {
	return dara.Prettify(s)
}

func (s CheckDcdSupportResponse) GoString() string {
	return s.String()
}

func (s *CheckDcdSupportResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CheckDcdSupportResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CheckDcdSupportResponse) GetBody() *CheckDcdSupportResponseBody {
	return s.Body
}

func (s *CheckDcdSupportResponse) SetHeaders(v map[string]*string) *CheckDcdSupportResponse {
	s.Headers = v
	return s
}

func (s *CheckDcdSupportResponse) SetStatusCode(v int32) *CheckDcdSupportResponse {
	s.StatusCode = &v
	return s
}

func (s *CheckDcdSupportResponse) SetBody(v *CheckDcdSupportResponseBody) *CheckDcdSupportResponse {
	s.Body = v
	return s
}

func (s *CheckDcdSupportResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
