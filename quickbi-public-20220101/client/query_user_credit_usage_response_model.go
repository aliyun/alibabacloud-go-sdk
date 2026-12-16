// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryUserCreditUsageResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *QueryUserCreditUsageResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *QueryUserCreditUsageResponse
	GetStatusCode() *int32
	SetBody(v *QueryUserCreditUsageResponseBody) *QueryUserCreditUsageResponse
	GetBody() *QueryUserCreditUsageResponseBody
}

type QueryUserCreditUsageResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryUserCreditUsageResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryUserCreditUsageResponse) String() string {
	return dara.Prettify(s)
}

func (s QueryUserCreditUsageResponse) GoString() string {
	return s.String()
}

func (s *QueryUserCreditUsageResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *QueryUserCreditUsageResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *QueryUserCreditUsageResponse) GetBody() *QueryUserCreditUsageResponseBody {
	return s.Body
}

func (s *QueryUserCreditUsageResponse) SetHeaders(v map[string]*string) *QueryUserCreditUsageResponse {
	s.Headers = v
	return s
}

func (s *QueryUserCreditUsageResponse) SetStatusCode(v int32) *QueryUserCreditUsageResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryUserCreditUsageResponse) SetBody(v *QueryUserCreditUsageResponseBody) *QueryUserCreditUsageResponse {
	s.Body = v
	return s
}

func (s *QueryUserCreditUsageResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
