// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListGlobalDesktopRuleRelResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListGlobalDesktopRuleRelResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListGlobalDesktopRuleRelResponse
	GetStatusCode() *int32
	SetBody(v *ListGlobalDesktopRuleRelResponseBody) *ListGlobalDesktopRuleRelResponse
	GetBody() *ListGlobalDesktopRuleRelResponseBody
}

type ListGlobalDesktopRuleRelResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListGlobalDesktopRuleRelResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListGlobalDesktopRuleRelResponse) String() string {
	return dara.Prettify(s)
}

func (s ListGlobalDesktopRuleRelResponse) GoString() string {
	return s.String()
}

func (s *ListGlobalDesktopRuleRelResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListGlobalDesktopRuleRelResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListGlobalDesktopRuleRelResponse) GetBody() *ListGlobalDesktopRuleRelResponseBody {
	return s.Body
}

func (s *ListGlobalDesktopRuleRelResponse) SetHeaders(v map[string]*string) *ListGlobalDesktopRuleRelResponse {
	s.Headers = v
	return s
}

func (s *ListGlobalDesktopRuleRelResponse) SetStatusCode(v int32) *ListGlobalDesktopRuleRelResponse {
	s.StatusCode = &v
	return s
}

func (s *ListGlobalDesktopRuleRelResponse) SetBody(v *ListGlobalDesktopRuleRelResponseBody) *ListGlobalDesktopRuleRelResponse {
	s.Body = v
	return s
}

func (s *ListGlobalDesktopRuleRelResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
