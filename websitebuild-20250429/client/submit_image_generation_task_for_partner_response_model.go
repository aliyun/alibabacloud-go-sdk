// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitImageGenerationTaskForPartnerResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SubmitImageGenerationTaskForPartnerResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SubmitImageGenerationTaskForPartnerResponse
	GetStatusCode() *int32
	SetBody(v *SubmitImageGenerationTaskForPartnerResponseBody) *SubmitImageGenerationTaskForPartnerResponse
	GetBody() *SubmitImageGenerationTaskForPartnerResponseBody
}

type SubmitImageGenerationTaskForPartnerResponse struct {
	Headers    map[string]*string                               `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                           `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SubmitImageGenerationTaskForPartnerResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SubmitImageGenerationTaskForPartnerResponse) String() string {
	return dara.Prettify(s)
}

func (s SubmitImageGenerationTaskForPartnerResponse) GoString() string {
	return s.String()
}

func (s *SubmitImageGenerationTaskForPartnerResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SubmitImageGenerationTaskForPartnerResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SubmitImageGenerationTaskForPartnerResponse) GetBody() *SubmitImageGenerationTaskForPartnerResponseBody {
	return s.Body
}

func (s *SubmitImageGenerationTaskForPartnerResponse) SetHeaders(v map[string]*string) *SubmitImageGenerationTaskForPartnerResponse {
	s.Headers = v
	return s
}

func (s *SubmitImageGenerationTaskForPartnerResponse) SetStatusCode(v int32) *SubmitImageGenerationTaskForPartnerResponse {
	s.StatusCode = &v
	return s
}

func (s *SubmitImageGenerationTaskForPartnerResponse) SetBody(v *SubmitImageGenerationTaskForPartnerResponseBody) *SubmitImageGenerationTaskForPartnerResponse {
	s.Body = v
	return s
}

func (s *SubmitImageGenerationTaskForPartnerResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
