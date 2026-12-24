// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpCheckServiceLinkedRoleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SddpCheckServiceLinkedRoleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SddpCheckServiceLinkedRoleResponse
	GetStatusCode() *int32
	SetBody(v *SddpCheckServiceLinkedRoleResponseBody) *SddpCheckServiceLinkedRoleResponse
	GetBody() *SddpCheckServiceLinkedRoleResponseBody
}

type SddpCheckServiceLinkedRoleResponse struct {
	Headers    map[string]*string                      `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                  `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SddpCheckServiceLinkedRoleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SddpCheckServiceLinkedRoleResponse) String() string {
	return dara.Prettify(s)
}

func (s SddpCheckServiceLinkedRoleResponse) GoString() string {
	return s.String()
}

func (s *SddpCheckServiceLinkedRoleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SddpCheckServiceLinkedRoleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SddpCheckServiceLinkedRoleResponse) GetBody() *SddpCheckServiceLinkedRoleResponseBody {
	return s.Body
}

func (s *SddpCheckServiceLinkedRoleResponse) SetHeaders(v map[string]*string) *SddpCheckServiceLinkedRoleResponse {
	s.Headers = v
	return s
}

func (s *SddpCheckServiceLinkedRoleResponse) SetStatusCode(v int32) *SddpCheckServiceLinkedRoleResponse {
	s.StatusCode = &v
	return s
}

func (s *SddpCheckServiceLinkedRoleResponse) SetBody(v *SddpCheckServiceLinkedRoleResponseBody) *SddpCheckServiceLinkedRoleResponse {
	s.Body = v
	return s
}

func (s *SddpCheckServiceLinkedRoleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
