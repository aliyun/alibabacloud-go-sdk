// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iTagMetaAssetResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *TagMetaAssetResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *TagMetaAssetResponse
	GetStatusCode() *int32
	SetBody(v *TagMetaAssetResponseBody) *TagMetaAssetResponse
	GetBody() *TagMetaAssetResponseBody
}

type TagMetaAssetResponse struct {
	Headers    map[string]*string        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *TagMetaAssetResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s TagMetaAssetResponse) String() string {
	return dara.Prettify(s)
}

func (s TagMetaAssetResponse) GoString() string {
	return s.String()
}

func (s *TagMetaAssetResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *TagMetaAssetResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *TagMetaAssetResponse) GetBody() *TagMetaAssetResponseBody {
	return s.Body
}

func (s *TagMetaAssetResponse) SetHeaders(v map[string]*string) *TagMetaAssetResponse {
	s.Headers = v
	return s
}

func (s *TagMetaAssetResponse) SetStatusCode(v int32) *TagMetaAssetResponse {
	s.StatusCode = &v
	return s
}

func (s *TagMetaAssetResponse) SetBody(v *TagMetaAssetResponseBody) *TagMetaAssetResponse {
	s.Body = v
	return s
}

func (s *TagMetaAssetResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
