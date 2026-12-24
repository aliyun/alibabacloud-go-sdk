// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iSddpCreateServiceLinkedRoleResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *SddpCreateServiceLinkedRoleResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *SddpCreateServiceLinkedRoleResponse
	GetStatusCode() *int32
	SetBody(v *SddpCreateServiceLinkedRoleResponseBody) *SddpCreateServiceLinkedRoleResponse
	GetBody() *SddpCreateServiceLinkedRoleResponseBody
}

type SddpCreateServiceLinkedRoleResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *SddpCreateServiceLinkedRoleResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s SddpCreateServiceLinkedRoleResponse) String() string {
	return dara.Prettify(s)
}

func (s SddpCreateServiceLinkedRoleResponse) GoString() string {
	return s.String()
}

func (s *SddpCreateServiceLinkedRoleResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *SddpCreateServiceLinkedRoleResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *SddpCreateServiceLinkedRoleResponse) GetBody() *SddpCreateServiceLinkedRoleResponseBody {
	return s.Body
}

func (s *SddpCreateServiceLinkedRoleResponse) SetHeaders(v map[string]*string) *SddpCreateServiceLinkedRoleResponse {
	s.Headers = v
	return s
}

func (s *SddpCreateServiceLinkedRoleResponse) SetStatusCode(v int32) *SddpCreateServiceLinkedRoleResponse {
	s.StatusCode = &v
	return s
}

func (s *SddpCreateServiceLinkedRoleResponse) SetBody(v *SddpCreateServiceLinkedRoleResponseBody) *SddpCreateServiceLinkedRoleResponse {
	s.Body = v
	return s
}

func (s *SddpCreateServiceLinkedRoleResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
