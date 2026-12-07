// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetOfficeSiteBindAdminResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetOfficeSiteBindAdminResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetOfficeSiteBindAdminResponse
	GetStatusCode() *int32
	SetBody(v *GetOfficeSiteBindAdminResponseBody) *GetOfficeSiteBindAdminResponse
	GetBody() *GetOfficeSiteBindAdminResponseBody
}

type GetOfficeSiteBindAdminResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetOfficeSiteBindAdminResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetOfficeSiteBindAdminResponse) String() string {
	return dara.Prettify(s)
}

func (s GetOfficeSiteBindAdminResponse) GoString() string {
	return s.String()
}

func (s *GetOfficeSiteBindAdminResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetOfficeSiteBindAdminResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetOfficeSiteBindAdminResponse) GetBody() *GetOfficeSiteBindAdminResponseBody {
	return s.Body
}

func (s *GetOfficeSiteBindAdminResponse) SetHeaders(v map[string]*string) *GetOfficeSiteBindAdminResponse {
	s.Headers = v
	return s
}

func (s *GetOfficeSiteBindAdminResponse) SetStatusCode(v int32) *GetOfficeSiteBindAdminResponse {
	s.StatusCode = &v
	return s
}

func (s *GetOfficeSiteBindAdminResponse) SetBody(v *GetOfficeSiteBindAdminResponseBody) *GetOfficeSiteBindAdminResponse {
	s.Body = v
	return s
}

func (s *GetOfficeSiteBindAdminResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
