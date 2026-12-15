// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iGetArchiveRuleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *GetArchiveRuleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *GetArchiveRuleResponse
	GetStatusCode() *int32
	SetBody(v *GetArchiveRuleResponseBody) *GetArchiveRuleResponse
	GetBody() *GetArchiveRuleResponseBody
}

type GetArchiveRuleResponse struct {
	Headers    map[string]*string          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *GetArchiveRuleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s GetArchiveRuleResponse) String() string {
	return dara.Prettify(s)
}

func (s GetArchiveRuleResponse) GoString() string {
	return s.String()
}

func (s *GetArchiveRuleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *GetArchiveRuleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *GetArchiveRuleResponse) GetBody() *GetArchiveRuleResponseBody {
	return s.Body
}

func (s *GetArchiveRuleResponse) SetHeaders(v map[string]*string) *GetArchiveRuleResponse {
	s.Headers = v
	return s
}

func (s *GetArchiveRuleResponse) SetStatusCode(v int32) *GetArchiveRuleResponse {
	s.StatusCode = &v
	return s
}

func (s *GetArchiveRuleResponse) SetBody(v *GetArchiveRuleResponseBody) *GetArchiveRuleResponse {
	s.Body = v
	return s
}

func (s *GetArchiveRuleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
