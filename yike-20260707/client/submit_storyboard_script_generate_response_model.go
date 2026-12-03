// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSubmitStoryboardScriptGenerateResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SubmitStoryboardScriptGenerateResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SubmitStoryboardScriptGenerateResponse
	GetStatusCode() *int32
	SetBody(v *SubmitStoryboardScriptGenerateResponseBody) *SubmitStoryboardScriptGenerateResponse
	GetBody() *SubmitStoryboardScriptGenerateResponseBody
}

type SubmitStoryboardScriptGenerateResponse struct {
	Headers    map[string]*string                          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SubmitStoryboardScriptGenerateResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SubmitStoryboardScriptGenerateResponse) String() string {
	return dara.Prettify(s)
}

func (s SubmitStoryboardScriptGenerateResponse) GoString() string {
	return s.String()
}

func (s *SubmitStoryboardScriptGenerateResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SubmitStoryboardScriptGenerateResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SubmitStoryboardScriptGenerateResponse) GetBody() *SubmitStoryboardScriptGenerateResponseBody {
	return s.Body
}

func (s *SubmitStoryboardScriptGenerateResponse) SetHeaders(v map[string]*string) *SubmitStoryboardScriptGenerateResponse {
	s.Headers = v
	return s
}

func (s *SubmitStoryboardScriptGenerateResponse) SetStatusCode(v int32) *SubmitStoryboardScriptGenerateResponse {
	s.StatusCode = &v
	return s
}

func (s *SubmitStoryboardScriptGenerateResponse) SetBody(v *SubmitStoryboardScriptGenerateResponseBody) *SubmitStoryboardScriptGenerateResponse {
	s.Body = v
	return s
}

func (s *SubmitStoryboardScriptGenerateResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
