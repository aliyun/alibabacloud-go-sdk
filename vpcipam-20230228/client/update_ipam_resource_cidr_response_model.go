// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateIpamResourceCidrResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateIpamResourceCidrResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateIpamResourceCidrResponse
	GetStatusCode() *int32
	SetBody(v *UpdateIpamResourceCidrResponseBody) *UpdateIpamResourceCidrResponse
	GetBody() *UpdateIpamResourceCidrResponseBody
}

type UpdateIpamResourceCidrResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateIpamResourceCidrResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateIpamResourceCidrResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateIpamResourceCidrResponse) GoString() string {
	return s.String()
}

func (s *UpdateIpamResourceCidrResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateIpamResourceCidrResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateIpamResourceCidrResponse) GetBody() *UpdateIpamResourceCidrResponseBody {
	return s.Body
}

func (s *UpdateIpamResourceCidrResponse) SetHeaders(v map[string]*string) *UpdateIpamResourceCidrResponse {
	s.Headers = v
	return s
}

func (s *UpdateIpamResourceCidrResponse) SetStatusCode(v int32) *UpdateIpamResourceCidrResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateIpamResourceCidrResponse) SetBody(v *UpdateIpamResourceCidrResponseBody) *UpdateIpamResourceCidrResponse {
	s.Body = v
	return s
}

func (s *UpdateIpamResourceCidrResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
