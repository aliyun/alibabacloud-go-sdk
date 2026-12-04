// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iReflectEntityPortraitResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ReflectEntityPortraitResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ReflectEntityPortraitResponse
	GetStatusCode() *int32
	SetBody(v *ReflectEntityPortraitResponseBody) *ReflectEntityPortraitResponse
	GetBody() *ReflectEntityPortraitResponseBody
}

type ReflectEntityPortraitResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ReflectEntityPortraitResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ReflectEntityPortraitResponse) String() string {
	return dara.Prettify(s)
}

func (s ReflectEntityPortraitResponse) GoString() string {
	return s.String()
}

func (s *ReflectEntityPortraitResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ReflectEntityPortraitResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ReflectEntityPortraitResponse) GetBody() *ReflectEntityPortraitResponseBody {
	return s.Body
}

func (s *ReflectEntityPortraitResponse) SetHeaders(v map[string]*string) *ReflectEntityPortraitResponse {
	s.Headers = v
	return s
}

func (s *ReflectEntityPortraitResponse) SetStatusCode(v int32) *ReflectEntityPortraitResponse {
	s.StatusCode = &v
	return s
}

func (s *ReflectEntityPortraitResponse) SetBody(v *ReflectEntityPortraitResponseBody) *ReflectEntityPortraitResponse {
	s.Body = v
	return s
}

func (s *ReflectEntityPortraitResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
