// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDeleteArchiveRuleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DeleteArchiveRuleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DeleteArchiveRuleResponse
	GetStatusCode() *int32
	SetBody(v *DeleteArchiveRuleResponseBody) *DeleteArchiveRuleResponse
	GetBody() *DeleteArchiveRuleResponseBody
}

type DeleteArchiveRuleResponse struct {
	Headers    map[string]*string             `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                         `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DeleteArchiveRuleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DeleteArchiveRuleResponse) String() string {
	return dara.Prettify(s)
}

func (s DeleteArchiveRuleResponse) GoString() string {
	return s.String()
}

func (s *DeleteArchiveRuleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DeleteArchiveRuleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DeleteArchiveRuleResponse) GetBody() *DeleteArchiveRuleResponseBody {
	return s.Body
}

func (s *DeleteArchiveRuleResponse) SetHeaders(v map[string]*string) *DeleteArchiveRuleResponse {
	s.Headers = v
	return s
}

func (s *DeleteArchiveRuleResponse) SetStatusCode(v int32) *DeleteArchiveRuleResponse {
	s.StatusCode = &v
	return s
}

func (s *DeleteArchiveRuleResponse) SetBody(v *DeleteArchiveRuleResponseBody) *DeleteArchiveRuleResponse {
	s.Body = v
	return s
}

func (s *DeleteArchiveRuleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
