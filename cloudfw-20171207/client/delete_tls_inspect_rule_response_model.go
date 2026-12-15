// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteTlsInspectRuleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteTlsInspectRuleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteTlsInspectRuleResponse
	GetStatusCode() *int32
	SetBody(v *DeleteTlsInspectRuleResponseBody) *DeleteTlsInspectRuleResponse
	GetBody() *DeleteTlsInspectRuleResponseBody
}

type DeleteTlsInspectRuleResponse struct {
	Headers    map[string]*string                `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                            `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteTlsInspectRuleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteTlsInspectRuleResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteTlsInspectRuleResponse) GoString() string {
	return s.String()
}

func (s *DeleteTlsInspectRuleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteTlsInspectRuleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteTlsInspectRuleResponse) GetBody() *DeleteTlsInspectRuleResponseBody {
	return s.Body
}

func (s *DeleteTlsInspectRuleResponse) SetHeaders(v map[string]*string) *DeleteTlsInspectRuleResponse {
	s.Headers = v
	return s
}

func (s *DeleteTlsInspectRuleResponse) SetStatusCode(v int32) *DeleteTlsInspectRuleResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteTlsInspectRuleResponse) SetBody(v *DeleteTlsInspectRuleResponseBody) *DeleteTlsInspectRuleResponse {
	s.Body = v
	return s
}

func (s *DeleteTlsInspectRuleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
