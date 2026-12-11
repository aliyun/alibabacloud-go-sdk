// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveCollaborationGroupMembersResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RemoveCollaborationGroupMembersResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RemoveCollaborationGroupMembersResponse
	GetStatusCode() *int32
	SetBody(v *RemoveCollaborationGroupMembersResponseBody) *RemoveCollaborationGroupMembersResponse
	GetBody() *RemoveCollaborationGroupMembersResponseBody
}

type RemoveCollaborationGroupMembersResponse struct {
	Headers    map[string]*string                           `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                       `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RemoveCollaborationGroupMembersResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RemoveCollaborationGroupMembersResponse) String() string {
	return dara.Prettify(s)
}

func (s RemoveCollaborationGroupMembersResponse) GoString() string {
	return s.String()
}

func (s *RemoveCollaborationGroupMembersResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RemoveCollaborationGroupMembersResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RemoveCollaborationGroupMembersResponse) GetBody() *RemoveCollaborationGroupMembersResponseBody {
	return s.Body
}

func (s *RemoveCollaborationGroupMembersResponse) SetHeaders(v map[string]*string) *RemoveCollaborationGroupMembersResponse {
	s.Headers = v
	return s
}

func (s *RemoveCollaborationGroupMembersResponse) SetStatusCode(v int32) *RemoveCollaborationGroupMembersResponse {
	s.StatusCode = &v
	return s
}

func (s *RemoveCollaborationGroupMembersResponse) SetBody(v *RemoveCollaborationGroupMembersResponseBody) *RemoveCollaborationGroupMembersResponse {
	s.Body = v
	return s
}

func (s *RemoveCollaborationGroupMembersResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
