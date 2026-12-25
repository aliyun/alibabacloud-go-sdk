// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteGatewayCacheDiskResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteGatewayCacheDiskResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteGatewayCacheDiskResponse
	GetStatusCode() *int32
	SetBody(v *DeleteGatewayCacheDiskResponseBody) *DeleteGatewayCacheDiskResponse
	GetBody() *DeleteGatewayCacheDiskResponseBody
}

type DeleteGatewayCacheDiskResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteGatewayCacheDiskResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteGatewayCacheDiskResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteGatewayCacheDiskResponse) GoString() string {
	return s.String()
}

func (s *DeleteGatewayCacheDiskResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteGatewayCacheDiskResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteGatewayCacheDiskResponse) GetBody() *DeleteGatewayCacheDiskResponseBody {
	return s.Body
}

func (s *DeleteGatewayCacheDiskResponse) SetHeaders(v map[string]*string) *DeleteGatewayCacheDiskResponse {
	s.Headers = v
	return s
}

func (s *DeleteGatewayCacheDiskResponse) SetStatusCode(v int32) *DeleteGatewayCacheDiskResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteGatewayCacheDiskResponse) SetBody(v *DeleteGatewayCacheDiskResponseBody) *DeleteGatewayCacheDiskResponse {
	s.Body = v
	return s
}

func (s *DeleteGatewayCacheDiskResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
