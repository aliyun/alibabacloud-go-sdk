// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitStoryboardMaterialGenerateResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SubmitStoryboardMaterialGenerateResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SubmitStoryboardMaterialGenerateResponse
	GetStatusCode() *int32
	SetBody(v *SubmitStoryboardMaterialGenerateResponseBody) *SubmitStoryboardMaterialGenerateResponse
	GetBody() *SubmitStoryboardMaterialGenerateResponseBody
}

type SubmitStoryboardMaterialGenerateResponse struct {
	Headers    map[string]*string                            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SubmitStoryboardMaterialGenerateResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SubmitStoryboardMaterialGenerateResponse) String() string {
	return dara.Prettify(s)
}

func (s SubmitStoryboardMaterialGenerateResponse) GoString() string {
	return s.String()
}

func (s *SubmitStoryboardMaterialGenerateResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SubmitStoryboardMaterialGenerateResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SubmitStoryboardMaterialGenerateResponse) GetBody() *SubmitStoryboardMaterialGenerateResponseBody {
	return s.Body
}

func (s *SubmitStoryboardMaterialGenerateResponse) SetHeaders(v map[string]*string) *SubmitStoryboardMaterialGenerateResponse {
	s.Headers = v
	return s
}

func (s *SubmitStoryboardMaterialGenerateResponse) SetStatusCode(v int32) *SubmitStoryboardMaterialGenerateResponse {
	s.StatusCode = &v
	return s
}

func (s *SubmitStoryboardMaterialGenerateResponse) SetBody(v *SubmitStoryboardMaterialGenerateResponseBody) *SubmitStoryboardMaterialGenerateResponse {
	s.Body = v
	return s
}

func (s *SubmitStoryboardMaterialGenerateResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
