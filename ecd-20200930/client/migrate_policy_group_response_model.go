// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iMigratePolicyGroupResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *MigratePolicyGroupResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *MigratePolicyGroupResponse
	GetStatusCode() *int32
	SetBody(v *MigratePolicyGroupResponseBody) *MigratePolicyGroupResponse
	GetBody() *MigratePolicyGroupResponseBody
}

type MigratePolicyGroupResponse struct {
	Headers    map[string]*string              `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                          `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *MigratePolicyGroupResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s MigratePolicyGroupResponse) String() string {
	return dara.Prettify(s)
}

func (s MigratePolicyGroupResponse) GoString() string {
	return s.String()
}

func (s *MigratePolicyGroupResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *MigratePolicyGroupResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *MigratePolicyGroupResponse) GetBody() *MigratePolicyGroupResponseBody {
	return s.Body
}

func (s *MigratePolicyGroupResponse) SetHeaders(v map[string]*string) *MigratePolicyGroupResponse {
	s.Headers = v
	return s
}

func (s *MigratePolicyGroupResponse) SetStatusCode(v int32) *MigratePolicyGroupResponse {
	s.StatusCode = &v
	return s
}

func (s *MigratePolicyGroupResponse) SetBody(v *MigratePolicyGroupResponseBody) *MigratePolicyGroupResponse {
	s.Body = v
	return s
}

func (s *MigratePolicyGroupResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
