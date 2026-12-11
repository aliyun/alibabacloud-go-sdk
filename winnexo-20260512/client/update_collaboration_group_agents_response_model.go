// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iUpdateCollaborationGroupAgentsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *UpdateCollaborationGroupAgentsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *UpdateCollaborationGroupAgentsResponse
	GetStatusCode() *int32
	SetBody(v *UpdateCollaborationGroupAgentsResponseBody) *UpdateCollaborationGroupAgentsResponse
	GetBody() *UpdateCollaborationGroupAgentsResponseBody
}

type UpdateCollaborationGroupAgentsResponse struct {
	Headers    map[string]*string                          `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                      `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *UpdateCollaborationGroupAgentsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s UpdateCollaborationGroupAgentsResponse) String() string {
	return dara.Prettify(s)
}

func (s UpdateCollaborationGroupAgentsResponse) GoString() string {
	return s.String()
}

func (s *UpdateCollaborationGroupAgentsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *UpdateCollaborationGroupAgentsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *UpdateCollaborationGroupAgentsResponse) GetBody() *UpdateCollaborationGroupAgentsResponseBody {
	return s.Body
}

func (s *UpdateCollaborationGroupAgentsResponse) SetHeaders(v map[string]*string) *UpdateCollaborationGroupAgentsResponse {
	s.Headers = v
	return s
}

func (s *UpdateCollaborationGroupAgentsResponse) SetStatusCode(v int32) *UpdateCollaborationGroupAgentsResponse {
	s.StatusCode = &v
	return s
}

func (s *UpdateCollaborationGroupAgentsResponse) SetBody(v *UpdateCollaborationGroupAgentsResponseBody) *UpdateCollaborationGroupAgentsResponse {
	s.Body = v
	return s
}

func (s *UpdateCollaborationGroupAgentsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
