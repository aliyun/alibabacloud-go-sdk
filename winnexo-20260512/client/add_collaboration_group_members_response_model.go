// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddCollaborationGroupMembersResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *AddCollaborationGroupMembersResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *AddCollaborationGroupMembersResponse
	GetStatusCode() *int32
	SetBody(v *AddCollaborationGroupMembersResponseBody) *AddCollaborationGroupMembersResponse
	GetBody() *AddCollaborationGroupMembersResponseBody
}

type AddCollaborationGroupMembersResponse struct {
	Headers    map[string]*string                        `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                    `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *AddCollaborationGroupMembersResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s AddCollaborationGroupMembersResponse) String() string {
	return dara.Prettify(s)
}

func (s AddCollaborationGroupMembersResponse) GoString() string {
	return s.String()
}

func (s *AddCollaborationGroupMembersResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *AddCollaborationGroupMembersResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *AddCollaborationGroupMembersResponse) GetBody() *AddCollaborationGroupMembersResponseBody {
	return s.Body
}

func (s *AddCollaborationGroupMembersResponse) SetHeaders(v map[string]*string) *AddCollaborationGroupMembersResponse {
	s.Headers = v
	return s
}

func (s *AddCollaborationGroupMembersResponse) SetStatusCode(v int32) *AddCollaborationGroupMembersResponse {
	s.StatusCode = &v
	return s
}

func (s *AddCollaborationGroupMembersResponse) SetBody(v *AddCollaborationGroupMembersResponseBody) *AddCollaborationGroupMembersResponse {
	s.Body = v
	return s
}

func (s *AddCollaborationGroupMembersResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
