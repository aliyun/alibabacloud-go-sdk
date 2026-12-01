// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyNetworkPackageResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyNetworkPackageResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyNetworkPackageResponse
	GetStatusCode() *int32
	SetBody(v *ModifyNetworkPackageResponseBody) *ModifyNetworkPackageResponse
	GetBody() *ModifyNetworkPackageResponseBody
}

type ModifyNetworkPackageResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyNetworkPackageResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyNetworkPackageResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyNetworkPackageResponse) GoString() string {
	return s.String()
}

func (s *ModifyNetworkPackageResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyNetworkPackageResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyNetworkPackageResponse) GetBody() *ModifyNetworkPackageResponseBody {
	return s.Body
}

func (s *ModifyNetworkPackageResponse) SetHeaders(v map[string]*string) *ModifyNetworkPackageResponse {
	s.Headers = v
	return s
}

func (s *ModifyNetworkPackageResponse) SetStatusCode(v int32) *ModifyNetworkPackageResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyNetworkPackageResponse) SetBody(v *ModifyNetworkPackageResponseBody) *ModifyNetworkPackageResponse {
	s.Body = v
	return s
}

func (s *ModifyNetworkPackageResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
