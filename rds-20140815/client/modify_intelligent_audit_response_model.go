// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iModifyIntelligentAuditResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *ModifyIntelligentAuditResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *ModifyIntelligentAuditResponse
	GetStatusCode() *int32
	SetBody(v *ModifyIntelligentAuditResponseBody) *ModifyIntelligentAuditResponse
	GetBody() *ModifyIntelligentAuditResponseBody
}

type ModifyIntelligentAuditResponse struct {
	Headers    map[string]*string                  `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                              `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *ModifyIntelligentAuditResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s ModifyIntelligentAuditResponse) String() string {
	return dara.Prettify(s)
}

func (s ModifyIntelligentAuditResponse) GoString() string {
	return s.String()
}

func (s *ModifyIntelligentAuditResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *ModifyIntelligentAuditResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *ModifyIntelligentAuditResponse) GetBody() *ModifyIntelligentAuditResponseBody {
	return s.Body
}

func (s *ModifyIntelligentAuditResponse) SetHeaders(v map[string]*string) *ModifyIntelligentAuditResponse {
	s.Headers = v
	return s
}

func (s *ModifyIntelligentAuditResponse) SetStatusCode(v int32) *ModifyIntelligentAuditResponse {
	s.StatusCode = &v
	return s
}

func (s *ModifyIntelligentAuditResponse) SetBody(v *ModifyIntelligentAuditResponseBody) *ModifyIntelligentAuditResponse {
	s.Body = v
	return s
}

func (s *ModifyIntelligentAuditResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
