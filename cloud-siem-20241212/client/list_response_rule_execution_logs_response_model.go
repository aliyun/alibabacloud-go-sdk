// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iListResponseRuleExecutionLogsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ListResponseRuleExecutionLogsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ListResponseRuleExecutionLogsResponse
	GetStatusCode() *int32
	SetBody(v *ListResponseRuleExecutionLogsResponseBody) *ListResponseRuleExecutionLogsResponse
	GetBody() *ListResponseRuleExecutionLogsResponseBody
}

type ListResponseRuleExecutionLogsResponse struct {
	Headers    map[string]*string                         `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                     `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ListResponseRuleExecutionLogsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ListResponseRuleExecutionLogsResponse) String() string {
	return dara.Prettify(s)
}

func (s ListResponseRuleExecutionLogsResponse) GoString() string {
	return s.String()
}

func (s *ListResponseRuleExecutionLogsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ListResponseRuleExecutionLogsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ListResponseRuleExecutionLogsResponse) GetBody() *ListResponseRuleExecutionLogsResponseBody {
	return s.Body
}

func (s *ListResponseRuleExecutionLogsResponse) SetHeaders(v map[string]*string) *ListResponseRuleExecutionLogsResponse {
	s.Headers = v
	return s
}

func (s *ListResponseRuleExecutionLogsResponse) SetStatusCode(v int32) *ListResponseRuleExecutionLogsResponse {
	s.StatusCode = &v
	return s
}

func (s *ListResponseRuleExecutionLogsResponse) SetBody(v *ListResponseRuleExecutionLogsResponseBody) *ListResponseRuleExecutionLogsResponse {
	s.Body = v
	return s
}

func (s *ListResponseRuleExecutionLogsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
