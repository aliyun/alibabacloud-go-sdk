// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCheckSdnInEffectResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CheckSdnInEffectResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CheckSdnInEffectResponse
	GetStatusCode() *int32
	SetBody(v *CheckSdnInEffectResponseBody) *CheckSdnInEffectResponse
	GetBody() *CheckSdnInEffectResponseBody
}

type CheckSdnInEffectResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CheckSdnInEffectResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CheckSdnInEffectResponse) String() string {
	return dara.Prettify(s)
}

func (s CheckSdnInEffectResponse) GoString() string {
	return s.String()
}

func (s *CheckSdnInEffectResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CheckSdnInEffectResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CheckSdnInEffectResponse) GetBody() *CheckSdnInEffectResponseBody {
	return s.Body
}

func (s *CheckSdnInEffectResponse) SetHeaders(v map[string]*string) *CheckSdnInEffectResponse {
	s.Headers = v
	return s
}

func (s *CheckSdnInEffectResponse) SetStatusCode(v int32) *CheckSdnInEffectResponse {
	s.StatusCode = &v
	return s
}

func (s *CheckSdnInEffectResponse) SetBody(v *CheckSdnInEffectResponseBody) *CheckSdnInEffectResponse {
	s.Body = v
	return s
}

func (s *CheckSdnInEffectResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
