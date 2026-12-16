// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListRiskAttackSurfaceAssetsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListRiskAttackSurfaceAssetsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListRiskAttackSurfaceAssetsResponse
	GetStatusCode() *int32
	SetBody(v *ListRiskAttackSurfaceAssetsResponseBody) *ListRiskAttackSurfaceAssetsResponse
	GetBody() *ListRiskAttackSurfaceAssetsResponseBody
}

type ListRiskAttackSurfaceAssetsResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListRiskAttackSurfaceAssetsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListRiskAttackSurfaceAssetsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListRiskAttackSurfaceAssetsResponse) GoString() string {
	return s.String()
}

func (s *ListRiskAttackSurfaceAssetsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListRiskAttackSurfaceAssetsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListRiskAttackSurfaceAssetsResponse) GetBody() *ListRiskAttackSurfaceAssetsResponseBody {
	return s.Body
}

func (s *ListRiskAttackSurfaceAssetsResponse) SetHeaders(v map[string]*string) *ListRiskAttackSurfaceAssetsResponse {
	s.Headers = v
	return s
}

func (s *ListRiskAttackSurfaceAssetsResponse) SetStatusCode(v int32) *ListRiskAttackSurfaceAssetsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListRiskAttackSurfaceAssetsResponse) SetBody(v *ListRiskAttackSurfaceAssetsResponseBody) *ListRiskAttackSurfaceAssetsResponse {
	s.Body = v
	return s
}

func (s *ListRiskAttackSurfaceAssetsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
