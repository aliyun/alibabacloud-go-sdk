// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iImageTranslationGenerativeAsyncResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ImageTranslationGenerativeAsyncResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ImageTranslationGenerativeAsyncResponse
	GetStatusCode() *int32
	SetBody(v *ImageTranslationGenerativeAsyncResponseBody) *ImageTranslationGenerativeAsyncResponse
	GetBody() *ImageTranslationGenerativeAsyncResponseBody
}

type ImageTranslationGenerativeAsyncResponse struct {
	Headers    map[string]*string                           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ImageTranslationGenerativeAsyncResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ImageTranslationGenerativeAsyncResponse) String() string {
	return dara.Prettify(s)
}

func (s ImageTranslationGenerativeAsyncResponse) GoString() string {
	return s.String()
}

func (s *ImageTranslationGenerativeAsyncResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ImageTranslationGenerativeAsyncResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ImageTranslationGenerativeAsyncResponse) GetBody() *ImageTranslationGenerativeAsyncResponseBody {
	return s.Body
}

func (s *ImageTranslationGenerativeAsyncResponse) SetHeaders(v map[string]*string) *ImageTranslationGenerativeAsyncResponse {
	s.Headers = v
	return s
}

func (s *ImageTranslationGenerativeAsyncResponse) SetStatusCode(v int32) *ImageTranslationGenerativeAsyncResponse {
	s.StatusCode = &v
	return s
}

func (s *ImageTranslationGenerativeAsyncResponse) SetBody(v *ImageTranslationGenerativeAsyncResponseBody) *ImageTranslationGenerativeAsyncResponse {
	s.Body = v
	return s
}

func (s *ImageTranslationGenerativeAsyncResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
