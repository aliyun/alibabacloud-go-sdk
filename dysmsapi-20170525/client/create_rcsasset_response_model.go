// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateRCSAssetResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateRCSAssetResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateRCSAssetResponse
	GetStatusCode() *int32
	SetBody(v *CreateRCSAssetResponseBody) *CreateRCSAssetResponse
	GetBody() *CreateRCSAssetResponseBody
}

type CreateRCSAssetResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateRCSAssetResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateRCSAssetResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateRCSAssetResponse) GoString() string {
	return s.String()
}

func (s *CreateRCSAssetResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateRCSAssetResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateRCSAssetResponse) GetBody() *CreateRCSAssetResponseBody {
	return s.Body
}

func (s *CreateRCSAssetResponse) SetHeaders(v map[string]*string) *CreateRCSAssetResponse {
	s.Headers = v
	return s
}

func (s *CreateRCSAssetResponse) SetStatusCode(v int32) *CreateRCSAssetResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateRCSAssetResponse) SetBody(v *CreateRCSAssetResponseBody) *CreateRCSAssetResponse {
	s.Body = v
	return s
}

func (s *CreateRCSAssetResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
