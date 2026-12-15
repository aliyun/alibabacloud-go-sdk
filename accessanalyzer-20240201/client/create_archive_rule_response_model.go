// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCreateArchiveRuleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CreateArchiveRuleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CreateArchiveRuleResponse
	GetStatusCode() *int32
	SetBody(v *CreateArchiveRuleResponseBody) *CreateArchiveRuleResponse
	GetBody() *CreateArchiveRuleResponseBody
}

type CreateArchiveRuleResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CreateArchiveRuleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CreateArchiveRuleResponse) String() string {
	return dara.Prettify(s)
}

func (s CreateArchiveRuleResponse) GoString() string {
	return s.String()
}

func (s *CreateArchiveRuleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CreateArchiveRuleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CreateArchiveRuleResponse) GetBody() *CreateArchiveRuleResponseBody {
	return s.Body
}

func (s *CreateArchiveRuleResponse) SetHeaders(v map[string]*string) *CreateArchiveRuleResponse {
	s.Headers = v
	return s
}

func (s *CreateArchiveRuleResponse) SetStatusCode(v int32) *CreateArchiveRuleResponse {
	s.StatusCode = &v
	return s
}

func (s *CreateArchiveRuleResponse) SetBody(v *CreateArchiveRuleResponseBody) *CreateArchiveRuleResponse {
	s.Body = v
	return s
}

func (s *CreateArchiveRuleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
