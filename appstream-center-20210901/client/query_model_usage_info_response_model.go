// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryModelUsageInfoResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *QueryModelUsageInfoResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *QueryModelUsageInfoResponse
	GetStatusCode() *int32
	SetBody(v *QueryModelUsageInfoResponseBody) *QueryModelUsageInfoResponse
	GetBody() *QueryModelUsageInfoResponseBody
}

type QueryModelUsageInfoResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryModelUsageInfoResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryModelUsageInfoResponse) String() string {
	return dara.Prettify(s)
}

func (s QueryModelUsageInfoResponse) GoString() string {
	return s.String()
}

func (s *QueryModelUsageInfoResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *QueryModelUsageInfoResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *QueryModelUsageInfoResponse) GetBody() *QueryModelUsageInfoResponseBody {
	return s.Body
}

func (s *QueryModelUsageInfoResponse) SetHeaders(v map[string]*string) *QueryModelUsageInfoResponse {
	s.Headers = v
	return s
}

func (s *QueryModelUsageInfoResponse) SetStatusCode(v int32) *QueryModelUsageInfoResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryModelUsageInfoResponse) SetBody(v *QueryModelUsageInfoResponseBody) *QueryModelUsageInfoResponse {
	s.Body = v
	return s
}

func (s *QueryModelUsageInfoResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
