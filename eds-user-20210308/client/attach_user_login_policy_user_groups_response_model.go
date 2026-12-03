// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAttachUserLoginPolicyUserGroupsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *AttachUserLoginPolicyUserGroupsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *AttachUserLoginPolicyUserGroupsResponse
	GetStatusCode() *int32
	SetBody(v *AttachUserLoginPolicyUserGroupsResponseBody) *AttachUserLoginPolicyUserGroupsResponse
	GetBody() *AttachUserLoginPolicyUserGroupsResponseBody
}

type AttachUserLoginPolicyUserGroupsResponse struct {
	Headers    map[string]*string                           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *AttachUserLoginPolicyUserGroupsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s AttachUserLoginPolicyUserGroupsResponse) String() string {
	return dara.Prettify(s)
}

func (s AttachUserLoginPolicyUserGroupsResponse) GoString() string {
	return s.String()
}

func (s *AttachUserLoginPolicyUserGroupsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *AttachUserLoginPolicyUserGroupsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *AttachUserLoginPolicyUserGroupsResponse) GetBody() *AttachUserLoginPolicyUserGroupsResponseBody {
	return s.Body
}

func (s *AttachUserLoginPolicyUserGroupsResponse) SetHeaders(v map[string]*string) *AttachUserLoginPolicyUserGroupsResponse {
	s.Headers = v
	return s
}

func (s *AttachUserLoginPolicyUserGroupsResponse) SetStatusCode(v int32) *AttachUserLoginPolicyUserGroupsResponse {
	s.StatusCode = &v
	return s
}

func (s *AttachUserLoginPolicyUserGroupsResponse) SetBody(v *AttachUserLoginPolicyUserGroupsResponseBody) *AttachUserLoginPolicyUserGroupsResponse {
	s.Body = v
	return s
}

func (s *AttachUserLoginPolicyUserGroupsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
