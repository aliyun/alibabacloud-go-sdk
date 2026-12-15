// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetImageGenerationTaskForPartnerResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetImageGenerationTaskForPartnerResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetImageGenerationTaskForPartnerResponse
	GetStatusCode() *int32
	SetBody(v *GetImageGenerationTaskForPartnerResponseBody) *GetImageGenerationTaskForPartnerResponse
	GetBody() *GetImageGenerationTaskForPartnerResponseBody
}

type GetImageGenerationTaskForPartnerResponse struct {
	Headers    map[string]*string                            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetImageGenerationTaskForPartnerResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetImageGenerationTaskForPartnerResponse) String() string {
	return dara.Prettify(s)
}

func (s GetImageGenerationTaskForPartnerResponse) GoString() string {
	return s.String()
}

func (s *GetImageGenerationTaskForPartnerResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetImageGenerationTaskForPartnerResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetImageGenerationTaskForPartnerResponse) GetBody() *GetImageGenerationTaskForPartnerResponseBody {
	return s.Body
}

func (s *GetImageGenerationTaskForPartnerResponse) SetHeaders(v map[string]*string) *GetImageGenerationTaskForPartnerResponse {
	s.Headers = v
	return s
}

func (s *GetImageGenerationTaskForPartnerResponse) SetStatusCode(v int32) *GetImageGenerationTaskForPartnerResponse {
	s.StatusCode = &v
	return s
}

func (s *GetImageGenerationTaskForPartnerResponse) SetBody(v *GetImageGenerationTaskForPartnerResponseBody) *GetImageGenerationTaskForPartnerResponse {
	s.Body = v
	return s
}

func (s *GetImageGenerationTaskForPartnerResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
