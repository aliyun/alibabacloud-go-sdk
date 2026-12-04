// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListTenantObjectBindingsByAsyncResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListTenantObjectBindingsByAsyncResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListTenantObjectBindingsByAsyncResponse
	GetStatusCode() *int32
	SetBody(v *ListTenantObjectBindingsByAsyncResponseBody) *ListTenantObjectBindingsByAsyncResponse
	GetBody() *ListTenantObjectBindingsByAsyncResponseBody
}

type ListTenantObjectBindingsByAsyncResponse struct {
	Headers    map[string]*string                           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListTenantObjectBindingsByAsyncResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListTenantObjectBindingsByAsyncResponse) String() string {
	return dara.Prettify(s)
}

func (s ListTenantObjectBindingsByAsyncResponse) GoString() string {
	return s.String()
}

func (s *ListTenantObjectBindingsByAsyncResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListTenantObjectBindingsByAsyncResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListTenantObjectBindingsByAsyncResponse) GetBody() *ListTenantObjectBindingsByAsyncResponseBody {
	return s.Body
}

func (s *ListTenantObjectBindingsByAsyncResponse) SetHeaders(v map[string]*string) *ListTenantObjectBindingsByAsyncResponse {
	s.Headers = v
	return s
}

func (s *ListTenantObjectBindingsByAsyncResponse) SetStatusCode(v int32) *ListTenantObjectBindingsByAsyncResponse {
	s.StatusCode = &v
	return s
}

func (s *ListTenantObjectBindingsByAsyncResponse) SetBody(v *ListTenantObjectBindingsByAsyncResponseBody) *ListTenantObjectBindingsByAsyncResponse {
	s.Body = v
	return s
}

func (s *ListTenantObjectBindingsByAsyncResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
