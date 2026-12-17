// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetCustomerBasicDetailResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetCustomerBasicDetailResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetCustomerBasicDetailResponse
	GetStatusCode() *int32
	SetBody(v *GetCustomerBasicDetailResponseBody) *GetCustomerBasicDetailResponse
	GetBody() *GetCustomerBasicDetailResponseBody
}

type GetCustomerBasicDetailResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetCustomerBasicDetailResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetCustomerBasicDetailResponse) String() string {
	return dara.Prettify(s)
}

func (s GetCustomerBasicDetailResponse) GoString() string {
	return s.String()
}

func (s *GetCustomerBasicDetailResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetCustomerBasicDetailResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetCustomerBasicDetailResponse) GetBody() *GetCustomerBasicDetailResponseBody {
	return s.Body
}

func (s *GetCustomerBasicDetailResponse) SetHeaders(v map[string]*string) *GetCustomerBasicDetailResponse {
	s.Headers = v
	return s
}

func (s *GetCustomerBasicDetailResponse) SetStatusCode(v int32) *GetCustomerBasicDetailResponse {
	s.StatusCode = &v
	return s
}

func (s *GetCustomerBasicDetailResponse) SetBody(v *GetCustomerBasicDetailResponseBody) *GetCustomerBasicDetailResponse {
	s.Body = v
	return s
}

func (s *GetCustomerBasicDetailResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
