// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteRCSAssetResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteRCSAssetResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteRCSAssetResponse
	GetStatusCode() *int32
	SetBody(v *DeleteRCSAssetResponseBody) *DeleteRCSAssetResponse
	GetBody() *DeleteRCSAssetResponseBody
}

type DeleteRCSAssetResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteRCSAssetResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteRCSAssetResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteRCSAssetResponse) GoString() string {
	return s.String()
}

func (s *DeleteRCSAssetResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteRCSAssetResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteRCSAssetResponse) GetBody() *DeleteRCSAssetResponseBody {
	return s.Body
}

func (s *DeleteRCSAssetResponse) SetHeaders(v map[string]*string) *DeleteRCSAssetResponse {
	s.Headers = v
	return s
}

func (s *DeleteRCSAssetResponse) SetStatusCode(v int32) *DeleteRCSAssetResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteRCSAssetResponse) SetBody(v *DeleteRCSAssetResponseBody) *DeleteRCSAssetResponse {
	s.Body = v
	return s
}

func (s *DeleteRCSAssetResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
