// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetVendorModulesPermissionResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetVendorModulesPermissionResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetVendorModulesPermissionResponse
	GetStatusCode() *int32
	SetBody(v *GetVendorModulesPermissionResponseBody) *GetVendorModulesPermissionResponse
	GetBody() *GetVendorModulesPermissionResponseBody
}

type GetVendorModulesPermissionResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetVendorModulesPermissionResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetVendorModulesPermissionResponse) String() string {
	return dara.Prettify(s)
}

func (s GetVendorModulesPermissionResponse) GoString() string {
	return s.String()
}

func (s *GetVendorModulesPermissionResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetVendorModulesPermissionResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetVendorModulesPermissionResponse) GetBody() *GetVendorModulesPermissionResponseBody {
	return s.Body
}

func (s *GetVendorModulesPermissionResponse) SetHeaders(v map[string]*string) *GetVendorModulesPermissionResponse {
	s.Headers = v
	return s
}

func (s *GetVendorModulesPermissionResponse) SetStatusCode(v int32) *GetVendorModulesPermissionResponse {
	s.StatusCode = &v
	return s
}

func (s *GetVendorModulesPermissionResponse) SetBody(v *GetVendorModulesPermissionResponseBody) *GetVendorModulesPermissionResponse {
	s.Body = v
	return s
}

func (s *GetVendorModulesPermissionResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
