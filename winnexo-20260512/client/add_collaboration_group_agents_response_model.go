// This file is auto-generated, don't edit it. Thanks.
package client

import (
	"github.com/alibabacloud-go/tea/dara"
)

type iAddCollaborationGroupAgentsResponse interface {
	dara.Model
	String() string
	GoString() string
	SetHeaders(v map[string]*string) *AddCollaborationGroupAgentsResponse
	GetHeaders() map[string]*string
	SetStatusCode(v int32) *AddCollaborationGroupAgentsResponse
	GetStatusCode() *int32
	SetBody(v *AddCollaborationGroupAgentsResponseBody) *AddCollaborationGroupAgentsResponse
	GetBody() *AddCollaborationGroupAgentsResponseBody
}

type AddCollaborationGroupAgentsResponse struct {
	Headers    map[string]*string                       `json:"headers,omitempty" xml:"headers,omitempty"`
	StatusCode *int32                                   `json:"statusCode,omitempty" xml:"statusCode,omitempty"`
	Body       *AddCollaborationGroupAgentsResponseBody `json:"body,omitempty" xml:"body,omitempty"`
}

func (s AddCollaborationGroupAgentsResponse) String() string {
	return dara.Prettify(s)
}

func (s AddCollaborationGroupAgentsResponse) GoString() string {
	return s.String()
}

func (s *AddCollaborationGroupAgentsResponse) GetHeaders() map[string]*string {
	return s.Headers
}

func (s *AddCollaborationGroupAgentsResponse) GetStatusCode() *int32 {
	return s.StatusCode
}

func (s *AddCollaborationGroupAgentsResponse) GetBody() *AddCollaborationGroupAgentsResponseBody {
	return s.Body
}

func (s *AddCollaborationGroupAgentsResponse) SetHeaders(v map[string]*string) *AddCollaborationGroupAgentsResponse {
	s.Headers = v
	return s
}

func (s *AddCollaborationGroupAgentsResponse) SetStatusCode(v int32) *AddCollaborationGroupAgentsResponse {
	s.StatusCode = &v
	return s
}

func (s *AddCollaborationGroupAgentsResponse) SetBody(v *AddCollaborationGroupAgentsResponseBody) *AddCollaborationGroupAgentsResponse {
	s.Body = v
	return s
}

func (s *AddCollaborationGroupAgentsResponse) Validate() error {
	if s.Body != nil {
		if err := s.Body.Validate(); err != nil {
			return err
		}
	}
	return nil
}
