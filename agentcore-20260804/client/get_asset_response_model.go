// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetAssetResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetAssetResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetAssetResponse
	GetStatusCode() *int32
	SetBody(v *GetAssetResponseBody) *GetAssetResponse
	GetBody() *GetAssetResponseBody
}

type GetAssetResponse struct {
	Headers    map[string]*string    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetAssetResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetAssetResponse) String() string {
	return dara.Prettify(s)
}

func (s GetAssetResponse) GoString() string {
	return s.String()
}

func (s *GetAssetResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetAssetResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetAssetResponse) GetBody() *GetAssetResponseBody {
	return s.Body
}

func (s *GetAssetResponse) SetHeaders(v map[string]*string) *GetAssetResponse {
	s.Headers = v
	return s
}

func (s *GetAssetResponse) SetStatusCode(v int32) *GetAssetResponse {
	s.StatusCode = &v
	return s
}

func (s *GetAssetResponse) SetBody(v *GetAssetResponseBody) *GetAssetResponse {
	s.Body = v
	return s
}

func (s *GetAssetResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
