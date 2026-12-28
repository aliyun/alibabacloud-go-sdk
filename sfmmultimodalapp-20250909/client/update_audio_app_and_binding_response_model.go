// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateAudioAppAndBindingResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateAudioAppAndBindingResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateAudioAppAndBindingResponse
	GetStatusCode() *int32
	SetBody(v *UpdateAudioAppAndBindingResponseBody) *UpdateAudioAppAndBindingResponse
	GetBody() *UpdateAudioAppAndBindingResponseBody
}

type UpdateAudioAppAndBindingResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateAudioAppAndBindingResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateAudioAppAndBindingResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateAudioAppAndBindingResponse) GoString() string {
	return s.String()
}

func (s *UpdateAudioAppAndBindingResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateAudioAppAndBindingResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateAudioAppAndBindingResponse) GetBody() *UpdateAudioAppAndBindingResponseBody {
	return s.Body
}

func (s *UpdateAudioAppAndBindingResponse) SetHeaders(v map[string]*string) *UpdateAudioAppAndBindingResponse {
	s.Headers = v
	return s
}

func (s *UpdateAudioAppAndBindingResponse) SetStatusCode(v int32) *UpdateAudioAppAndBindingResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateAudioAppAndBindingResponse) SetBody(v *UpdateAudioAppAndBindingResponseBody) *UpdateAudioAppAndBindingResponse {
	s.Body = v
	return s
}

func (s *UpdateAudioAppAndBindingResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
