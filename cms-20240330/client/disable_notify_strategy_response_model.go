// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDisableNotifyStrategyResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DisableNotifyStrategyResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DisableNotifyStrategyResponse
	GetStatusCode() *int32
	SetBody(v *DisableNotifyStrategyResponseBody) *DisableNotifyStrategyResponse
	GetBody() *DisableNotifyStrategyResponseBody
}

type DisableNotifyStrategyResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DisableNotifyStrategyResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DisableNotifyStrategyResponse) String() string {
	return dara.Prettify(s)
}

func (s DisableNotifyStrategyResponse) GoString() string {
	return s.String()
}

func (s *DisableNotifyStrategyResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DisableNotifyStrategyResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DisableNotifyStrategyResponse) GetBody() *DisableNotifyStrategyResponseBody {
	return s.Body
}

func (s *DisableNotifyStrategyResponse) SetHeaders(v map[string]*string) *DisableNotifyStrategyResponse {
	s.Headers = v
	return s
}

func (s *DisableNotifyStrategyResponse) SetStatusCode(v int32) *DisableNotifyStrategyResponse {
	s.StatusCode = &v
	return s
}

func (s *DisableNotifyStrategyResponse) SetBody(v *DisableNotifyStrategyResponseBody) *DisableNotifyStrategyResponse {
	s.Body = v
	return s
}

func (s *DisableNotifyStrategyResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
