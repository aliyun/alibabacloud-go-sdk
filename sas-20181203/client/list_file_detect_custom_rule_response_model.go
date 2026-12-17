// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListFileDetectCustomRuleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListFileDetectCustomRuleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListFileDetectCustomRuleResponse
	GetStatusCode() *int32
	SetBody(v *ListFileDetectCustomRuleResponseBody) *ListFileDetectCustomRuleResponse
	GetBody() *ListFileDetectCustomRuleResponseBody
}

type ListFileDetectCustomRuleResponse struct {
	Headers    map[string]*string                    `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListFileDetectCustomRuleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListFileDetectCustomRuleResponse) String() string {
	return dara.Prettify(s)
}

func (s ListFileDetectCustomRuleResponse) GoString() string {
	return s.String()
}

func (s *ListFileDetectCustomRuleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListFileDetectCustomRuleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListFileDetectCustomRuleResponse) GetBody() *ListFileDetectCustomRuleResponseBody {
	return s.Body
}

func (s *ListFileDetectCustomRuleResponse) SetHeaders(v map[string]*string) *ListFileDetectCustomRuleResponse {
	s.Headers = v
	return s
}

func (s *ListFileDetectCustomRuleResponse) SetStatusCode(v int32) *ListFileDetectCustomRuleResponse {
	s.StatusCode = &v
	return s
}

func (s *ListFileDetectCustomRuleResponse) SetBody(v *ListFileDetectCustomRuleResponseBody) *ListFileDetectCustomRuleResponse {
	s.Body = v
	return s
}

func (s *ListFileDetectCustomRuleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
