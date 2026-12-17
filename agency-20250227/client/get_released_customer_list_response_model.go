// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetReleasedCustomerListResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetReleasedCustomerListResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetReleasedCustomerListResponse
	GetStatusCode() *int32
	SetBody(v *GetReleasedCustomerListResponseBody) *GetReleasedCustomerListResponse
	GetBody() *GetReleasedCustomerListResponseBody
}

type GetReleasedCustomerListResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetReleasedCustomerListResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetReleasedCustomerListResponse) String() string {
	return dara.Prettify(s)
}

func (s GetReleasedCustomerListResponse) GoString() string {
	return s.String()
}

func (s *GetReleasedCustomerListResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetReleasedCustomerListResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetReleasedCustomerListResponse) GetBody() *GetReleasedCustomerListResponseBody {
	return s.Body
}

func (s *GetReleasedCustomerListResponse) SetHeaders(v map[string]*string) *GetReleasedCustomerListResponse {
	s.Headers = v
	return s
}

func (s *GetReleasedCustomerListResponse) SetStatusCode(v int32) *GetReleasedCustomerListResponse {
	s.StatusCode = &v
	return s
}

func (s *GetReleasedCustomerListResponse) SetBody(v *GetReleasedCustomerListResponseBody) *GetReleasedCustomerListResponse {
	s.Body = v
	return s
}

func (s *GetReleasedCustomerListResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
