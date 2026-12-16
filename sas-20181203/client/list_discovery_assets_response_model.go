// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListDiscoveryAssetsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListDiscoveryAssetsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListDiscoveryAssetsResponse
	GetStatusCode() *int32
	SetBody(v *ListDiscoveryAssetsResponseBody) *ListDiscoveryAssetsResponse
	GetBody() *ListDiscoveryAssetsResponseBody
}

type ListDiscoveryAssetsResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListDiscoveryAssetsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListDiscoveryAssetsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListDiscoveryAssetsResponse) GoString() string {
	return s.String()
}

func (s *ListDiscoveryAssetsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListDiscoveryAssetsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListDiscoveryAssetsResponse) GetBody() *ListDiscoveryAssetsResponseBody {
	return s.Body
}

func (s *ListDiscoveryAssetsResponse) SetHeaders(v map[string]*string) *ListDiscoveryAssetsResponse {
	s.Headers = v
	return s
}

func (s *ListDiscoveryAssetsResponse) SetStatusCode(v int32) *ListDiscoveryAssetsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListDiscoveryAssetsResponse) SetBody(v *ListDiscoveryAssetsResponseBody) *ListDiscoveryAssetsResponse {
	s.Body = v
	return s
}

func (s *ListDiscoveryAssetsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
