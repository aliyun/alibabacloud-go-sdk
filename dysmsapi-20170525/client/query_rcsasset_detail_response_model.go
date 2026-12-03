// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryRCSAssetDetailResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *QueryRCSAssetDetailResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *QueryRCSAssetDetailResponse
	GetStatusCode() *int32
	SetBody(v *QueryRCSAssetDetailResponseBody) *QueryRCSAssetDetailResponse
	GetBody() *QueryRCSAssetDetailResponseBody
}

type QueryRCSAssetDetailResponse struct {
	Headers    map[string]*string               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryRCSAssetDetailResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryRCSAssetDetailResponse) String() string {
	return dara.Prettify(s)
}

func (s QueryRCSAssetDetailResponse) GoString() string {
	return s.String()
}

func (s *QueryRCSAssetDetailResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *QueryRCSAssetDetailResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *QueryRCSAssetDetailResponse) GetBody() *QueryRCSAssetDetailResponseBody {
	return s.Body
}

func (s *QueryRCSAssetDetailResponse) SetHeaders(v map[string]*string) *QueryRCSAssetDetailResponse {
	s.Headers = v
	return s
}

func (s *QueryRCSAssetDetailResponse) SetStatusCode(v int32) *QueryRCSAssetDetailResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryRCSAssetDetailResponse) SetBody(v *QueryRCSAssetDetailResponseBody) *QueryRCSAssetDetailResponse {
	s.Body = v
	return s
}

func (s *QueryRCSAssetDetailResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
