// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryModelUsageListResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *QueryModelUsageListResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *QueryModelUsageListResponse
	GetStatusCode() *int32
	SetBody(v *QueryModelUsageListResponseBody) *QueryModelUsageListResponse
	GetBody() *QueryModelUsageListResponseBody
}

type QueryModelUsageListResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryModelUsageListResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryModelUsageListResponse) String() string {
	return dara.Prettify(s)
}

func (s QueryModelUsageListResponse) GoString() string {
	return s.String()
}

func (s *QueryModelUsageListResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *QueryModelUsageListResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *QueryModelUsageListResponse) GetBody() *QueryModelUsageListResponseBody {
	return s.Body
}

func (s *QueryModelUsageListResponse) SetHeaders(v map[string]*string) *QueryModelUsageListResponse {
	s.Headers = v
	return s
}

func (s *QueryModelUsageListResponse) SetStatusCode(v int32) *QueryModelUsageListResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryModelUsageListResponse) SetBody(v *QueryModelUsageListResponseBody) *QueryModelUsageListResponse {
	s.Body = v
	return s
}

func (s *QueryModelUsageListResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
