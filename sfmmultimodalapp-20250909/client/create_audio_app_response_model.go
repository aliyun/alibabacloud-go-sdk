// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateAudioAppResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateAudioAppResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateAudioAppResponse
	GetStatusCode() *int32
	SetBody(v *CreateAudioAppResponseBody) *CreateAudioAppResponse
	GetBody() *CreateAudioAppResponseBody
}

type CreateAudioAppResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateAudioAppResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateAudioAppResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateAudioAppResponse) GoString() string {
	return s.String()
}

func (s *CreateAudioAppResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateAudioAppResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateAudioAppResponse) GetBody() *CreateAudioAppResponseBody {
	return s.Body
}

func (s *CreateAudioAppResponse) SetHeaders(v map[string]*string) *CreateAudioAppResponse {
	s.Headers = v
	return s
}

func (s *CreateAudioAppResponse) SetStatusCode(v int32) *CreateAudioAppResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateAudioAppResponse) SetBody(v *CreateAudioAppResponseBody) *CreateAudioAppResponse {
	s.Body = v
	return s
}

func (s *CreateAudioAppResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
