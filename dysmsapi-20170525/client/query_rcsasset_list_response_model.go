// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iQueryRCSAssetListResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *QueryRCSAssetListResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *QueryRCSAssetListResponse
	GetStatusCode() *int32
	SetBody(v *QueryRCSAssetListResponseBody) *QueryRCSAssetListResponse
	GetBody() *QueryRCSAssetListResponseBody
}

type QueryRCSAssetListResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *QueryRCSAssetListResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s QueryRCSAssetListResponse) String() string {
	return dara.Prettify(s)
}

func (s QueryRCSAssetListResponse) GoString() string {
	return s.String()
}

func (s *QueryRCSAssetListResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *QueryRCSAssetListResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *QueryRCSAssetListResponse) GetBody() *QueryRCSAssetListResponseBody {
	return s.Body
}

func (s *QueryRCSAssetListResponse) SetHeaders(v map[string]*string) *QueryRCSAssetListResponse {
	s.Headers = v
	return s
}

func (s *QueryRCSAssetListResponse) SetStatusCode(v int32) *QueryRCSAssetListResponse {
	s.StatusCode = &v
	return s
}

func (s *QueryRCSAssetListResponse) SetBody(v *QueryRCSAssetListResponseBody) *QueryRCSAssetListResponse {
	s.Body = v
	return s
}

func (s *QueryRCSAssetListResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
