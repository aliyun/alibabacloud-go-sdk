// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iOperateOdpsCatalogResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *OperateOdpsCatalogResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *OperateOdpsCatalogResponse
	GetStatusCode() *int32
	SetBody(v *OperateOdpsCatalogResponseBody) *OperateOdpsCatalogResponse
	GetBody() *OperateOdpsCatalogResponseBody
}

type OperateOdpsCatalogResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *OperateOdpsCatalogResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s OperateOdpsCatalogResponse) String() string {
	return dara.Prettify(s)
}

func (s OperateOdpsCatalogResponse) GoString() string {
	return s.String()
}

func (s *OperateOdpsCatalogResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *OperateOdpsCatalogResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *OperateOdpsCatalogResponse) GetBody() *OperateOdpsCatalogResponseBody {
	return s.Body
}

func (s *OperateOdpsCatalogResponse) SetHeaders(v map[string]*string) *OperateOdpsCatalogResponse {
	s.Headers = v
	return s
}

func (s *OperateOdpsCatalogResponse) SetStatusCode(v int32) *OperateOdpsCatalogResponse {
	s.StatusCode = &v
	return s
}

func (s *OperateOdpsCatalogResponse) SetBody(v *OperateOdpsCatalogResponseBody) *OperateOdpsCatalogResponse {
	s.Body = v
	return s
}

func (s *OperateOdpsCatalogResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
