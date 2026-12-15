// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iApplyArchiveRuleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ApplyArchiveRuleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ApplyArchiveRuleResponse
	GetStatusCode() *int32
	SetBody(v *ApplyArchiveRuleResponseBody) *ApplyArchiveRuleResponse
	GetBody() *ApplyArchiveRuleResponseBody
}

type ApplyArchiveRuleResponse struct {
	Headers    map[string]*string            `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                        `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ApplyArchiveRuleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ApplyArchiveRuleResponse) String() string {
	return dara.Prettify(s)
}

func (s ApplyArchiveRuleResponse) GoString() string {
	return s.String()
}

func (s *ApplyArchiveRuleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ApplyArchiveRuleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ApplyArchiveRuleResponse) GetBody() *ApplyArchiveRuleResponseBody {
	return s.Body
}

func (s *ApplyArchiveRuleResponse) SetHeaders(v map[string]*string) *ApplyArchiveRuleResponse {
	s.Headers = v
	return s
}

func (s *ApplyArchiveRuleResponse) SetStatusCode(v int32) *ApplyArchiveRuleResponse {
	s.StatusCode = &v
	return s
}

func (s *ApplyArchiveRuleResponse) SetBody(v *ApplyArchiveRuleResponseBody) *ApplyArchiveRuleResponse {
	s.Body = v
	return s
}

func (s *ApplyArchiveRuleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
