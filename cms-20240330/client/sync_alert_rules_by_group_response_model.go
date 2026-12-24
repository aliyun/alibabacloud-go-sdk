// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSyncAlertRulesByGroupResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SyncAlertRulesByGroupResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SyncAlertRulesByGroupResponse
	GetStatusCode() *int32
	SetBody(v *SyncAlertRulesByGroupResponseBody) *SyncAlertRulesByGroupResponse
	GetBody() *SyncAlertRulesByGroupResponseBody
}

type SyncAlertRulesByGroupResponse struct {
	Headers    map[string]*string                 `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                             `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SyncAlertRulesByGroupResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SyncAlertRulesByGroupResponse) String() string {
	return dara.Prettify(s)
}

func (s SyncAlertRulesByGroupResponse) GoString() string {
	return s.String()
}

func (s *SyncAlertRulesByGroupResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SyncAlertRulesByGroupResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SyncAlertRulesByGroupResponse) GetBody() *SyncAlertRulesByGroupResponseBody {
	return s.Body
}

func (s *SyncAlertRulesByGroupResponse) SetHeaders(v map[string]*string) *SyncAlertRulesByGroupResponse {
	s.Headers = v
	return s
}

func (s *SyncAlertRulesByGroupResponse) SetStatusCode(v int32) *SyncAlertRulesByGroupResponse {
	s.StatusCode = &v
	return s
}

func (s *SyncAlertRulesByGroupResponse) SetBody(v *SyncAlertRulesByGroupResponseBody) *SyncAlertRulesByGroupResponse {
	s.Body = v
	return s
}

func (s *SyncAlertRulesByGroupResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
