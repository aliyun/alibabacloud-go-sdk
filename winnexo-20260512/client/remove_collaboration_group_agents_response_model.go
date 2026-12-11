// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iRemoveCollaborationGroupAgentsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *RemoveCollaborationGroupAgentsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *RemoveCollaborationGroupAgentsResponse
	GetStatusCode() *int32
	SetBody(v *RemoveCollaborationGroupAgentsResponseBody) *RemoveCollaborationGroupAgentsResponse
	GetBody() *RemoveCollaborationGroupAgentsResponseBody
}

type RemoveCollaborationGroupAgentsResponse struct {
	Headers    map[string]*string                          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *RemoveCollaborationGroupAgentsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s RemoveCollaborationGroupAgentsResponse) String() string {
	return dara.Prettify(s)
}

func (s RemoveCollaborationGroupAgentsResponse) GoString() string {
	return s.String()
}

func (s *RemoveCollaborationGroupAgentsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *RemoveCollaborationGroupAgentsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *RemoveCollaborationGroupAgentsResponse) GetBody() *RemoveCollaborationGroupAgentsResponseBody {
	return s.Body
}

func (s *RemoveCollaborationGroupAgentsResponse) SetHeaders(v map[string]*string) *RemoveCollaborationGroupAgentsResponse {
	s.Headers = v
	return s
}

func (s *RemoveCollaborationGroupAgentsResponse) SetStatusCode(v int32) *RemoveCollaborationGroupAgentsResponse {
	s.StatusCode = &v
	return s
}

func (s *RemoveCollaborationGroupAgentsResponse) SetBody(v *RemoveCollaborationGroupAgentsResponseBody) *RemoveCollaborationGroupAgentsResponse {
	s.Body = v
	return s
}

func (s *RemoveCollaborationGroupAgentsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
