// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetEffectivePlanResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetEffectivePlanResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetEffectivePlanResponse
	GetStatusCode() *int32
	SetBody(v *GetEffectivePlanResponseBody) *GetEffectivePlanResponse
	GetBody() *GetEffectivePlanResponseBody
}

type GetEffectivePlanResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetEffectivePlanResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetEffectivePlanResponse) String() string {
	return dara.Prettify(s)
}

func (s GetEffectivePlanResponse) GoString() string {
	return s.String()
}

func (s *GetEffectivePlanResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetEffectivePlanResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetEffectivePlanResponse) GetBody() *GetEffectivePlanResponseBody {
	return s.Body
}

func (s *GetEffectivePlanResponse) SetHeaders(v map[string]*string) *GetEffectivePlanResponse {
	s.Headers = v
	return s
}

func (s *GetEffectivePlanResponse) SetStatusCode(v int32) *GetEffectivePlanResponse {
	s.StatusCode = &v
	return s
}

func (s *GetEffectivePlanResponse) SetBody(v *GetEffectivePlanResponseBody) *GetEffectivePlanResponse {
	s.Body = v
	return s
}

func (s *GetEffectivePlanResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
