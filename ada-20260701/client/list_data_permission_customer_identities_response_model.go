// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDataPermissionCustomerIdentitiesResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListDataPermissionCustomerIdentitiesResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListDataPermissionCustomerIdentitiesResponse
	GetStatusCode() *int32
	SetBody(v *ListDataPermissionCustomerIdentitiesResponseBody) *ListDataPermissionCustomerIdentitiesResponse
	GetBody() *ListDataPermissionCustomerIdentitiesResponseBody
}

type ListDataPermissionCustomerIdentitiesResponse struct {
	Headers    map[string]*string                                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListDataPermissionCustomerIdentitiesResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListDataPermissionCustomerIdentitiesResponse) String() string {
	return dara.Prettify(s)
}

func (s ListDataPermissionCustomerIdentitiesResponse) GoString() string {
	return s.String()
}

func (s *ListDataPermissionCustomerIdentitiesResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListDataPermissionCustomerIdentitiesResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListDataPermissionCustomerIdentitiesResponse) GetBody() *ListDataPermissionCustomerIdentitiesResponseBody {
	return s.Body
}

func (s *ListDataPermissionCustomerIdentitiesResponse) SetHeaders(v map[string]*string) *ListDataPermissionCustomerIdentitiesResponse {
	s.Headers = v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesResponse) SetStatusCode(v int32) *ListDataPermissionCustomerIdentitiesResponse {
	s.StatusCode = &v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesResponse) SetBody(v *ListDataPermissionCustomerIdentitiesResponseBody) *ListDataPermissionCustomerIdentitiesResponse {
	s.Body = v
	return s
}

func (s *ListDataPermissionCustomerIdentitiesResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
