// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteAssetResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteAssetResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteAssetResponse
	GetStatusCode() *int32
	SetBody(v *DeleteAssetResponseBody) *DeleteAssetResponse
	GetBody() *DeleteAssetResponseBody
}

type DeleteAssetResponse struct {
	Headers    map[string]*string       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteAssetResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteAssetResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteAssetResponse) GoString() string {
	return s.String()
}

func (s *DeleteAssetResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteAssetResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteAssetResponse) GetBody() *DeleteAssetResponseBody {
	return s.Body
}

func (s *DeleteAssetResponse) SetHeaders(v map[string]*string) *DeleteAssetResponse {
	s.Headers = v
	return s
}

func (s *DeleteAssetResponse) SetStatusCode(v int32) *DeleteAssetResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteAssetResponse) SetBody(v *DeleteAssetResponseBody) *DeleteAssetResponse {
	s.Body = v
	return s
}

func (s *DeleteAssetResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
