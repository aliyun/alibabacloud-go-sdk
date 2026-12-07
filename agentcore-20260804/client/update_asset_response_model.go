// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAssetResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateAssetResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateAssetResponse
	GetStatusCode() *int32
	SetBody(v *UpdateAssetResponseBody) *UpdateAssetResponse
	GetBody() *UpdateAssetResponseBody
}

type UpdateAssetResponse struct {
	Headers    map[string]*string       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateAssetResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateAssetResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateAssetResponse) GoString() string {
	return s.String()
}

func (s *UpdateAssetResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateAssetResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateAssetResponse) GetBody() *UpdateAssetResponseBody {
	return s.Body
}

func (s *UpdateAssetResponse) SetHeaders(v map[string]*string) *UpdateAssetResponse {
	s.Headers = v
	return s
}

func (s *UpdateAssetResponse) SetStatusCode(v int32) *UpdateAssetResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateAssetResponse) SetBody(v *UpdateAssetResponseBody) *UpdateAssetResponse {
	s.Body = v
	return s
}

func (s *UpdateAssetResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
