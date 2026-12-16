// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitStoryboardShotGenerateResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SubmitStoryboardShotGenerateResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SubmitStoryboardShotGenerateResponse
	GetStatusCode() *int32
	SetBody(v *SubmitStoryboardShotGenerateResponseBody) *SubmitStoryboardShotGenerateResponse
	GetBody() *SubmitStoryboardShotGenerateResponseBody
}

type SubmitStoryboardShotGenerateResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SubmitStoryboardShotGenerateResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SubmitStoryboardShotGenerateResponse) String() string {
	return dara.Prettify(s)
}

func (s SubmitStoryboardShotGenerateResponse) GoString() string {
	return s.String()
}

func (s *SubmitStoryboardShotGenerateResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SubmitStoryboardShotGenerateResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SubmitStoryboardShotGenerateResponse) GetBody() *SubmitStoryboardShotGenerateResponseBody {
	return s.Body
}

func (s *SubmitStoryboardShotGenerateResponse) SetHeaders(v map[string]*string) *SubmitStoryboardShotGenerateResponse {
	s.Headers = v
	return s
}

func (s *SubmitStoryboardShotGenerateResponse) SetStatusCode(v int32) *SubmitStoryboardShotGenerateResponse {
	s.StatusCode = &v
	return s
}

func (s *SubmitStoryboardShotGenerateResponse) SetBody(v *SubmitStoryboardShotGenerateResponseBody) *SubmitStoryboardShotGenerateResponse {
	s.Body = v
	return s
}

func (s *SubmitStoryboardShotGenerateResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
