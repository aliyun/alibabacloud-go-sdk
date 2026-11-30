// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGeneralImageGenerationResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GeneralImageGenerationResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GeneralImageGenerationResponse
	GetStatusCode() *int32
	SetBody(v *GeneralImageGenerationResponseBody) *GeneralImageGenerationResponse
	GetBody() *GeneralImageGenerationResponseBody
}

type GeneralImageGenerationResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GeneralImageGenerationResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GeneralImageGenerationResponse) String() string {
	return dara.Prettify(s)
}

func (s GeneralImageGenerationResponse) GoString() string {
	return s.String()
}

func (s *GeneralImageGenerationResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GeneralImageGenerationResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GeneralImageGenerationResponse) GetBody() *GeneralImageGenerationResponseBody {
	return s.Body
}

func (s *GeneralImageGenerationResponse) SetHeaders(v map[string]*string) *GeneralImageGenerationResponse {
	s.Headers = v
	return s
}

func (s *GeneralImageGenerationResponse) SetStatusCode(v int32) *GeneralImageGenerationResponse {
	s.StatusCode = &v
	return s
}

func (s *GeneralImageGenerationResponse) SetBody(v *GeneralImageGenerationResponseBody) *GeneralImageGenerationResponse {
	s.Body = v
	return s
}

func (s *GeneralImageGenerationResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
