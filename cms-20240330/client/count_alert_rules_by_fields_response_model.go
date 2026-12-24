// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iCountAlertRulesByFieldsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *CountAlertRulesByFieldsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *CountAlertRulesByFieldsResponse
	GetStatusCode() *int32
	SetBody(v *CountAlertRulesByFieldsResponseBody) *CountAlertRulesByFieldsResponse
	GetBody() *CountAlertRulesByFieldsResponseBody
}

type CountAlertRulesByFieldsResponse struct {
	Headers    map[string]*string                   `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                               `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *CountAlertRulesByFieldsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s CountAlertRulesByFieldsResponse) String() string {
	return dara.Prettify(s)
}

func (s CountAlertRulesByFieldsResponse) GoString() string {
	return s.String()
}

func (s *CountAlertRulesByFieldsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *CountAlertRulesByFieldsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *CountAlertRulesByFieldsResponse) GetBody() *CountAlertRulesByFieldsResponseBody {
	return s.Body
}

func (s *CountAlertRulesByFieldsResponse) SetHeaders(v map[string]*string) *CountAlertRulesByFieldsResponse {
	s.Headers = v
	return s
}

func (s *CountAlertRulesByFieldsResponse) SetStatusCode(v int32) *CountAlertRulesByFieldsResponse {
	s.StatusCode = &v
	return s
}

func (s *CountAlertRulesByFieldsResponse) SetBody(v *CountAlertRulesByFieldsResponseBody) *CountAlertRulesByFieldsResponse {
	s.Body = v
	return s
}

func (s *CountAlertRulesByFieldsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
