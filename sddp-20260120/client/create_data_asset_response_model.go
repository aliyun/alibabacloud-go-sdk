// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateDataAssetResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateDataAssetResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateDataAssetResponse
	GetStatusCode() *int32
	SetBody(v *CreateDataAssetResponseBody) *CreateDataAssetResponse
	GetBody() *CreateDataAssetResponseBody
}

type CreateDataAssetResponse struct {
	Headers    map[string]*string           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateDataAssetResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateDataAssetResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateDataAssetResponse) GoString() string {
	return s.String()
}

func (s *CreateDataAssetResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateDataAssetResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateDataAssetResponse) GetBody() *CreateDataAssetResponseBody {
	return s.Body
}

func (s *CreateDataAssetResponse) SetHeaders(v map[string]*string) *CreateDataAssetResponse {
	s.Headers = v
	return s
}

func (s *CreateDataAssetResponse) SetStatusCode(v int32) *CreateDataAssetResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateDataAssetResponse) SetBody(v *CreateDataAssetResponseBody) *CreateDataAssetResponse {
	s.Body = v
	return s
}

func (s *CreateDataAssetResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
