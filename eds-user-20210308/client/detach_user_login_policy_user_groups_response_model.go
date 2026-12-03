// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iDetachUserLoginPolicyUserGroupsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *DetachUserLoginPolicyUserGroupsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *DetachUserLoginPolicyUserGroupsResponse
	GetStatusCode() *int32
	SetBody(v *DetachUserLoginPolicyUserGroupsResponseBody) *DetachUserLoginPolicyUserGroupsResponse
	GetBody() *DetachUserLoginPolicyUserGroupsResponseBody
}

type DetachUserLoginPolicyUserGroupsResponse struct {
	Headers    map[string]*string                           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *DetachUserLoginPolicyUserGroupsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s DetachUserLoginPolicyUserGroupsResponse) String() string {
	return dara.Prettify(s)
}

func (s DetachUserLoginPolicyUserGroupsResponse) GoString() string {
	return s.String()
}

func (s *DetachUserLoginPolicyUserGroupsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *DetachUserLoginPolicyUserGroupsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *DetachUserLoginPolicyUserGroupsResponse) GetBody() *DetachUserLoginPolicyUserGroupsResponseBody {
	return s.Body
}

func (s *DetachUserLoginPolicyUserGroupsResponse) SetHeaders(v map[string]*string) *DetachUserLoginPolicyUserGroupsResponse {
	s.Headers = v
	return s
}

func (s *DetachUserLoginPolicyUserGroupsResponse) SetStatusCode(v int32) *DetachUserLoginPolicyUserGroupsResponse {
	s.StatusCode = &v
	return s
}

func (s *DetachUserLoginPolicyUserGroupsResponse) SetBody(v *DetachUserLoginPolicyUserGroupsResponseBody) *DetachUserLoginPolicyUserGroupsResponse {
	s.Body = v
	return s
}

func (s *DetachUserLoginPolicyUserGroupsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
